package bot

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Debcharon/tego/internal/i18n"
	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
)

type sentMessage struct {
	chatID  int64
	text    string
	replyID int64
}

func (f *fakeAPI) SetCommands(_ context.Context, _ int64, admin, visitor string) error {
	f.menus = append(f.menus, [2]string{admin, visitor})
	return f.menuErr
}

type fakeAPI struct {
	menus        [][2]string
	menuErr      error
	sent         []sentMessage
	panelText    string
	panelReplyID int64
	panelButtons [][]telegram.Button
	editErr      error
	editAttempts int
	answerCount  int
	forwarded    int
	forwardIDs   []int64
	copied       int
	copyErr      error
	forwardErr   error
	failSend     bool
}

func (f *fakeAPI) Send(_ context.Context, id int64, text string, reply int64) error {
	f.sent = append(f.sent, sentMessage{id, text, reply})
	if f.failSend {
		return errors.New("notification unavailable")
	}
	return nil
}
func (f *fakeAPI) SendVerification(ctx context.Context, id int64, text, button, url string) error {
	return f.Send(ctx, id, text, 0)
}
func (f *fakeAPI) ClearVerification(ctx context.Context, id int64, text string) error {
	return f.Send(ctx, id, text, 0)
}
func (f *fakeAPI) Forward(_ context.Context, _, _, id int64) (telegram.Message, error) {
	f.forwardIDs = append(f.forwardIDs, id)
	if f.forwardErr != nil {
		return telegram.Message{}, f.forwardErr
	}
	f.forwarded++
	return telegram.Message{MessageID: 77}, nil
}
func (f *fakeAPI) Copy(_ context.Context, _, _, _ int64) error { f.copied++; return f.copyErr }

func testBot(t *testing.T) (*Bot, *fakeAPI) {
	t.Helper()
	dir := t.TempDir()

	s, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	f := &fakeAPI{}
	b, err := New(s, f, "testbot", 1, nil, "vTest")
	if err != nil {
		t.Fatal(err)
	}
	return b, f
}

func privateMessage(id, messageID int64, text string) *telegram.Message {
	return &telegram.Message{MessageID: messageID, From: &telegram.User{ID: id, FirstName: "User"}, Chat: telegram.Chat{ID: id, Type: "private"}, Text: text}
}

func TestRelayReplyAndBan(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	if err := b.handle(ctx, privateMessage(2, 10, "hello"), 0); err != nil {
		t.Fatal(err)
	}
	if api.forwarded != 1 {
		t.Fatal("message not forwarded")
	}
	if sender, ok, err := b.store.Sender(77); err != nil || !ok || sender != 2 {
		t.Fatal("message mapping not saved")
	}
	adminReply := privateMessage(1, 11, "answer")
	adminReply.ReplyToMessage = &telegram.Message{MessageID: 77}
	if err := b.handle(ctx, adminReply, 0); err != nil {
		t.Fatal(err)
	}
	if api.copied != 1 {
		t.Fatal("admin answer not copied")
	}
	if err := b.handleUpdate(ctx, panelUpdate(12, 1, "do:ban:2")); err != nil {
		t.Fatal(err)
	}
	if !b.store.Preference(2).Blocked || countText(api, 2, b.userLang(2).Visitor.Banned) != 1 {
		t.Fatal("sender not banned")
	}
	if err := b.handle(ctx, privateMessage(2, 13, "again"), 0); err != nil {
		t.Fatal(err)
	}
	if api.forwarded != 1 {
		t.Fatal("banned user forwarded")
	}
	if err := b.handleUpdate(ctx, panelUpdate(14, 1, "do:unban:2")); err != nil {
		t.Fatal(err)
	}
	if b.store.Preference(2).Blocked || countText(api, 2, b.userLang(2).Visitor.Unbanned) != 1 {
		t.Fatal("sender not unbanned")
	}
	reloaded, err := store.Open(b.store.Directory())
	if err != nil {
		t.Fatal(err)
	}
	defer reloaded.Close()
	if reloaded.Preference(2).Blocked {
		t.Fatal("unban not persisted")
	}
}

func TestCommandsCannotClaimAdmin(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	if err := b.handle(ctx, privateMessage(2, 1, "/setadmin@testbot"), 0); err != nil {
		t.Fatal(err)
	}
	if b.adminID != 1 {
		t.Fatal("admin changed")
	}
	if err := b.handle(ctx, privateMessage(3, 2, "/notification"), 0); err != nil {
		t.Fatal(err)
	}
	if !b.store.Preference(3).Notification {
		t.Fatal("notification not enabled")
	}
	if len(api.sent) != 2 {
		t.Fatalf("want two responses, got %d", len(api.sent))
	}
}

func TestUserNameIsPlainText(t *testing.T) {
	b, api := testBot(t)
	m := privateMessage(2, 1, "hello")
	m.From.FirstName = "[x](https://example.com)"
	if err := b.handle(t.Context(), m, 1); err != nil {
		t.Fatal(err)
	}
	if err := b.handle(t.Context(), privateMessage(1, 3, "2"), 3); err != nil {
		t.Fatal(err)
	}
	result := api.panelText
	if !strings.Contains(result, "[x](https://example.com)") || !strings.Contains(result, "ID: 2") {
		t.Fatal(result)
	}
}

func TestDeliverySurvivesNotificationFailureAndRestart(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	if err := b.store.SetPreference(2, store.Preference{Name: "User", Notification: true}); err != nil {
		t.Fatal(err)
	}
	api.failSend = true
	message := privateMessage(2, 10, "hello")
	if err := b.handle(ctx, message, 100); err != nil {
		t.Fatal(err)
	}
	if err := b.handle(ctx, message, 100); err != nil {
		t.Fatal(err)
	}
	if api.forwarded != 1 {
		t.Fatalf("forwarded %d times", api.forwarded)
	}
	reloaded, err := store.Open(b.store.Directory())
	if err != nil {
		t.Fatal(err)
	}
	defer reloaded.Close()
	again, err := New(reloaded, api, b.username, 1, nil, b.version)
	if err != nil {
		t.Fatal(err)
	}
	if err := again.handle(ctx, message, 100); err != nil {
		t.Fatal(err)
	}
	if api.forwarded != 1 {
		t.Fatalf("forwarded after restart %d times", api.forwarded)
	}
	if err := reloaded.AdvanceOffset(101); err != nil {
		t.Fatal(err)
	}
	if reloaded.Offset != 101 {
		t.Fatalf("offset = %d", reloaded.Offset)
	}
	if done, err := reloaded.Delivered(100); err != nil || done {
		t.Fatalf("marker should be pruned: %v, %v", done, err)
	}
}

func TestAdminCopyAndToggleAreNotRepeated(t *testing.T) {
	b, api := testBot(t)
	ctx := context.Background()
	if err := b.store.Link(90, 77, 2); err != nil {
		t.Fatal(err)
	}
	if err := b.store.SetPreference(1, store.Preference{Name: "Admin", Notification: true}); err != nil {
		t.Fatal(err)
	}
	api.failSend = true
	reply := privateMessage(1, 20, "answer")
	reply.ReplyToMessage = &telegram.Message{MessageID: 77}
	if err := b.handle(ctx, reply, 91); err != nil {
		t.Fatal(err)
	}
	if err := b.handle(ctx, reply, 91); err != nil {
		t.Fatal(err)
	}
	if api.copied != 1 {
		t.Fatalf("copied %d times", api.copied)
	}
	toggle := privateMessage(2, 21, "/notification")
	if err := b.handle(ctx, toggle, 92); err != nil {
		t.Fatal(err)
	}
	if err := b.handle(ctx, toggle, 92); err != nil {
		t.Fatal(err)
	}
	if !b.store.Preference(2).Notification {
		t.Fatal("toggle applied twice")
	}
}

func TestSQLiteErrorIsReturned(t *testing.T) {
	b, _ := testBot(t)
	if err := b.store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.store.Delivered(123); err == nil {
		t.Fatal("closed database read succeeded")
	}
	if err := b.store.AdvanceOffset(124); err == nil {
		t.Fatal("closed database write succeeded")
	}
}

func (f *fakeAPI) SendPanel(_ context.Context, _ int64, text string, buttons [][]telegram.Button, replyID int64) error {
	f.panelReplyID = replyID
	f.panelText, f.panelButtons = text, buttons
	return nil
}
func (f *fakeAPI) EditPanel(_ context.Context, _, _ int64, text string, buttons [][]telegram.Button) error {
	f.editAttempts++
	if f.editErr != nil {
		return f.editErr
	}
	f.panelText, f.panelButtons = text, buttons
	return nil
}
func (f *fakeAPI) AnswerCallback(_ context.Context, _ string, _ string, _ bool) error {
	f.answerCount++
	return nil
}

func TestRemovedCommandsAreNotRelayedOrExecuted(t *testing.T) {
	b, api := testBot(t)
	if err := b.store.InitUser(2, "User", "en"); err != nil {
		t.Fatal(err)
	}
	if err := b.store.Link(0, 77, 2); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"/status", "/search 2", "/banlist", "/ban 2", "/unban 2", "/unverify 2", "/BAN@TestBot", "/ping"} {
		reply := privateMessage(1, 10, cmd)
		reply.ReplyToMessage = &telegram.Message{MessageID: 77}
		for _, m := range []*telegram.Message{reply, privateMessage(1, 11, cmd), privateMessage(2, 12, cmd)} {
			id := m.From.ID
			api.sent = nil
			if err := b.handle(t.Context(), m, 0); err != nil {
				t.Fatal(err)
			}
			if len(api.sent) != 1 || api.sent[0].chatID != id || api.sent[0].text != b.userLang(id).Common.UnknownCommand {
				t.Fatalf("%s from %d: unexpected response %+v", cmd, id, api.sent)
			}
			if api.copied != 0 || api.forwarded != 0 || api.panelText != "" || b.store.Preference(2).Blocked {
				t.Fatalf("%s from %d was relayed or executed", cmd, id)
			}
		}
	}
}

func TestRoleSpecificCommands(t *testing.T) {
	b, api := testBot(t)
	for _, tc := range []struct {
		id        int64
		cmd, want string
	}{
		{1, "/notification", b.userLang(1).Common.UnknownCommand},
		{2, "/info", b.userLang(2).Common.NotAdmin},
		{1, "/info", b.userLang(1).Admin.ReplyRequired},
		{2, "/start@TestBot payload", b.userLang(2).Visitor.Start},
		{2, "/notification", b.userLang(2).Common.NotificationOn},
		{2, "/notification", b.userLang(2).Common.NotificationOff},
	} {
		api.sent = nil
		if err := b.handle(t.Context(), privateMessage(tc.id, 1, tc.cmd), 0); err != nil {
			t.Fatal(err)
		}
		if len(api.sent) != 1 || api.sent[0].text != tc.want || api.panelText != "" {
			t.Fatalf("%s from %d: got %+v, want %s", tc.cmd, tc.id, api.sent, tc.want)
		}
	}
	if b.store.Preference(1).Notification || b.store.Preference(2).Notification {
		t.Fatal("unexpected notification preference")
	}
}

func TestHelpListsCommandsForEachRole(t *testing.T) {
	command := regexp.MustCompile(`(?m)^/[a-z]+`)
	for _, locale := range i18n.Codes() {
		b, api := testBot(t)
		b.settings.AdminLang, b.settings.VisitorLang = locale, locale
		for _, tc := range []struct {
			id   int64
			want []string
		}{
			{1, []string{"/start", "/info", "/help"}},
			{2, []string{"/start", "/notification", "/help"}},
		} {
			if err := b.handle(t.Context(), privateMessage(tc.id, 1, "/help"), 0); err != nil {
				t.Fatal(err)
			}
			got := command.FindAllString(api.sent[len(api.sent)-1].text, -1)
			if !slices.Equal(got, tc.want) {
				t.Errorf("%s user %d: got %v, want %v", locale, tc.id, got, tc.want)
			}
		}
	}
}
