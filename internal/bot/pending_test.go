package bot

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
)

func TestForwardQueueDoesNotBlockOtherVisitors(t *testing.T) {
	b, api := testBot(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	now := time.Unix(2000000000, 0)
	b.now = func() time.Time { return now }
	calls := 0
	source := pollFunc(func(_ context.Context, offset int64, timeout int) ([]telegram.Update, error) {
		calls++
		switch calls {
		case 1:
			api.forwardErr = &telegram.APIError{Code: 500}
			return []telegram.Update{
				{UpdateID: 100, Message: privateMessage(2, 11, "first")},
				{UpdateID: 101, Message: privateMessage(2, 12, "second")},
				{UpdateID: 102, Message: privateMessage(3, 13, "/start")},
			}, nil
		case 2:
			if timeout != 1 || offset != 103 || countText(api, 3, b.userLang(2).Visitor.Start) != 1 || len(api.forwardIDs) != 1 {
				t.Fatal("blocked or reordered", offset, api.sent, api.forwardIDs)
			}
			now = now.Add(time.Second)
			api.forwardErr = nil
		case 3:
			if api.forwarded != 1 {
				t.Fatal("first retry missing")
			}
		case 4:
			cancel()
		default:
			t.Fatal("unexpected poll")
		}
		return nil, nil
	})
	if err := b.Run(ctx, source); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(api.forwardIDs, []int64{11, 11, 12}) {
		t.Fatal(api.forwardIDs)
	}
	if pending, err := b.store.PendingFor(2); err != nil || pending {
		t.Fatal("not drained", err)
	}
}

func TestPendingRestartBackoffAndCompletion(t *testing.T) {
	b, api := testBot(t)
	now := time.Unix(2000000000, 0)
	b.now = func() time.Time { return now }
	api.forwardErr = &telegram.APIError{Code: 503}
	for range 2 {
		if err := b.handle(t.Context(), privateMessage(2, 20, "test"), 100); err != nil {
			t.Fatal(err)
		}
	}
	if len(api.forwardIDs) != 1 {
		t.Fatal("enqueue replay")
	}
	if err := b.store.AdvanceOffset(101); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(b.store.Directory())
	if err != nil {
		t.Fatal(err)
	}
	original := b.store
	b.store = db
	defer func() { db.Close(); b.store = original }()
	for _, d := range []int{1, 2, 4, 8, 16, 30, 30} {
		if delay, err := b.retryForward(t.Context()); err != nil || delay != d {
			t.Fatalf("delay %d want %d, %v", delay, d, err)
		}
		now = now.Add(time.Duration(d) * time.Second)
		if _, err := b.retryForward(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	now = now.Add(time.Minute)
	api.forwardErr = nil
	if _, err := b.retryForward(t.Context()); err != nil {
		t.Fatal(err)
	}
	if pending, err := db.PendingFor(2); pending || err != nil {
		t.Fatal(pending, err)
	}
	if id, found, err := db.Sender(77); err != nil || !found || id != 2 || api.forwarded != 1 {
		t.Fatal("mapping", id, err)
	}
}

func TestPendingCancellation(t *testing.T) {
	for _, action := range []string{"ban", "unverify", "refused"} {
		b, api := testBot(t)
		now := time.Unix(2000000000, 0)
		b.now = func() time.Time { return now }
		api.forwardErr = &telegram.APIError{Code: 500}
		if err := b.handle(t.Context(), privateMessage(2, 1, "hello"), 1); err != nil {
			t.Fatal(err)
		}
		if err := b.store.AdvanceOffset(2); err != nil {
			t.Fatal(err)
		}
		if action == "unverify" {
			nonce, _, _, err := b.store.Challenge(2, now.Unix())
			if err != nil {
				t.Fatal(err)
			}
			if accepted, err := b.store.ConsumeProof(0, 2, nonce, now.Unix()); err != nil || !accepted {
				t.Fatal(accepted, err)
			}
		}
		if action == "refused" {
			api.forwardErr = &telegram.APIError{Code: 403}
			now = now.Add(time.Second)
			if _, err := b.retryForward(t.Context()); err != nil || countText(api, 2, b.userLang(2).Visitor.ForwardFailed) != 1 {
				t.Fatal(action, err)
			}
		} else if err := b.handleUpdate(t.Context(), panelUpdate(2, 1, "do:"+action+":2")); err != nil {
			t.Fatal(err)
		}
		if pending, err := b.store.PendingFor(2); pending || err != nil {
			t.Fatal(action, err)
		}
	}
}
