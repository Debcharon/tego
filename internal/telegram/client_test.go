package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Debcharon/tego/internal/i18n"
)

func TestRetryAfterIsParsed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"ok":false,"error_code":429,"description":"Too Many Requests","parameters":{"retry_after":17}}`))
	}))
	defer server.Close()
	api := New("test")
	api.baseURL = server.URL + "/"
	err := api.Send(context.Background(), 1, "hello", 0)
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.Code != 429 || apiErr.RetryAfter != 17 {
		t.Fatalf("retry_after: %v", err)
	}
}

func TestGetUpdatesIncludesCallbacks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Allowed []string `json:"allowed_updates"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if len(body.Allowed) != 2 || body.Allowed[0] != "message" || body.Allowed[1] != "callback_query" {
			t.Errorf("allowed updates: %v", body.Allowed)
		}
		w.Write([]byte(`{"ok":true,"result":[{"update_id":10,"callback_query":{"id":"a","from":{"id":1},"message":{"message_id":5,"chat":{"id":1,"type":"private"}},"data":"home"}}]}`))
	}))
	defer server.Close()
	api := New("test")
	api.baseURL = server.URL + "/"
	updates, err := api.GetUpdates(context.Background(), 10, 60)
	if err != nil || len(updates) != 1 || updates[0].CallbackQuery == nil || updates[0].CallbackQuery.Data != "home" {
		t.Fatalf("callbacks: %+v %v", updates, err)
	}
}

func TestTelegramForwardAndCopy(t *testing.T) {
	methods := make([]string, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			return
		}
		if payload["chat_id"] != float64(1) || payload["from_chat_id"] != float64(2) || payload["message_id"] != float64(3) {
			t.Errorf("unexpected payload: %v", payload)
		}
		methods = append(methods, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/forwardMessage" {
			w.Write([]byte(`{"ok":true,"result":{"message_id":77}}`))
			return
		}
		w.Write([]byte(`{"ok":true,"result":{"message_id":88}}`))
	}))
	defer server.Close()
	api := New("test")
	api.baseURL = server.URL + "/"
	message, err := api.Forward(context.Background(), 1, 2, 3)
	if err != nil || message.MessageID != 77 {
		t.Fatalf("forward: %v, %v", message, err)
	}
	if err := api.Copy(context.Background(), 1, 2, 3); err != nil {
		t.Fatal(err)
	}
	if len(methods) != 2 || methods[0] != "/forwardMessage" || methods[1] != "/copyMessage" {
		t.Fatal(methods)
	}
}

func TestSetCommandsScopes(t *testing.T) {
	type scope struct {
		Type   string
		ChatID int64 `json:"chat_id"`
	}
	type call struct {
		Method   string `json:"-"`
		Scope    scope
		Language string `json:"language_code"`
		Commands []command
	}
	var calls []call
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := call{Method: r.URL.Path}
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			t.Error(err)
		}
		calls = append(calls, c)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("{\"ok\":true,\"result\":true}"))
	}))
	defer server.Close()
	api := New("test")
	api.baseURL = server.URL + "/"
	visitors := scope{Type: "all_private_chats"}
	admin := scope{Type: "chat", ChatID: 42}
	visitorMenu := func(code string) []command {
		lang := i18n.Get(code).Commands
		return []command{{"start", lang.VisitorStart}, {"notification", lang.Notification}, {"help", lang.Help}}
	}
	for _, tc := range []struct{ admin, visitor, fallback string }{
		{"zh_cn_moe", "auto", "en"},
		{"zh_cn", "en", "en"},
		{"en", "zh_cn", "zh_cn"},
		{"zh_cn", "zh_cn_moe", "zh_cn_moe"},
		{"zh_tw", "auto", "en"},
		{"ru", "zh_tw", "zh_tw"},
		{"de", "ru", "ru"},
		{"zh_tw", "de", "de"},
	} {
		calls = nil
		if err := api.SetCommands(t.Context(), 42, tc.admin, tc.visitor); err != nil {
			t.Fatal(err)
		}
		labels := i18n.Get(tc.admin).Commands
		want := []call{
			{"/setMyCommands", visitors, "", visitorMenu(tc.fallback)},
			{"/deleteMyCommands", visitors, "zh", nil},
			{"/deleteMyCommands", visitors, "ru", nil},
			{"/deleteMyCommands", visitors, "de", nil},
			{"/setMyCommands", admin, "", []command{{"start", labels.AdminStart}, {"info", labels.Info}, {"help", labels.Help}}},
		}
		if tc.visitor == "auto" {
			want[1] = call{"/setMyCommands", visitors, "zh", visitorMenu("zh_cn")}
			want[2] = call{"/setMyCommands", visitors, "ru", visitorMenu("ru")}
			want[3] = call{"/setMyCommands", visitors, "de", visitorMenu("de")}
		}
		if !reflect.DeepEqual(calls, want) {
			t.Errorf("%+v: got %+v, want %+v", tc, calls, want)
		}
	}
}

func TestPanelReplyAndGatewayError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/forwardMessage" {
			http.Error(w, "Unavailable", 503)
			return
		}
		var data struct {
			Reply struct {
				ID int64 `json:"message_id"`
			} `json:"reply_parameters"`
			Markup struct {
				Buttons [][]Button `json:"inline_keyboard"`
			} `json:"reply_markup"`
		}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil || data.Reply.ID != 77 || len(data.Markup.Buttons) != 1 || len(data.Markup.Buttons[0]) != 1 || data.Markup.Buttons[0][0].Data != "confirm:ban:2" {
			t.Error(data, err)
		}
		w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer server.Close()
	api := New("test")
	api.baseURL = server.URL + "/"
	if err := api.SendPanel(t.Context(), 1, "user", [][]Button{{{Text: "Ban", Data: "confirm:ban:2"}}}, 77); err != nil {
		t.Fatal(err)
	}
	_, err := api.Forward(t.Context(), 1, 2, 3)
	if e, ok := err.(*APIError); !ok || e.Code != 503 {
		t.Fatal(err)
	}
}

func TestDebugLogOnlyContainsRequestMetadata(t *testing.T) {
	var output bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "private-response", 503)
	}))
	defer server.Close()
	api := New("test")
	api.baseURL = server.URL + "/private-token/"
	if err := api.Send(t.Context(), 987654321, "private-body", 0); err == nil {
		t.Fatal("expected failure")
	}
	got := output.String()
	if strings.Contains(got, "private-") || strings.Contains(got, "987654321") || !strings.Contains(got, "method=sendMessage") || !strings.Contains(got, "duration=") {
		t.Fatal(got)
	}
}
