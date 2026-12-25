package bot

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
)

func (b *Bot) eventPage(route string) (string, [][]telegram.Button, error) {
	lang := b.adminLang()
	back := []telegram.Button{button(lang.Common.Back, "status")}
	parts := strings.Split(route, ":")
	if len(parts) != 3 || (parts[1] != "actions" && parts[1] != "incidents") {
		return lang.Admin.Invalid, [][]telegram.Button{back}, nil
	}
	category := parts[1]
	page, err := strconv.Atoi(parts[2])
	if err != nil || page < 0 || page > 100000 {
		return lang.Admin.Invalid, [][]telegram.Button{back}, nil
	}
	events, more, err := b.store.Events(category, page)
	if err != nil {
		return "", nil, err
	}
	title := lang.Logs.Actions
	if category == "incidents" {
		title = lang.Logs.Incidents
	}
	var text strings.Builder
	fmt.Fprintf(&text, "%s · %d · UTC\n", title, page+1)
	if len(events) == 0 {
		text.WriteString("\n" + lang.Logs.NoEvents)
	}
	for _, e := range events {
		fmt.Fprintf(&text, "\n%s  %s", time.Unix(e.CreatedAt, 0).UTC().Format("01-02 15:04"), b.eventText(category, e))
	}
	var rows [][]telegram.Button
	var nav []telegram.Button
	prefix := "logs:" + category + ":"
	if page > 0 {
		nav = append(nav, button("◀", prefix+strconv.Itoa(page-1)))
	}
	nav = append(nav, button(lang.Common.Refresh, route))
	if more {
		nav = append(nav, button("▶", prefix+strconv.Itoa(page+1)))
	}
	rows = append(rows, nav, back)
	return text.String(), rows, nil
}

func (b *Bot) eventText(category string, e store.Event) string {
	lang := b.adminLang()
	logs := &lang.Logs
	if category == "actions" {
		switch e.Kind {
		case "admin":
			return logs.ActionAdmin + " " + b.languageName(e.Value)
		case "visitor":
			return logs.ActionVisitor + " " + b.languageName(e.Value)
		case "notification":
			if e.Value == "true" {
				return lang.Common.NotificationOn
			}
			return lang.Common.NotificationOff
		case "retention":
			n, _ := strconv.Atoi(e.Value)
			return logs.ActionRetention + " " + fmt.Sprintf(logs.Days, n)
		case "level":
			if e.Value == "DEBUG" {
				return logs.ActionLevel + " " + logs.DebugButton
			}
			return logs.ActionLevel + " " + e.Value
		case "ban":
			return logs.ActionBan + " " + e.Value
		case "unban":
			return logs.ActionUnban + " " + e.Value
		case "unverify":
			return logs.ActionUnverify + " " + e.Value
		default:
			return logs.UnknownEvent
		}
	}
	label := incidentLabel(logs, e.Kind)
	if e.Code == 429 {
		label += " · " + logs.Throttled
	}
	if e.Code != 0 {
		label += fmt.Sprintf(" (%d)", e.Code)
	}
	if e.RetryAfter > 0 {
		label += " · " + fmt.Sprintf(logs.RetrySeconds, e.RetryAfter)
	}
	if e.Count > 1 {
		label += fmt.Sprintf(" ×%d", e.Count)
	}
	return label
}

// Keep stored incident kinds independent of the language used to view them.
func incidentLabel(logs *i18n.Logs, kind string) string {
	switch kind {
	case "poll":
		return logs.PollFailed
	case "poll_ok":
		return logs.PollResumed
	case "menus":
		return logs.MenusFailed
	case "menus_ok":
		return logs.MenusSynced
	case "throttle":
		return logs.RetryDelayed
	case "throttle_ok":
		return logs.RetryResumed
	case "forward":
		return logs.ForwardQueued
	case "forward_ok":
		return logs.ForwardRetried
	case "update":
		return logs.UpdateFailed
	case "update_ok":
		return logs.UpdateRetried
	case "copy":
		return logs.ReplyFailed
	case "rejected":
		return logs.Rejected
	case "notice":
		return logs.NoticeFailed
	case "confirmation":
		return logs.ConfirmationFailed
	case "database":
		return logs.DatabaseFailed
	case "backlog":
		return logs.Backlog
	case "backlog_ok":
		return logs.BacklogCleared
	default:
		return logs.UnknownEvent
	}
}
