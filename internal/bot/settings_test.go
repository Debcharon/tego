package bot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
	"github.com/Debcharon/tego/internal/verification"
)

func restartBot(t *testing.T, b *Bot, api *fakeAPI) *Bot {
	t.Helper()
	dir := b.store.Directory()
	if err := b.store.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	again, err := New(db, api, b.username, b.adminID, b.verify, b.version)
	if err != nil {
		t.Fatal(err)
	}
	return again
}

func TestLanguagePanelAndAutoDetection(t *testing.T) {
	b, api := testBot(t)
	if b.settings.AdminLang != "en" || b.settings.VisitorLang != "auto" {
		t.Fatal(b.settings)
	}
	if err := b.panel(t.Context(), "home", 0); err != nil {
		t.Fatal(err)
	}
	click := func(route string) { t.Helper(); clickPanelButton(t, b, api, route) }
	en, zh, moe := i18n.Get("en"), i18n.Get("zh_cn"), i18n.Get("zh_cn_moe")
	tw := i18n.Get("zh_tw")
	click("settings")
	click("lang:admin")
	click("set:admin:zh_cn_moe")
	if !strings.Contains(api.panelText, moe.Settings.AdminLanguage) || len(api.menus) != 1 || api.menus[0] != [2]string{"zh_cn_moe", "auto"} {
		t.Fatal(api.panelText, api.menus)
	}

	check := func(id int64, code, command, want string) {
		t.Helper()
		m := privateMessage(id, 10, command)
		m.From.LanguageCode = code
		before := len(api.sent)
		if err := b.handle(t.Context(), m, 0); err != nil {
			t.Fatal(err)
		}
		if command == "/help" {
			want = fmt.Sprintf(want, b.version)
		}
		if len(api.sent) != before+1 || api.sent[before].text != want {
			t.Fatalf("%q %s: got %+v, want %s", code, command, api.sent[before:], want)
		}
	}
	check(1, "en", "/help", moe.Admin.Help)
	check(2, "zh-Hans", "/start", zh.Visitor.Start)
	check(2, "zh-Hant", "/start", tw.Visitor.Start)
	check(2, "ru-RU", "/help", i18n.Get("ru").Visitor.Help)
	check(2, "de-AT", "/start", i18n.Get("de").Visitor.Start)
	check(2, "fr", "/help", en.Visitor.Help)
	check(3, "", "/start", en.Visitor.Start)
	click("lang:visitor")
	click("set:visitor:zh_cn_moe")
	check(2, "en", "/start", moe.Visitor.Start)
	click("lang:visitor")
	click("set:visitor:auto")
	check(2, "ZH_TW", "/notification", tw.Common.NotificationOn)
	b = restartBot(t, b, api)
	if b.settings.AdminLang != "zh_cn_moe" || b.settings.VisitorLang != "auto" || b.store.Preference(2).Locale != "zh_tw" {
		t.Fatal(b.settings, b.store.Preference(2))
	}
	for i, action := range []string{"ban", "unban"} {
		if err := b.handleUpdate(t.Context(), panelUpdate(int64(50+i), 1, "do:"+action+":2")); err != nil {
			t.Fatal(err)
		}
		want := []string{tw.Visitor.Banned, tw.Visitor.Unbanned}[i]
		if api.sent[len(api.sent)-1].text != want {
			t.Fatal(api.sent)
		}
	}
	actions, _, err := b.store.Events("actions", 0)
	if err != nil || len(actions) != 5 || actions[0].Kind != "unban" || actions[1].Kind != "ban" || actions[1].Value != "2" {
		t.Fatal(actions, err)
	}
	b.verify, err = verification.New("https://example.org", strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	check(4, "zh", "/start", zh.Verification.Required)
	check(4, "zh-HK", "/start", tw.Verification.Required)
	check(4, "en", "/start", en.Verification.Required)
}

func TestFixedPanelLanguagesSurviveRestart(t *testing.T) {
	for _, pair := range [][2]string{{"zh_tw", "ru"}, {"ru", "de"}, {"de", "zh_tw"}} {
		t.Run(pair[0]+"_"+pair[1], func(t *testing.T) {
			b, api := testBot(t)
			if err := b.panel(t.Context(), "settings", 0); err != nil {
				t.Fatal(err)
			}
			for _, route := range []string{"lang:admin", "set:admin:" + pair[0], "lang:visitor", "set:visitor:" + pair[1]} {
				clickPanelButton(t, b, api, route)
			}
			if len(api.menus) != 2 || api.menus[1] != pair {
				t.Fatal(api.menus)
			}
			b = restartBot(t, b, api)
			if b.adminLang().Code != pair[0] || b.visitorLang("en").Code != pair[1] {
				t.Fatal(b.settings)
			}
		})
	}
}

func TestSettingsAuthorizationAndReplay(t *testing.T) {
	b, api := testBot(t)
	initial := b.settings
	for _, route := range []string{"set:admin:auto", "set:visitor:unknown", "set:admin:en:extra", "set:level:TRACE", "set:retention:0", "set:clear:no", "set:level:DEBUG|users:0"} {
		if err := b.handleUpdate(t.Context(), panelUpdate(1, 1, route)); err != nil || api.panelText != b.adminLang().Admin.Invalid {
			t.Fatal(route, err, api.panelText)
		}
	}
	for _, route := range []string{"set:admin:zh_cn", "set:level:DEBUG", "set:clear:yes"} {
		if err := b.handleUpdate(t.Context(), panelUpdate(2, 9, route)); err != nil {
			t.Fatal(err)
		}
	}
	if b.settings != initial || len(api.menus) != 0 {
		t.Fatal(b.settings)
	}
	api.editErr = errors.New("temporary")
	update := panelUpdate(10, 1, "set:admin:zh_cn")
	if err := b.handleUpdate(t.Context(), update); err == nil {
		t.Fatal("expected edit failure")
	}
	api.editErr = nil
	if err := b.handleUpdate(t.Context(), update); err != nil {
		t.Fatal(err)
	}
	actions, _, err := b.store.Events("actions", 0)
	if err != nil || len(actions) != 1 || actions[0].Kind != "admin" || len(api.menus) != 1 || !strings.Contains(api.panelText, "管理员语言") {
		t.Fatal(actions, err, api.menus, api.panelText)
	}
}

func TestMenuSyncRetry(t *testing.T) {
	b, api := testBot(t)
	now := time.Now()
	b.now = func() time.Time { return now }
	api.menuErr = &telegram.APIError{Code: 429, RetryAfter: 12}
	if err := b.handleUpdate(t.Context(), panelUpdate(1, 1, "set:visitor:zh_cn")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(api.panelText, b.adminLang().Settings.MenusPending) || b.settings.VisitorLang != "zh_cn" {
		t.Fatal(api.panelText)
	}
	api.menuErr = nil
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	err := b.run(ctx, pollFunc(func(_ context.Context, _ int64, timeout int) ([]telegram.Update, error) {
		calls++
		if calls == 1 {
			if timeout != 12 || len(api.menus) != 1 {
				t.Fatal(timeout, api.menus)
			}
			now = now.Add(12 * time.Second)
			return nil, nil
		}
		cancel()
		return nil, ctx.Err()
	}), func(time.Duration) { t.Fatal("unexpected wait") })
	events, _, readErr := b.store.Events("incidents", 0)
	if err != nil || readErr != nil || len(api.menus) != 2 || !b.menuRetry.IsZero() || len(events) != 2 || events[0].Kind != "menus_ok" || events[1].RetryAfter != 12 {
		t.Fatal(events, api.menus, err, readErr)
	}
}

func TestLogSettingsAndHistory(t *testing.T) {
	b, api := testBot(t)
	now := time.Now()
	b.now = func() time.Time { return now }
	if err := b.panel(t.Context(), "settings", 0); err != nil {
		t.Fatal(err)
	}
	click := func(route string) { t.Helper(); clickPanelButton(t, b, api, route) }
	click("logging")
	click("set:retention:7")
	click("set:level:WARN")
	click("set:level:DEBUG")
	if b.LogLevel().Level() != slog.LevelDebug || b.settings.DebugUntil != now.Add(30*time.Minute).Unix() {
		t.Fatal(b.settings)
	}
	b = restartBot(t, b, api)
	if b.LogLevel().Level() != slog.LevelDebug || b.settings.RetentionDays != 7 || effectiveLevel(b.settings, now.Add(30*time.Minute)) != slog.LevelWarn {
		t.Fatal(b.settings)
	}
	b.now = func() time.Time { return now.Add(30 * time.Minute) }
	click("set:level:ERROR")
	if b.LogLevel().Level() != slog.LevelError || b.settings.DebugUntil != 0 {
		t.Fatal(b.settings)
	}
	click("settings")
	for range store.PageSize {
		click("toggle")
	}
	b.failure("poll", errors.New("offline"), time.Second)
	click("home")
	click("status")
	click("logs:actions:0")
	if !strings.Contains(api.panelText, "confirmations") {
		t.Fatal(api.panelText)
	}
	click("logs:actions:1")
	if !strings.Contains(api.panelText, "7 days") {
		t.Fatal(api.panelText)
	}
	click("status")
	click("logs:incidents:0")
	if !strings.Contains(api.panelText, b.adminLang().Logs.PollFailed) {
		t.Fatal(api.panelText)
	}
	click("status")
	click("home")
	click("settings")
	click("logging")
	click("clear-logs")
	click("logging")
	if events, _, err := b.store.Events("incidents", 0); err != nil || len(events) != 1 {
		t.Fatal(events, err)
	}
	click("clear-logs")
	click("set:clear:yes")
	if !strings.Contains(api.panelText, b.adminLang().Logs.Cleared) {
		t.Fatal(api.panelText)
	}
	for _, category := range []string{"actions", "incidents"} {
		if events, _, err := b.store.Events(category, 0); err != nil || len(events) != 0 {
			t.Fatal(events, err)
		}
	}
	if b.settings.RetentionDays != 7 || b.settings.LogLevel != "ERROR" {
		t.Fatal(b.settings)
	}
}
