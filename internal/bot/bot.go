package bot

import (
	"context"
	"log/slog"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
	"github.com/Debcharon/tego/internal/verification"
)

type BotAPI interface {
	SetCommands(context.Context, int64, string, string) error
	Send(context.Context, int64, string, int64) error
	Forward(context.Context, int64, int64, int64) (telegram.Message, error)
	Copy(context.Context, int64, int64, int64) error
	SendVerification(context.Context, int64, string, string, string) error
	ClearVerification(context.Context, int64, string) error
	SendPanel(context.Context, int64, string, [][]telegram.Button, int64) error
	EditPanel(context.Context, int64, int64, string, [][]telegram.Button) error
	AnswerCallback(context.Context, string, string, bool) error
}
type Bot struct {
	adminID   int64
	version   string
	store     *store.Store
	api       BotAPI
	settings  store.Settings
	started   time.Time
	menuRetry time.Time
	issues    map[string]issue
	level     logLevel
	username  string
	verify    *verification.Config
	flood     floodGuard
	now       func() time.Time
}

func (b *Bot) adminLang() *i18n.Language {
	return i18n.Get(b.settings.AdminLang)
}

func (b *Bot) userLang(id int64) *i18n.Language {
	if id == b.adminID {
		return b.adminLang()
	}
	return b.visitorLang(b.store.Preference(id).Locale)
}

func (b *Bot) visitorLang(locale string) *i18n.Language {
	if b.settings.VisitorLang != "auto" {
		locale = b.settings.VisitorLang
	}
	return i18n.Get(locale)
}

func (b *Bot) say(ctx context.Context, chatID int64, text string) error {
	return b.api.Send(ctx, chatID, text, 0)
}

func (b *Bot) handle(ctx context.Context, m *telegram.Message, updateID int64) error {
	if m == nil || m.From == nil || m.Chat.Type != "private" {
		return nil
	}
	if done, err := b.store.Delivered(updateID); err != nil {
		return err
	} else if done {
		return nil
	}
	locale := i18n.Detect(m.From.LanguageCode)
	visitor := m.From.ID != b.adminID
	if visitor {
		if !b.limitVisitor(ctx, m.From.ID, m.Chat.ID, updateID, locale) {
			return nil
		}
		if b.store.Preference(m.From.ID).Blocked {
			b.blockedAlert(ctx, m.From.ID, m.Chat.ID, locale)
			return nil
		}
	}
	if err := b.store.InitUser(m.From.ID, m.From.FullName(), locale); err != nil {
		return err
	}
	command, isCommand := parseCommand(m.Text, b.username)
	if visitor && b.verify != nil {
		if m.WebAppData != nil {
			return b.acceptVerification(ctx, m, updateID)
		}
		verified, err := b.store.IsVerified(m.From.ID)
		if err != nil {
			return err
		}
		if !verified && command != "help" {
			return b.promptVerification(ctx, m, command == "start")
		}
	}
	if isCommand {
		return b.command(ctx, m, command, updateID)
	}
	return b.message(ctx, m, updateID)
}

func (b *Bot) handleUpdate(ctx context.Context, update telegram.Update) error {
	if update.CallbackQuery != nil {
		if done, err := b.store.Delivered(update.UpdateID); err != nil {
			return err
		} else if done {
			return b.resumeCallback(ctx, update.CallbackQuery)
		}
		return b.callback(ctx, update.CallbackQuery, update.UpdateID)
	}
	return b.handle(ctx, update.Message, update.UpdateID)
}

func New(s *store.Store, api BotAPI, username string, adminID int64, verify *verification.Config, version string) (*Bot, error) {
	cfg, err := s.LoadSettings()
	if err != nil {
		return nil, err
	}
	b := &Bot{
		store: s, api: api, settings: cfg,
		username: username, adminID: adminID, verify: verify, version: version,
		started: time.Now(), issues: make(map[string]issue),
	}
	b.level.set(cfg)
	return b, nil
}

func (b *Bot) LogLevel() slog.Leveler { return &b.level }
