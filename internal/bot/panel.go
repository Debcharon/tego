package bot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
)

func button(text, data string) telegram.Button { return telegram.Button{Text: text, Data: data} }

// Carry the originating list in callback data so each panel keeps its own navigation.
// Routes without an origin remain valid for panels sent by older versions.
func splitPanelRoute(data string) (route, origin string, valid bool) {
	route, origin, found := strings.Cut(data, "|")
	if found {
		parts := strings.Split(origin, ":")
		if len(parts) != 2 || (parts[0] != "users" && parts[0] != "bans" && parts[0] != "verified") {
			return "", "", false
		}
		page, err := strconv.Atoi(parts[1])
		if err != nil || page < 0 || page > 100000 {
			return "", "", false
		}
	}
	return route, origin, true
}

func panelRoute(route, origin string) string {
	if origin != "" {
		return route + "|" + origin
	}
	return route
}

func (b *Bot) panel(ctx context.Context, route string, replyID int64) error {
	text, buttons, err := b.panelPage(route)
	if err != nil {
		return err
	}
	return b.api.SendPanel(ctx, b.adminID, text, buttons, replyID)
}

func (b *Bot) panelPage(route string) (string, [][]telegram.Button, error) {
	lang := b.adminLang()
	back := []telegram.Button{button(lang.Common.Back, "home")}
	route, origin, valid := splitPanelRoute(route)
	if !valid {
		return lang.Admin.Invalid, [][]telegram.Button{back}, nil
	}
	if origin != "" {
		back[0].Data = origin
	}
	switch {
	case route == "home":
		return fmt.Sprintf(lang.Admin.Home, b.version), [][]telegram.Button{
			{button(lang.Admin.Users, "users:0"), button(lang.Admin.Bans, "bans:0")},
			{button(lang.Admin.Verified, "verified:0"), button(lang.Admin.Status, "status")},
			{button(lang.Admin.Search, "search"), button(lang.Settings.Title, "settings")},
		}, nil
	case route == "status":
		stats, err := b.store.Statistics()
		if err != nil {
			return "", nil, err
		}
		mode := lang.Admin.VerificationOff
		if b.verify != nil {
			mode = lang.Admin.VerificationOn
		}
		uptime := max(time.Duration(0), b.clock().Sub(b.started)).Truncate(time.Second)
		detail := fmt.Sprintf(lang.Admin.StatusDetail, b.version, mode, stats.Users, stats.Banned,
			stats.Verified, stats.ReplyableMessages, uptime, stats.Pending)
		return detail, [][]telegram.Button{
			{button(lang.Logs.Actions, "logs:actions:0"), button(lang.Logs.Incidents, "logs:incidents:0")},
			{button(lang.Common.Refresh, "status")}, back,
		}, nil
	case route == "search":
		return lang.Admin.SearchHint, [][]telegram.Button{back}, nil
	case route == "settings":
		return b.settingsPage()
	case route == "lang:admin" || route == "lang:visitor":
		return b.languagePage(strings.TrimPrefix(route, "lang:"))
	case route == "logging":
		return b.loggingPage()
	case route == "cleared":
		title, buttons, err := b.loggingPage()
		return lang.Logs.Cleared + "\n\n" + title, buttons, err
	case route == "clear-logs":
		return lang.Logs.ClearConfirm, [][]telegram.Button{
			{button(lang.Common.Confirm, "set:clear:yes"), button(lang.Common.Cancel, "logging")},
		}, nil
	case strings.HasPrefix(route, "logs:"):
		return b.eventPage(route)
	case strings.HasPrefix(route, "users:") || strings.HasPrefix(route, "bans:") || strings.HasPrefix(route, "verified:"):
		parts := strings.Split(route, ":")
		if len(parts) != 2 {
			return lang.Admin.Invalid, [][]telegram.Button{back}, nil
		}
		page, err := strconv.Atoi(parts[1])
		if err != nil || page < 0 || page > 100000 {
			return lang.Admin.Invalid, [][]telegram.Button{back}, nil
		}
		filter := "all"
		title := lang.Admin.Users
		if parts[0] == "bans" {
			filter, title = "blocked", lang.Admin.Bans
		}
		if parts[0] == "verified" {
			filter, title = "verified", lang.Admin.Verified
		}
		total, err := b.store.UserCount(filter)
		if err != nil {
			return "", nil, err
		}
		pages := (total + store.PageSize - 1) / store.PageSize
		if pages == 0 {
			pages = 1
		}
		// An action can remove the last user from the originating filtered page.
		if page >= pages {
			page = pages - 1
		}
		listRoute := fmt.Sprintf("%s:%d", parts[0], page)
		users, more, err := b.store.Users(page, filter)
		if err != nil {
			return "", nil, err
		}
		text := title + "\n" + fmt.Sprintf(lang.Admin.ListSummary, page+1, pages, total) + "\n" + lang.Admin.ListLegend + "\n"
		if len(users) == 0 {
			text += lang.Admin.Empty
		}
		buttons := make([][]telegram.Button, 0, len(users)+2)
		for _, u := range users {
			name := strings.NewReplacer("\n", " ", "\r", " ").Replace(u.Name)
			if len([]rune(name)) > 24 {
				name = string([]rune(name)[:24]) + "…"
			}
			markers := ""
			if u.Blocked {
				markers += "🚫 "
			}
			if u.Verified {
				markers += "✓ "
			}
			buttons = append(buttons, []telegram.Button{button(fmt.Sprintf("%s%s · %d", markers, name, u.ID), panelRoute(fmt.Sprintf("user:%d", u.ID), listRoute))})
		}
		nav := []telegram.Button{}
		if page > 0 {
			nav = append(nav, button("◀", fmt.Sprintf("%s:%d", parts[0], page-1)))
		}
		if more {
			nav = append(nav, button("▶", fmt.Sprintf("%s:%d", parts[0], page+1)))
		}
		if len(nav) > 0 {
			buttons = append(buttons, nav)
		}
		buttons = append(buttons, back)
		return text, buttons, nil
	case strings.HasPrefix(route, "user:"):
		id := parseUserID(strings.TrimPrefix(route, "user:"))
		if id == 0 {
			return lang.Admin.Invalid, [][]telegram.Button{back}, nil
		}
		u, found, err := b.store.User(id)
		if err != nil {
			return "", nil, err
		}
		if !found {
			return lang.Admin.UserNotFound, [][]telegram.Button{back}, nil
		}
		blocked, verified := lang.Common.No, lang.Common.No
		if u.Blocked {
			blocked = lang.Common.Yes
		}
		if u.Verified {
			verified = lang.Common.Yes
		}
		lastSeen := lang.Admin.LastSeenUnknown
		if u.LastSeen > 0 {
			lastSeen = time.Unix(u.LastSeen, 0).UTC().Format("2006-01-02 15:04:05 UTC")
		}
		text := fmt.Sprintf(lang.Admin.UserDetail, u.Name, u.ID, blocked, verified, lastSeen)
		buttons := [][]telegram.Button{}
		if id != b.adminID {
			action, label := "ban", lang.Admin.Ban
			if u.Blocked {
				action, label = "unban", lang.Admin.Unban
			}
			buttons = append(buttons, []telegram.Button{button(label, panelRoute(fmt.Sprintf("confirm:%s:%d", action, id), origin))})
			if u.Verified {
				buttons = append(buttons, []telegram.Button{button(lang.Admin.Unverify, panelRoute(fmt.Sprintf("confirm:unverify:%d", id), origin))})
			}
		}
		buttons = append(buttons, back)
		return text, buttons, nil
	case strings.HasPrefix(route, "confirm:"):
		parts := strings.Split(route, ":")
		if len(parts) != 3 {
			return lang.Admin.Invalid, [][]telegram.Button{back}, nil
		}
		id := parseUserID(parts[2])
		if id == 0 || id == b.adminID || !validPanelAction(parts[1]) {
			return lang.Admin.Invalid, [][]telegram.Button{back}, nil
		}
		u, found, err := b.store.User(id)
		if err != nil {
			return "", nil, err
		}
		if !found {
			return lang.Admin.UserNotFound, [][]telegram.Button{back}, nil
		}
		return fmt.Sprintf(lang.Admin.ConfirmAction, b.panelActionLabel(parts[1]), u.Name, id), [][]telegram.Button{
			{button(lang.Common.Confirm, panelRoute("do:"+parts[1]+":"+parts[2], origin)), button(lang.Common.Cancel, panelRoute("user:"+parts[2], origin))},
		}, nil
	}
	return lang.Admin.Invalid, [][]telegram.Button{back}, nil
}

func parseUserID(value string) int64 {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 || strings.HasPrefix(value, "+") {
		return 0
	}
	return id
}

func (b *Bot) applyPanelAction(ctx context.Context, action string, id, updateID int64) error {
	p, found := b.store.LookupPreference(id)
	if !found || id == b.adminID {
		return nil
	}
	var notice string
	switch action {
	case "unverify":
		changed, err := b.store.RevokeVerification(updateID, id)
		if changed && err == nil {
			slog.Info("Moderation action", "action", action)
		}
		return err
	case "ban":
		if p.Blocked {
			return nil
		}
		p.Blocked, notice = true, b.userLang(id).Visitor.Banned
	case "unban":
		if !p.Blocked {
			return nil
		}
		p.Blocked, notice = false, b.userLang(id).Visitor.Unbanned
	default:
		return nil
	}
	if err := b.store.SetPreferenceForUpdate(updateID, id, p, action); err != nil {
		return err
	}
	slog.Info("Moderation action", "action", action)
	b.notify(ctx, id, notice)
	return nil
}

func validPanelAction(action string) bool {
	return action == "ban" || action == "unban" || action == "unverify"
}

func (b *Bot) panelActionLabel(action string) string {
	lang := b.adminLang()
	switch action {
	case "ban":
		return lang.Admin.Ban
	case "unban":
		return lang.Admin.Unban
	default:
		return lang.Admin.Unverify
	}
}

func (b *Bot) callback(ctx context.Context, query *telegram.CallbackQuery, updateID int64) error {
	if query == nil {
		return nil
	}
	if query.From.ID != b.adminID || query.Message == nil || query.Message.Chat.ID != b.adminID || query.Message.Chat.Type != "private" {
		return b.api.AnswerCallback(ctx, query.ID, b.visitorLang(i18n.Detect(query.From.LanguageCode)).Common.NotAdmin, true)
	}
	if err := b.api.AnswerCallback(ctx, query.ID, "", false); err != nil {
		return err
	}
	route, origin, valid := splitPanelRoute(query.Data)
	if !valid {
		return b.editCallback(ctx, query.Message.MessageID, "invalid")
	}
	if strings.HasPrefix(route, "set:") {
		if origin != "" {
			return b.editCallback(ctx, query.Message.MessageID, "invalid")
		}
		destination, err := b.changeSetting(ctx, route, updateID)
		if err != nil {
			return err
		}
		route = destination
	} else if route == "toggle" {
		if err := b.toggleNotification(updateID, b.adminID); err != nil {
			return err
		}
		slog.Info("Reply confirmations changed")
		route = "settings"
	} else if strings.HasPrefix(route, "do:") {
		action, id, ok := b.panelAction(route)
		if !ok {
			return b.editCallback(ctx, query.Message.MessageID, "invalid")
		}
		if err := b.applyPanelAction(ctx, action, id, updateID); err != nil {
			return err
		}
		route = fmt.Sprintf("user:%d", id)
	}
	return b.editCallback(ctx, query.Message.MessageID, panelRoute(route, origin))
}

// A committed action can be replayed when editing the panel failed. Refresh the
// panel from the stored state without applying the action or notifying again.
func (b *Bot) resumeCallback(ctx context.Context, query *telegram.CallbackQuery) error {
	if query == nil || query.From.ID != b.adminID || query.Message == nil || query.Message.Chat.ID != b.adminID || query.Message.Chat.Type != "private" {
		return nil
	}
	data, origin, valid := splitPanelRoute(query.Data)
	if !valid {
		return nil
	}
	route := "settings"
	if strings.HasPrefix(data, "set:") {
		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return nil
		}
		route = settingsDestination(parts[1])
	} else if data != "toggle" {
		_, id, ok := b.panelAction(data)
		if !ok {
			return nil
		}
		route = fmt.Sprintf("user:%d", id)
	}
	return b.editCallback(ctx, query.Message.MessageID, panelRoute(route, origin))
}

func (b *Bot) editCallback(ctx context.Context, messageID int64, route string) error {
	text, buttons, err := b.panelPage(route)
	if err != nil {
		return err
	}
	err = b.api.EditPanel(ctx, b.adminID, messageID, text, buttons)
	var apiErr *telegram.APIError
	if errors.As(err, &apiErr) && apiErr.Code == 400 && strings.Contains(apiErr.Description, "message is not modified") {
		return nil
	}
	return err
}

func (b *Bot) panelAction(route string) (string, int64, bool) {
	parts := strings.Split(route, ":")
	if len(parts) != 3 || parts[0] != "do" || !validPanelAction(parts[1]) {
		return "", 0, false
	}
	id := parseUserID(parts[2])
	return parts[1], id, id > 0 && id != b.adminID
}
