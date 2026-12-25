package bot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Debcharon/tego/internal/telegram"
)

type updateSource interface {
	GetUpdates(context.Context, int64, int) ([]telegram.Update, error)
}

func (b *Bot) Run(ctx context.Context, client updateSource) error {
	b.syncMenus(ctx)
	slog.Info("Bot started", "version", b.version, "verification", b.verify != nil)
	defer slog.Info("Bot stopped")
	return b.run(ctx, client, func(delay time.Duration) {
		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
	})
}

func (b *Bot) run(ctx context.Context, client updateSource, wait func(time.Duration)) error {
	pollDelay, updateDelay := time.Second, time.Second
	var failedID int64
	var attempts int
	nextCleanup := time.Time{}
	for ctx.Err() == nil {
		now := b.clock()
		if !b.menuRetry.IsZero() && !now.Before(b.menuRetry) {
			b.syncMenus(ctx)
		}
		if !now.Before(nextCleanup) {
			challenges, messages, err := b.store.Cleanup(now)
			if err != nil {
				b.failure("database", err, 0)
				return fmt.Errorf("clean database: %w", err)
			}
			if challenges+messages > 0 {
				slog.Info("Database cleanup", "challenges", challenges, "mappings", messages)
			}
			nextCleanup = now.Add(24 * time.Hour)
		}
		timeout, err := b.retryForward(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			var apiErr *telegram.APIError
			if errors.As(err, &apiErr) && apiErr.Code == 429 {
				b.failure("throttle", err, time.Second)
				wait(retryDelay(err, time.Second))
				continue
			}
			b.failure("database", err, 0)
			return fmt.Errorf("retry forward: %w", err)
		}
		b.recovered("throttle")
		if !b.menuRetry.IsZero() {
			remaining := b.menuRetry.Sub(b.clock())
			timeout = min(timeout, max(0, int((remaining+time.Second-1)/time.Second)))
		}
		updates, err := client.GetUpdates(ctx, b.store.Offset, timeout)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			b.failure("poll", err, pollDelay)
			wait(retryDelay(err, pollDelay))
			pollDelay = min(pollDelay*2, 30*time.Second)
			continue
		}
		b.recovered("poll")
		pollDelay = time.Second
		for _, update := range updates {
			if update.UpdateID < b.store.Offset {
				continue
			}
			started := time.Now()
			err := b.handleUpdate(ctx, update)
			slog.Debug("Update processed", "duration", time.Since(started), "success", err == nil)
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				if !isPermanent(err) {
					if failedID != update.UpdateID {
						failedID, attempts, updateDelay = update.UpdateID, 0, time.Second
					}
					attempts++
					delay := retryDelay(err, updateDelay)
					b.failure("update", err, delay)
					slog.Debug("Retrying update", "attempt", attempts, "retry", delay)
					wait(delay)
					updateDelay = min(updateDelay*2, 30*time.Second)
					break
				}
				b.failure("rejected", err, 0)
			} else if attempts > 0 && failedID == update.UpdateID {
				b.recovered("update")
			}
			if err := b.store.AdvanceOffset(update.UpdateID + 1); err != nil {
				b.failure("database", err, 0)
				return fmt.Errorf("save update offset: %w", err)
			}
			attempts, updateDelay = 0, time.Second
		}
	}
	return nil
}

func isPermanent(err error) bool {
	var e *telegram.APIError
	return errors.As(err, &e) && (e.Code == 400 || e.Code == 403)
}

func retryDelay(err error, fallback time.Duration) time.Duration {
	var apiErr *telegram.APIError
	if errors.As(err, &apiErr) && apiErr.Code == 429 && apiErr.RetryAfter > 0 {
		return time.Duration(apiErr.RetryAfter) * time.Second
	}
	return fallback
}
