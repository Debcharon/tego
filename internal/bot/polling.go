package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Debcharon/tego/internal/telegram"
)

type updateSource interface {
	GetUpdates(context.Context, int64, int) ([]telegram.Update, error)
}

func (b *Bot) Run(ctx context.Context, client updateSource) error {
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
		if !time.Now().Before(nextCleanup) {
			challenges, messages, err := b.store.Cleanup(time.Now())
			if err != nil {
				return fmt.Errorf("clean database: %w", err)
			}
			if challenges+messages > 0 {
				log.Printf("cleaned %d expired challenges and %d old message mappings", challenges, messages)
			}
			nextCleanup = time.Now().Add(24 * time.Hour)
		}
		timeout, err := b.retryForward(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			var apiErr *telegram.APIError
			if errors.As(err, &apiErr) && apiErr.Code == 429 {
				wait(retryDelay(err, time.Second))
				continue
			}
			return fmt.Errorf("retry forward: %w", err)
		}
		updates, err := client.GetUpdates(ctx, b.store.Offset, timeout)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			log.Printf("poll failed: %v", err)
			wait(retryDelay(err, pollDelay))
			pollDelay = min(pollDelay*2, 30*time.Second)
			continue
		}
		pollDelay = time.Second
		for _, update := range updates {
			if update.UpdateID < b.store.Offset {
				continue
			}
			if err := b.handleUpdate(ctx, update); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				if !isPermanent(err) {
					if failedID != update.UpdateID {
						failedID, attempts, updateDelay = update.UpdateID, 0, time.Second
					}
					attempts++
					delay := retryDelay(err, updateDelay)
					log.Printf("update %d failed (attempt %d, retry in %s): %v", update.UpdateID, attempts, delay, err)
					if attempts == 5 {
						log.Printf("WARNING: update %d is blocking subsequent messages", update.UpdateID)
					}
					wait(delay)
					updateDelay = min(updateDelay*2, 30*time.Second)
					break
				}
				log.Printf("update %d rejected: %v", update.UpdateID, err)
			}
			if err := b.store.AdvanceOffset(update.UpdateID + 1); err != nil {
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
