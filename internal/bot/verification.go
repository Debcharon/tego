package bot

import (
	"context"
	"time"

	"github.com/Debcharon/tego/internal/telegram"
)

const promptCooldown = 30 * time.Second

func (b *Bot) promptVerification(ctx context.Context, m *telegram.Message, force bool) error {
	now := b.clock().Unix()
	nonce, expiresAt, promptedAt, err := b.store.Challenge(m.From.ID, now)
	if err != nil {
		return err
	}
	if !force && promptedAt > 0 && now-promptedAt < int64(promptCooldown.Seconds()) {
		return nil
	}
	lang := b.userLang(m.From.ID)
	if err := b.api.SendVerification(ctx, m.Chat.ID, lang.Verification.Required,
		lang.Verification.Button, b.verify.ChallengeURL(m.From.ID, expiresAt, nonce)); err != nil {
		return err
	}
	return b.store.MarkChallengePrompted(m.From.ID, nonce, now)
}

func (b *Bot) acceptVerification(ctx context.Context, m *telegram.Message, updateID int64) error {
	lang := b.userLang(m.From.ID)
	now := b.clock().Unix()
	nonce, valid := b.verify.ParseProof(m.WebAppData.Data, m.From.ID, now)
	if !valid {
		return b.say(ctx, m.Chat.ID, lang.Verification.Failed)
	}
	accepted, err := b.store.ConsumeProof(updateID, m.From.ID, nonce, now)
	if err != nil {
		return err
	}
	if !accepted {
		return b.say(ctx, m.Chat.ID, lang.Verification.Failed)
	}
	if err := b.api.ClearVerification(ctx, m.Chat.ID, lang.Verification.Success); err != nil {
		b.failure("confirmation", err, 0)
		return nil
	}
	return nil
}
