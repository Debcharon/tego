package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
)

type Telegram struct {
	baseURL string
	client  *http.Client
}

func New(token string) *Telegram {
	return &Telegram{baseURL: "https://api.telegram.org/bot" + token + "/", client: &http.Client{Timeout: 75 * time.Second}}
}
func (t *Telegram) call(ctx context.Context, method string, params any, out any) error {
	start := time.Now()
	defer func() { slog.Debug("Telegram request", "method", method, "duration", time.Since(start)) }()
	body, err := json.Marshal(params)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL+method, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("request %s: %s", method, strings.ReplaceAll(err.Error(), t.baseURL, "[Telegram API]/"))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	var envelope apiEnvelope
	if resp.StatusCode >= 500 {
		return &APIError{Code: resp.StatusCode, Description: http.StatusText(resp.StatusCode)}
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return fmt.Errorf("decode %s: %w", method, err)
	}
	if !envelope.OK {
		return &APIError{Code: envelope.ErrorCode, Description: envelope.Description, RetryAfter: envelope.Parameters.RetryAfter}
	}
	if out != nil {
		return json.Unmarshal(envelope.Result, out)
	}
	return nil
}
func (t *Telegram) GetUpdates(ctx context.Context, offset int64, timeout int) ([]Update, error) {
	var result []Update
	err := t.call(ctx, "getUpdates", map[string]any{"offset": offset, "timeout": timeout, "allowed_updates": []string{"message", "callback_query"}}, &result)
	return result, err
}
func (t *Telegram) GetMe(ctx context.Context) (User, error) {
	var u User
	err := t.call(ctx, "getMe", map[string]any{}, &u)
	return u, err
}
func (t *Telegram) Send(ctx context.Context, chatID int64, text string, replyID int64) error {
	p := map[string]any{"chat_id": chatID, "text": text}
	if replyID != 0 {
		p["reply_parameters"] = map[string]any{"message_id": replyID}
	}
	return t.call(ctx, "sendMessage", p, nil)
}

type Button struct {
	Text string `json:"text"`
	Data string `json:"callback_data"`
}

func (t *Telegram) SendPanel(ctx context.Context, chatID int64, text string, buttons [][]Button, replyID int64) error {
	params := map[string]any{"chat_id": chatID, "text": text, "reply_markup": map[string]any{"inline_keyboard": buttons}}
	if replyID != 0 {
		params["reply_parameters"] = map[string]any{"message_id": replyID}
	}
	return t.call(ctx, "sendMessage", params, nil)
}
func (t *Telegram) EditPanel(ctx context.Context, chatID, messageID int64, text string, buttons [][]Button) error {
	return t.call(ctx, "editMessageText", map[string]any{"chat_id": chatID, "message_id": messageID, "text": text,
		"reply_markup": map[string]any{"inline_keyboard": buttons}}, nil)
}
func (t *Telegram) AnswerCallback(ctx context.Context, id, text string, alert bool) error {
	return t.call(ctx, "answerCallbackQuery", map[string]any{"callback_query_id": id, "text": text, "show_alert": alert}, nil)
}
func (t *Telegram) SendVerification(ctx context.Context, chatID int64, text, button, webURL string) error {
	return t.call(ctx, "sendMessage", map[string]any{"chat_id": chatID, "text": text,
		"reply_markup": map[string]any{"keyboard": [][]any{{map[string]any{"text": button, "web_app": map[string]any{"url": webURL}}}}, "resize_keyboard": true, "one_time_keyboard": true}}, nil)
}
func (t *Telegram) ClearVerification(ctx context.Context, chatID int64, text string) error {
	return t.call(ctx, "sendMessage", map[string]any{"chat_id": chatID, "text": text,
		"reply_markup": map[string]any{"remove_keyboard": true}}, nil)
}
func (t *Telegram) Forward(ctx context.Context, chatID, sourceID, messageID int64) (Message, error) {
	var result Message
	err := t.call(ctx, "forwardMessage", map[string]any{"chat_id": chatID, "from_chat_id": sourceID, "message_id": messageID}, &result)
	return result, err
}
func (t *Telegram) Copy(ctx context.Context, chatID, sourceID, messageID int64) error {
	return t.call(ctx, "copyMessage", map[string]any{"chat_id": chatID, "from_chat_id": sourceID, "message_id": messageID}, nil)
}

type command struct {
	Name        string `json:"command"`
	Description string `json:"description"`
}

func (t *Telegram) SetCommands(ctx context.Context, adminID int64, adminLang, visitorLang string) error {
	// Publish visitor menus first. A new admin may not have opened a chat yet.
	visitorCommands := func(code string) []command {
		labels := i18n.Get(code).Commands
		return []command{{"start", labels.VisitorStart}, {"notification", labels.Notification}, {"help", labels.Help}}
	}
	fallback := visitorLang
	if visitorLang == "auto" {
		fallback = "en"
	}
	scope := map[string]string{"type": "all_private_chats"}
	if err := t.call(ctx, "setMyCommands", map[string]any{"scope": scope, "commands": visitorCommands(fallback)}, nil); err != nil {
		return err
	}
	// Telegram accepts only two-letter menu codes, so both Chinese scripts
	// share the zh menu in Auto. Fixed languages must remove every override.
	for _, code := range []string{"zh", "ru", "de"} {
		params := map[string]any{"scope": scope, "language_code": code}
		method := "deleteMyCommands"
		if visitorLang == "auto" {
			method = "setMyCommands"
			params["commands"] = visitorCommands(i18n.Detect(code))
		}
		if err := t.call(ctx, method, params, nil); err != nil {
			return err
		}
	}

	labels := i18n.Get(adminLang).Commands
	admin := []command{{"start", labels.AdminStart}, {"info", labels.Info}, {"help", labels.Help}}
	return t.call(ctx, "setMyCommands", map[string]any{
		"scope":    map[string]any{"type": "chat", "chat_id": adminID},
		"commands": admin,
	}, nil)
}
