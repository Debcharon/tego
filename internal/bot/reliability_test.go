package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
	"github.com/Debcharon/tego/internal/telegram"
	"github.com/Debcharon/tego/internal/verification"
)

func TestVisitorDisclosure(t *testing.T) {
	for _, lang := range []string{"en", "zh_cn", "zh_cn_moe"} {
		l, err := i18n.Load(lang)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"help_user", "start", "verification_required"} {
			if !strings.Contains(l[k], "ID") || strings.Contains(l[k], "匿名") || strings.Contains(l[k], "anonymously") {
				t.Errorf("%s/%s missing disclosure", lang, k)
			}
		}
	}
}

func TestBlockedBeforeDispatch(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		b, api := testBot(t)
		if enabled {
			var err error
			b.verify, err = verification.New("https://example.com", strings.Repeat("00", 32))
			if err != nil {
				t.Fatal(err)
			}
		}
		p := b.store.Preference(2)
		p.Blocked = true
		p.Name = "User"
		if err := b.store.SetPreference(2, p); err != nil {
			t.Fatal(err)
		}
		for i, cmd := range []string{"/start", "/help", "/status", "/notification", "hello", ""} {
			m := privateMessage(2, int64(i+1), cmd)
			if cmd == "" {
				m.WebAppData = &telegram.WebAppData{Data: "invalid"}
			}
			if err := b.handle(t.Context(), m, m.MessageID); err != nil {
				t.Fatal(err)
			}
		}
		if api.forwarded != 0 || len(api.sent) != 1 || api.sent[0].text != b.text("be_blocked_alert") || b.store.Preference(2) != p {
			t.Errorf("verification=%v blocked user dispatched: %+v", enabled, api.sent)
		}
	}
}

func TestForwardRefused(t *testing.T) {
	for _, code := range []int{400, 403} {
		b, api := testBot(t)
		api.forwardErr = &telegram.APIError{Code: code}
		api.failSend = true
		if err := b.handle(context.Background(), privateMessage(2, 1, "hello"), 1); err != nil {
			t.Error(err)
		}
		if len(api.sent) != 1 || api.sent[0].chatID != 2 || api.sent[0].text == "" || api.sent[0].text != b.text("forward_failed") {
			t.Errorf("no failure notice for %d", code)
		}
	}
}

func TestRefreshNearExpiry(t *testing.T) {
	b, _ := testBot(t)
	now := time.Now().Unix()
	_, expires, _, err := b.store.Challenge(2, now-599)
	if err != nil {
		t.Fatal(err)
	}
	_, renewed, _, err := b.store.Challenge(2, now)
	if err != nil {
		t.Fatal(err)
	}
	if renewed <= expires || renewed != now+600 {
		t.Fatal("near-expiry button reused")
	}
}
