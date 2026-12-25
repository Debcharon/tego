package bot

import (
	"context"
	"errors"
	"testing"
	"time"
)

func countText(api *fakeAPI, chatID int64, text string) int {
	count := 0
	for _, m := range api.sent {
		if m.chatID == chatID && m.text == text {
			count++
		}
	}
	return count
}

func TestFloodLimitDropsExtraMessagesAndWarnsOnce(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	now := time.Unix(1_800_000_000, 0)
	b.now = func() time.Time { return now }
	for i := int64(0); i < floodLimit+5; i++ {
		if err := b.handle(ctx, privateMessage(2, 100+i, "hello"), 0); err != nil {
			t.Fatal(err)
		}
	}
	if api.forwarded != floodLimit {
		t.Fatalf("forwarded %d messages, want %d", api.forwarded, floodLimit)
	}
	if got := countText(api, 2, b.userLang(2).Visitor.RateLimited); got != 1 {
		t.Fatalf("rate limit notices = %d, want 1", got)
	}
	// Another visitor keeps a separate allowance.
	if err := b.handle(ctx, privateMessage(3, 200, "hi"), 0); err != nil {
		t.Fatal(err)
	}
	if api.forwarded != floodLimit+1 {
		t.Fatal("other visitor was limited")
	}
	now = now.Add(floodWindow)
	if err := b.handle(ctx, privateMessage(2, 300, "later"), 0); err != nil {
		t.Fatal(err)
	}
	if api.forwarded != floodLimit+2 {
		t.Fatal("allowance did not reset after the window")
	}
}

func TestFloodLimitDoesNotCountRetriedUpdate(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	b.now = func() time.Time { return time.Unix(1_800_000_000, 0) }
	for i := int64(1); i < floodLimit; i++ {
		if err := b.handle(ctx, privateMessage(2, i, "hello"), i); err != nil {
			t.Fatal(err)
		}
	}
	// The last update within the allowance fails once and is retried by the loop.
	api.forwardErr = errors.New("temporary failure")
	if err := b.handle(ctx, privateMessage(2, 100, "last"), 100); err == nil {
		t.Fatal("expected the forwarding failure to be returned")
	}
	api.forwardErr = nil
	if err := b.handle(ctx, privateMessage(2, 100, "last"), 100); err != nil {
		t.Fatal(err)
	}
	if api.forwarded != floodLimit {
		t.Fatalf("forwarded %d messages, want %d", api.forwarded, floodLimit)
	}
	if got := countText(api, 2, b.userLang(2).Visitor.RateLimited); got != 0 {
		t.Fatal("retried update was rate limited")
	}
}

func TestFloodLimitSkipsAdmin(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	b.now = func() time.Time { return time.Unix(1_800_000_000, 0) }
	for i := int64(0); i < floodLimit+5; i++ {
		if err := b.handle(ctx, privateMessage(1, 100+i, "/help"), 0); err != nil {
			t.Fatal(err)
		}
	}
	if len(api.sent) != floodLimit+5 {
		t.Fatalf("admin got %d replies, want %d", len(api.sent), floodLimit+5)
	}
}

func TestBlockedAlertHasCooldown(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	now := time.Unix(1_800_000_000, 0)
	b.now = func() time.Time { return now }
	if err := b.handle(ctx, privateMessage(2, 2, "hello"), 0); err != nil {
		t.Fatal(err)
	}
	if err := b.handleUpdate(ctx, panelUpdate(3, 1, "do:ban:2")); err != nil {
		t.Fatal(err)
	}
	alert := b.userLang(2).Visitor.Banned
	before := countText(api, 2, alert) // the ban itself notifies the visitor
	for i := int64(0); i < floodLimit+5; i++ {
		if err := b.handle(ctx, privateMessage(2, 10+i, "spam"), 0); err != nil {
			t.Fatal(err)
		}
	}
	if got := countText(api, 2, alert) - before; got != 1 {
		t.Fatalf("ban notices = %d, want 1", got)
	}
	if got := countText(api, 2, b.userLang(2).Visitor.RateLimited); got != 0 {
		t.Fatal("banned visitor received a rate limit notice")
	}
	now = now.Add(blockedNoticeCooldown)
	if err := b.handle(ctx, privateMessage(2, 100, "again"), 0); err != nil {
		t.Fatal(err)
	}
	if got := countText(api, 2, alert) - before; got != 2 {
		t.Fatalf("ban notices after cooldown = %d, want 2", got)
	}
	if api.forwarded != 1 {
		t.Fatal("banned visitor was forwarded")
	}
}

func TestBlockedAlertFailureDoesNotStallUpdates(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	if err := b.store.InitUser(2, "User", "en"); err != nil {
		t.Fatal(err)
	}
	p := b.store.Preference(2)
	p.Blocked = true
	if err := b.store.SetPreference(2, p); err != nil {
		t.Fatal(err)
	}
	api.failSend = true
	if err := b.handle(ctx, privateMessage(2, 1, "hello"), 0); err != nil {
		t.Fatalf("failed ban notice returned %v", err)
	}
}
