package bot

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
)

// slog can check the level from any goroutine. Evaluate the persisted deadline
// on each check so DEBUG expires even while polling or after a restart.
type logLevel struct {
	settings atomic.Pointer[store.Settings]
}

func (l *logLevel) set(cfg store.Settings) { l.settings.Store(&cfg) }
func (l *logLevel) Level() slog.Level      { return effectiveLevel(*l.settings.Load(), time.Now()) }

func effectiveLevel(cfg store.Settings, now time.Time) slog.Level {
	if now.Unix() < cfg.DebugUntil {
		return slog.LevelDebug
	}
	switch cfg.LogLevel {
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

type issue struct {
	id                      int64
	code, count             int
	lastReport, lastFailure time.Time
}

// Only fixed operation names and numeric diagnostics cross the logging
// boundary. Errors can contain user input, URLs, secrets or response bodies.
func (b *Bot) failure(operation string, err error, retry time.Duration) {
	if errors.Is(err, context.Canceled) {
		return
	}
	var apiErr *telegram.APIError
	code := 0
	if errors.As(err, &apiErr) {
		code = apiErr.Code
		retry = retryDelay(err, retry)
	}
	now := b.clock()
	active := b.issues[operation]
	const window = 5 * time.Minute
	if active.code != code || now.Sub(active.lastFailure) >= window {
		active = issue{code: code}
	}
	repeated := active.count > 0 && now.Sub(active.lastReport) < window
	if !repeated {
		active.lastReport = now
		active.id = 0
	}
	active.lastFailure = now
	active.count++
	seconds := int(retry / time.Second)
	if repeated && active.id != 0 {
		if ok, err := b.store.RepeatIncident(active.id, now, seconds); err != nil {
			slog.Error("Could not update incident")
		} else if !ok {
			active.id = 0
		}
	}
	if active.id == 0 {
		id, err := b.store.RecordIncident(store.Event{CreatedAt: now.Unix(), Kind: operation, Code: code, RetryAfter: seconds})
		if err != nil {
			slog.Error("Could not record incident")
		}
		active.id = id
	}
	b.issues[operation] = active
	level := slog.LevelWarn
	if active.count == 5 || (!repeated && active.count > 5) || operation == "database" {
		level = slog.LevelError
	} else if repeated {
		level = slog.LevelDebug
	}
	if operation == "backlog" {
		slog.Warn("Forward queue backed up", "threshold", backlogThreshold)
		return
	}
	attrs := []slog.Attr{slog.String("operation", operation), slog.Int("count", active.count)}
	if code != 0 {
		attrs = append(attrs, slog.Int("code", code))
	}
	if retry > 0 {
		attrs = append(attrs, slog.Duration("retry", retry))
	}
	slog.LogAttrs(context.Background(), level, "Operation failed", attrs...)
}

func (b *Bot) recovered(operation string) {
	active, ok := b.issues[operation]
	if !ok {
		return
	}
	delete(b.issues, operation)
	slog.Info("Operation recovered", "operation", operation, "failures", active.count)
	if _, err := b.store.RecordIncident(store.Event{CreatedAt: b.clock().Unix(), Kind: operation + "_ok"}); err != nil {
		slog.Error("Could not record recovery")
	}
}

func (b *Bot) syncMenus(ctx context.Context) {
	// Menu maintenance shares the sequential update loop with message delivery.
	menuCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	err := b.api.SetCommands(menuCtx, b.adminID, b.settings.AdminLang, b.settings.VisitorLang)
	if err != nil {
		delay := retryDelay(err, time.Minute)
		b.menuRetry = b.clock().Add(delay)
		b.failure("menus", err, delay)
		return
	}
	b.menuRetry = time.Time{}
	b.recovered("menus")
}

const backlogThreshold = 20

func (b *Bot) checkBacklog() {
	backedUp, err := b.store.PendingAtLeast(backlogThreshold)
	if err != nil {
		b.failure("database", err, 0)
		return
	}
	if !backedUp {
		b.recovered("backlog")
	} else if _, active := b.issues["backlog"]; !active {
		b.failure("backlog", nil, 0)
	}
}
