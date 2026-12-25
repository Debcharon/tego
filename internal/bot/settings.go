package bot

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
	"github.com/Debcharon/tego/internal/telegram"
)

const debugDuration = 30 * time.Minute

func (b *Bot) languageName(code string) string {
	if code == "auto" {
		return b.adminLang().Settings.Automatic
	}
	return i18n.Get(code).Name
}

func (b *Bot) settingsPage() (string, [][]telegram.Button, error) {
	lang := b.adminLang()
	current := fmt.Sprintf(lang.Settings.Detail,
		b.languageName(b.settings.AdminLang), b.languageName(b.settings.VisitorLang),
		b.notificationStatus(b.adminID), effectiveLevel(b.settings, b.clock()))
	if !b.menuRetry.IsZero() {
		current += "\n" + lang.Settings.MenusPending
	}
	return current, [][]telegram.Button{
		{button(lang.Settings.AdminLanguage, "lang:admin"), button(lang.Settings.VisitorLanguage, "lang:visitor")},
		{button(lang.Settings.ToggleNotification, "toggle")},
		{button(lang.Logs.Settings, "logging")},
		{button(lang.Common.Back, "home")},
	}, nil
}

func selected(label string, active bool) string {
	if active {
		return "✓ " + label
	}
	return label
}

func (b *Bot) languagePage(role string) (string, [][]telegram.Button, error) {
	lang := b.adminLang()
	title, current := lang.Settings.AdminLanguage, b.settings.AdminLang
	options := i18n.Codes()
	if role == "visitor" {
		title, current = lang.Settings.VisitorLanguage, b.settings.VisitorLang
		options = append([]string{"auto"}, options...)
	}
	var rows [][]telegram.Button
	for _, code := range options {
		rows = append(rows, []telegram.Button{button(selected(b.languageName(code), current == code), "set:"+role+":"+code)})
	}
	rows = append(rows, []telegram.Button{button(lang.Common.Back, "settings")})
	return title, rows, nil
}

func (b *Bot) loggingPage() (string, [][]telegram.Button, error) {
	lang := b.adminLang()
	cfg := b.settings
	level := effectiveLevel(cfg, b.clock()).String()
	title := fmt.Sprintf(lang.Logs.Detail, level, cfg.RetentionDays)
	if level == "DEBUG" {
		title += "\n" + fmt.Sprintf(lang.Logs.DebugUntil, time.Unix(cfg.DebugUntil, 0).UTC().Format("01-02 15:04:05"), cfg.LogLevel)
	}
	var levels, days []telegram.Button
	for _, v := range []string{"INFO", "WARN", "ERROR"} {
		levels = append(levels, button(selected(v, level == v), "set:level:"+v))
	}
	for _, n := range []int{7, 30, 90} {
		days = append(days, button(selected(fmt.Sprintf(lang.Logs.Days, n), cfg.RetentionDays == n), "set:retention:"+strconv.Itoa(n)))
	}
	return title, [][]telegram.Button{
		levels, {button(lang.Logs.DebugButton, "set:level:DEBUG")}, days,
		{button(lang.Logs.Clear, "clear-logs")},
		{button(lang.Common.Back, "settings")},
	}, nil
}

func settingsDestination(key string) string {
	switch key {
	case "admin", "visitor":
		return "settings"
	case "clear":
		return "cleared"
	case "level", "retention":
		return "logging"
	default:
		return "invalid"
	}
}

func (b *Bot) changeSetting(ctx context.Context, route string, updateID int64) (string, error) {
	parts := strings.Split(route, ":")
	if len(parts) != 3 {
		return "invalid", nil
	}
	key, value := parts[1], parts[2]
	now := b.clock()
	cfg := b.settings
	switch key {
	case "admin", "visitor":
		if !slices.Contains(i18n.Codes(), value) && !(key == "visitor" && value == "auto") {
			return "invalid", nil
		}
		if key == "admin" {
			cfg.AdminLang = value
		} else {
			cfg.VisitorLang = value
		}
	case "level":
		switch value {
		case "DEBUG":
			cfg.DebugUntil = now.Add(debugDuration).Unix()
		case "INFO", "WARN", "ERROR":
			cfg.LogLevel = value
			cfg.DebugUntil = 0
		default:
			return "invalid", nil
		}
	case "retention":
		if value != "7" && value != "30" && value != "90" {
			return "invalid", nil
		}
		cfg.RetentionDays, _ = strconv.Atoi(value)
	case "clear":
		if value != "yes" {
			return "invalid", nil
		}
		if err := b.store.ClearEvents(updateID); err != nil {
			return "", err
		}
		clear(b.issues)
		slog.Info("Panel logs cleared")
		return settingsDestination(key), nil
	default:
		return "invalid", nil
	}
	if cfg != b.settings {
		if err := b.store.SaveSettings(updateID, cfg, key, value, now); err != nil {
			return "", err
		}
		b.settings = cfg
		b.level.set(cfg)
		slog.Info("Setting changed", "setting", key, "value", value)
		if key == "admin" || key == "visitor" {
			b.syncMenus(ctx)
		}
	}
	return settingsDestination(key), nil
}
