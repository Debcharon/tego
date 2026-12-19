package bot

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Debcharon/tego/internal/telegram"
)

func TestRetryDelayUsesTelegramLimit(t *testing.T) {
	if got := retryDelay(&telegram.APIError{Code: 429, RetryAfter: 17}, time.Second); got != 17*time.Second {
		t.Fatalf("retry delay = %s", got)
	}
	if got := retryDelay(errors.New("network"), 3*time.Second); got != 3*time.Second {
		t.Fatalf("fallback delay = %s", got)
	}
}

type pollFunc func(context.Context, int64, int) ([]telegram.Update, error)

func (f pollFunc) GetUpdates(ctx context.Context, offset int64, timeout int) ([]telegram.Update, error) {
	return f(ctx, offset, timeout)
}

func TestProcessingBackoff(t *testing.T) {
	b, api := testBot(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var waits []time.Duration
	calls := 0
	source := pollFunc(func(_ context.Context, offset int64, _ int) ([]telegram.Update, error) {
		calls++
		api.forwardErr = errors.New("network unavailable")
		switch calls {
		case 2:
			return nil, errors.New("poll unavailable")
		case 5:
			api.forwardErr = &telegram.APIError{Code: 429, RetryAfter: 17}
		case 6:
			api.forwardErr = nil
		case 8:
			cancel()
			return nil, ctx.Err()
		}
		if calls <= 6 && offset != 0 || calls > 6 && offset != 101 {
			t.Fatalf("call %d offset %d", calls, offset)
		}
		id := max(100, offset)
		return []telegram.Update{{UpdateID: id, Message: privateMessage(2, id, "hello")}}, nil
	})
	if err := b.run(ctx, source, func(d time.Duration) { waits = append(waits, d) }); err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{time.Second, time.Second, 2 * time.Second, 4 * time.Second, 17 * time.Second, time.Second}
	if !slices.Equal(waits, want) || api.forwarded != 1 {
		t.Fatalf("delays %v forwarded %d", waits, api.forwarded)
	}
}
