package bot

import (
	"context"
	"fmt"
	"strings"

	"github.com/Debcharon/tego/internal/telegram"
)

func parseCommand(text, username string) (string, bool) {
	if !strings.HasPrefix(text, "/") {
		return "", false
	}
	// Only the first word matters, including for /start with a deep-link payload.
	first := strings.Fields(text)[0]
	command, mention, addressed := strings.Cut(first[1:], "@")
	if addressed && !strings.EqualFold(mention, username) {
		return "", false
	}
	return strings.ToLower(command), true
}

func (b *Bot) command(ctx context.Context, m *telegram.Message, command string, updateID int64) error {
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
	case "notification":
		if id == admin {
			return b.say(ctx, m.Chat.ID, "nonexistent_command")
		}
		if err := b.toggleNotification(updateID, id); err != nil {
			return err
		}
		b.notify(ctx, m.Chat.ID, b.notificationStatus(id))
		return nil
	case "info":
		if id != admin || m.Chat.ID != admin {
			return b.say(ctx, m.Chat.ID, "not_an_admin")
		}
		if m.ReplyToMessage == nil {
			return b.say(ctx, admin, "reply_to_no_message")
		}
		replyID := m.ReplyToMessage.MessageID
		sender, found, err := b.store.Sender(replyID)
		if err != nil {
			return err
		}
		if !found {
			return b.say(ctx, admin, "reply_to_message_no_data")
		}
		return b.panel(ctx, fmt.Sprintf("user:%d", sender), replyID)
	default:
		return b.say(ctx, m.Chat.ID, "nonexistent_command")
	}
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
