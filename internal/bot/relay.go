package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
)

func (b *Bot) notify(ctx context.Context, chatID int64, text string) {
	if err := b.api.Send(ctx, chatID, text, 0); err != nil {
		log.Printf("optional notification to %d failed: %v", chatID, err)
	}
}

func (b *Bot) message(ctx context.Context, m *telegram.Message, updateID int64) error {
	admin := b.adminID
	if m.From.ID == admin {
		if m.ReplyToMessage == nil {
			// A numeric reply is always a message to the visitor. Only standalone IDs search.
			if id := parseUserID(strings.TrimSpace(m.Text)); m.Chat.ID == admin && id > 0 {
				return b.panel(ctx, fmt.Sprintf("user:%d", id), 0)
			}
			return b.say(ctx, admin, "reply_to_no_message")
		}
		sender, ok, err := b.store.Sender(m.ReplyToMessage.MessageID)
		if err != nil {
			return err
		}
		if !ok {
			return b.say(ctx, admin, "reply_to_message_no_data")
		}
		if err := b.api.Copy(ctx, sender, m.Chat.ID, m.MessageID); err != nil {
			var apiErr *telegram.APIError
			if errors.As(err, &apiErr) && apiErr.Code == 400 {
				b.notify(ctx, admin, b.text("reply_type_not_supported"))
				return nil
			}
			if errors.As(err, &apiErr) && apiErr.Code == 403 {
				b.notify(ctx, admin, b.text("blocked_alert"))
				return nil
			}
			return err
		}
		if err := b.store.MarkDelivered(updateID); err != nil {
			return err
		}
		if b.store.Preference(admin).Notification {
			p := b.store.Preference(sender)
			b.notify(ctx, admin, fmt.Sprintf(b.text("reply_message_sent"), p.Name, sender))
		}
		return nil
	}
	f := store.PendingForward{UpdateID: updateID, SenderID: m.From.ID, ChatID: m.Chat.ID, MessageID: m.MessageID}
	pending, err := b.store.PendingFor(f.SenderID)
	if err != nil {
		return err
	}
	if pending {
		f.DueMS = b.clock().UnixMilli()
		return b.store.Enqueue(f)
	}
	return b.forward(ctx, f, false)
}

func (b *Bot) forward(ctx context.Context, f store.PendingForward, queued bool) error {
	forwarded, err := b.api.Forward(ctx, b.adminID, f.ChatID, f.MessageID)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if isPermanent(err) {
			if queued {
				if err := b.store.DropForward(f.UpdateID); err != nil {
					return err
				}
			}
			log.Printf("update %d could not be forwarded: %v", f.UpdateID, err)
			b.notify(ctx, f.ChatID, b.text("forward_failed"))
			return nil
		}
		var apiErr *telegram.APIError
		if errors.As(err, &apiErr) && apiErr.Code == 429 {
			return err
		}
		if !queued && (apiErr == nil || apiErr.Code < 500 || apiErr.Code >= 600) {
			return err
		}
		delay := min(time.Second<<min(f.Attempts, 5), 30*time.Second)
		f.Attempts++
		f.DueMS = b.clock().Add(delay).UnixMilli()
		log.Printf("forward %d failed (attempt %d, retry in %s): %v", f.UpdateID, f.Attempts, delay, err)
		if f.Attempts == 5 {
			log.Printf("WARNING: repeated failure forwarding update %d", f.UpdateID)
		}
		return b.store.Enqueue(f)
	}
	if err := b.store.Link(f.UpdateID, forwarded.MessageID, f.SenderID); err != nil {
		return err
	}
	if b.store.Preference(f.SenderID).Notification {
		b.notify(ctx, f.ChatID, b.text("message_received_notification"))
	}
	return nil
}

// Retry at most one message before polling, so a backlog cannot starve incoming updates.
func (b *Bot) retryForward(ctx context.Context) (int, error) {
	f, ok, err := b.store.NextForward()
	if !ok || err != nil {
		return 60, err
	}
	if remaining := f.DueMS - b.clock().UnixMilli(); remaining > 0 {
		return int(min(60, (remaining+999)/1000)), nil
	}
	if b.verify != nil {
		verified, err := b.store.IsVerified(f.SenderID)
		if err != nil {
			return 0, err
		}
		if !verified {
			if err := b.store.DropForward(f.UpdateID); err != nil {
				return 0, err
			}
			b.notify(ctx, f.ChatID, b.text("verification_failed"))
			return 0, nil
		}
	}
	return 0, b.forward(ctx, f, true)
}
