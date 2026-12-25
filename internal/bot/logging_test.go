package bot

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
)

func TestIncidentRedactionAndRecovery(t *testing.T) {
	b, _ := testBot(t)
	var output bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: b.LogLevel()})))
	now := time.Now()
	b.now = func() time.Time { return now }
	failure := &telegram.APIError{Code: 429, RetryAfter: 19, Description: "private-message 987654321 bot-secret"}
	for range 6 {
		b.failure("poll", failure, time.Second)
	}
	if strings.Count(output.String(), "level=WARN") != 1 || strings.Count(output.String(), "level=ERROR") != 1 {
		t.Fatal(output.String())
	}
	if err := b.handleUpdate(t.Context(), panelUpdate(10, 1, "set:level:DEBUG")); err != nil {
		t.Fatal(err)
	}
	b.failure("poll", failure, time.Second)
	b.recovered("poll")
	b.recovered("poll")
	events, _, err := b.store.Events("incidents", 0)
	if err != nil || len(events) != 2 || events[0].Kind != "poll_ok" || events[1].Count != 7 || events[1].Code != 429 || events[1].RetryAfter != 19 {
		t.Fatal(events, err)
	}
	if !strings.Contains(output.String(), "level=DEBUG") || !strings.Contains(b.eventText("incidents", events[1]), "×7") {
		t.Fatal(output.String(), events)
	}
	if err := b.store.InitUser(987654321, "display-name", "en"); err != nil {
		t.Fatal(err)
	}
	if err := b.handleUpdate(t.Context(), panelUpdate(11, 1, "do:ban:987654321")); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private-message", "987654321", "bot-secret", "display-name"} {
		if strings.Contains(output.String()+fmt.Sprint(events), secret) {
			t.Fatal("sensitive data in service logs or incident history")
		}
	}
}

func TestQueueWarningAndRecovery(t *testing.T) {
	b, _ := testBot(t)
	for i := int64(1); i <= backlogThreshold; i++ {
		if err := b.store.Enqueue(store.PendingForward{UpdateID: i, SenderID: i, DueMS: time.Now().Add(time.Hour).UnixMilli()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.store.AdvanceOffset(100); err != nil {
		t.Fatal(err)
	}
	status, _, err := b.panelPage("status")
	if err != nil || !strings.Contains(status, fmt.Sprintf("Pending forwards: %d", backlogThreshold)) || !strings.Contains(status, "Uptime:") {
		t.Fatal(status, err)
	}
	for range 2 {
		if _, err := b.retryForward(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.store.DropForward(1); err != nil {
		t.Fatal(err)
	}
	if _, err := b.retryForward(t.Context()); err != nil {
		t.Fatal(err)
	}
	events, _, err := b.store.Events("incidents", 0)
	if err != nil || len(events) != 2 || events[0].Kind != "backlog_ok" || events[1].Kind != "backlog" || events[1].Count != 1 {
		t.Fatal(events, err)
	}
}

func TestHistoryUsesCurrentAdminLanguage(t *testing.T) {
	b, _ := testBot(t)
	if err := b.handleUpdate(t.Context(), panelUpdate(1, 1, "set:retention:7")); err != nil {
		t.Fatal(err)
	}
	b.failure("poll", &telegram.APIError{Code: 429, RetryAfter: 12}, 0)
	b.recovered("poll")
	for i, code := range i18n.Codes() {
		if err := b.handleUpdate(t.Context(), panelUpdate(int64(i+2), 1, "set:admin:"+code)); err != nil {
			t.Fatal(err)
		}
		l := i18n.Get(code)
		for route, want := range map[string][]string{
			"logs:actions:0":   {l.Logs.Actions, l.Logs.ActionRetention + " " + fmt.Sprintf(l.Logs.Days, 7)},
			"logs:incidents:0": {l.Logs.Incidents, l.Logs.PollFailed, l.Logs.Throttled, fmt.Sprintf(l.Logs.RetrySeconds, 12), l.Logs.PollResumed},
		} {
			page, _, err := b.panelPage(route)
			if err != nil {
				t.Fatal(err)
			}
			for _, label := range want {
				if !strings.Contains(page, label) {
					t.Errorf("%s %s missing %q in %s", code, route, label, page)
				}
			}
		}
		for _, category := range []string{"actions", "incidents"} {
			got := b.eventText(category, store.Event{Kind: "unknown", Value: "untrusted"})
			if got != l.Logs.UnknownEvent {
				t.Errorf("unexpected fallback %q", got)
			}
		}
	}
}
