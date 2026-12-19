package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/Debcharon/tego/internal/telegram"
)

func parseCommand(text, username string) (string, []string, bool) {
	if !strings.HasPrefix(text, "/") {
		return "", nil, false
	}
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return "", nil, false
	}
	command := strings.TrimPrefix(parts[0], "/")
	if index := strings.IndexByte(command, '@'); index >= 0 {
		if !strings.EqualFold(command[index+1:], username) {
			return "", nil, false
		}
		command = command[:index]
	}
	return strings.ToLower(command), parts[1:], true
}

func (b *Bot) command(ctx context.Context, m *telegram.Message, command string, args []string, updateID int64) error {
	id := m.From.ID
	admin := b.adminID
	switch command {
	case "start":
		if id == admin && m.Chat.ID == admin {
			return b.panel(ctx, "home", 0)
		}
		return b.say(ctx, m.Chat.ID, "start")
	case "help":
		key := "help_user"
		if id == admin {
			key = "help_admin"
		}
		return b.api.Send(ctx, m.Chat.ID, fmt.Sprintf(b.text(key), b.version), 0)
	case "status":
		if id == admin {
			state := b.text("status_verification_off")
			if b.verify != nil {
				state = b.text("status_verification_on")
			}
			return b.api.Send(ctx, m.Chat.ID, fmt.Sprintf(b.text("status_admin"), b.version, state), 0)
		}
		return b.say(ctx, m.Chat.ID, "status_user")
	case "notification":
		if err := b.toggleNotification(updateID, id); err != nil {
			return err
		}
		b.notify(ctx, m.Chat.ID, b.notificationStatus(id))
		return nil
	case "banlist", "search", "info", "ban", "unban", "unverify":
		if id != admin || m.Chat.ID != admin {
			return b.say(ctx, m.Chat.ID, "not_an_admin")
		}
	default:
		return b.say(ctx, m.Chat.ID, "nonexistent_command")
	}

	switch command {
	case "banlist":
		return b.panel(ctx, "bans:0", 0)
	case "search":
		if len(args) != 1 {
			return b.say(ctx, admin, "search_hint")
		}
		target := parseUserID(args[0])
		if target == 0 {
			return b.say(ctx, admin, "user_not_found")
		}
		return b.panel(ctx, fmt.Sprintf("user:%d", target), 0)
	}

	var target, replyID int64
	if m.ReplyToMessage != nil {
		replyID = m.ReplyToMessage.MessageID
		sender, found, err := b.store.Sender(replyID)
		if err != nil {
			return err
		}
		if !found {
			return b.say(ctx, admin, "reply_to_message_no_data")
		}
		target = sender
	} else if command == "info" {
		return b.say(ctx, admin, "reply_to_no_message")
	} else if len(args) == 1 {
		target = parseUserID(args[0])
		if target == 0 {
			return b.say(ctx, admin, "user_not_found")
		}
	} else {
		return b.say(ctx, admin, "reply_or_enter_id")
	}

	if command == "info" {
		return b.panel(ctx, fmt.Sprintf("user:%d", target), replyID)
	}
	result, err := b.applyAction(ctx, command, target, updateID)
	if err != nil {
		return err
	}
	b.notify(ctx, admin, result)
	return nil
}

func parseUserID(value string) int64 {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 || strings.HasPrefix(value, "+") {
		return 0
	}
	return id
}

func (b *Bot) toggleNotification(updateID, id int64) error {
	p := b.store.Preference(id)
	p.Notification = !p.Notification
	return b.store.SetPreferenceForUpdate(updateID, id, p)
}

func (b *Bot) notificationStatus(id int64) string {
	if b.store.Preference(id).Notification {
		return b.text("notification_on")
	}
	return b.text("notification_off")
}

// Commands and confirmed panel actions share the same state changes and visitor notifications.
func (b *Bot) applyAction(ctx context.Context, action string, id, updateID int64) (string, error) {
	if id == b.adminID {
		return b.text("admin_protected"), nil
	}
	p, found := b.store.LookupPreference(id)
	if !found {
		return b.text("user_not_found"), nil
	}
	var adminKey, visitorKey string
	switch action {
	case "unverify":
		revoked, err := b.store.RevokeVerification(updateID, id)
		if err != nil {
			return "", err
		}
		if !revoked {
			return b.text("unverify_not_verified"), nil
		}
		return fmt.Sprintf(b.text("unverify_done"), id), nil
	case "ban":
		adminKey, visitorKey = "ban_user", "be_blocked_alert"
	case "unban":
		adminKey, visitorKey = "unban_user", "be_unbanned"
	default:
		return b.text("panel_invalid"), nil
	}
	p.Blocked = action == "ban"
	if err := b.store.SetPreferenceForUpdate(updateID, id, p); err != nil {
		return "", err
	}
	b.notify(ctx, id, b.text(visitorKey))
	return fmt.Sprintf(b.text(adminKey), p.Name, id), nil
}
