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
	lang := b.userLang(id)
	switch command {
	case "start":
		if id == admin && m.Chat.ID == admin {
			return b.panel(ctx, "home", 0)
		}
		return b.say(ctx, m.Chat.ID, lang.Visitor.Start)
	case "help":
		help := lang.Visitor.Help
		if id == admin {
			help = lang.Admin.Help
		}
		return b.say(ctx, m.Chat.ID, fmt.Sprintf(help, b.version))
	case "notification":
		if id == admin {
			return b.say(ctx, m.Chat.ID, lang.Common.UnknownCommand)
		}
		if err := b.toggleNotification(updateID, id); err != nil {
			return err
		}
		b.notify(ctx, m.Chat.ID, b.notificationStatus(id))
		return nil
	case "info":
		if id != admin || m.Chat.ID != admin {
			return b.say(ctx, m.Chat.ID, lang.Common.NotAdmin)
		}
		if m.ReplyToMessage == nil {
			return b.say(ctx, admin, lang.Admin.ReplyRequired)
		}
		replyID := m.ReplyToMessage.MessageID
		sender, found, err := b.store.Sender(replyID)
		if err != nil {
			return err
		}
		if !found {
			return b.say(ctx, admin, lang.Admin.SenderNotFound)
		}
		return b.panel(ctx, fmt.Sprintf("user:%d", sender), replyID)
	default:
		return b.say(ctx, m.Chat.ID, lang.Common.UnknownCommand)
	}
}

func (b *Bot) toggleNotification(updateID, id int64) error {
	p := b.store.Preference(id)
	p.Notification = !p.Notification
	action := ""
	if id == b.adminID {
		action = "notification"
	}
	return b.store.SetPreferenceForUpdate(updateID, id, p, action)
}

func (b *Bot) notificationStatus(id int64) string {
	if b.store.Preference(id).Notification {
		return b.userLang(id).Common.NotificationOn
	}
	return b.userLang(id).Common.NotificationOff
}
