// Package i18n contains the bot's built-in translations.
package i18n

import "strings"

type Language struct {
	Code         string
	Name         string
	Common       Common
	Commands     Commands
	Admin        Admin
	Visitor      Visitor
	Verification Verification
	Settings     Settings
	Logs         Logs
}

type Common struct {
	NotificationOn  string
	NotificationOff string
	UnknownCommand  string
	NotAdmin        string
	Back            string
	Yes             string
	No              string
	Confirm         string
	Cancel          string
	Refresh         string
}

type Commands struct {
	AdminStart   string
	VisitorStart string
	Info         string
	Notification string
	Help         string
}

type Admin struct {
	Help             string
	ReplyRequired    string
	SenderNotFound   string
	UnsupportedReply string
	ReplySent        string
	BlockedByUser    string
	UserNotFound     string
	VerificationOn   string
	VerificationOff  string
	Home             string
	Users            string
	Bans             string
	Verified         string
	Status           string
	StatusDetail     string
	Empty            string
	Invalid          string
	UserDetail       string
	Ban              string
	Unban            string
	Unverify         string
	ConfirmAction    string
	ListSummary      string
	ListLegend       string
	LastSeenUnknown  string
	Search           string
	SearchHint       string
}

type Visitor struct {
	Start         string
	Help          string
	Forwarded     string
	Banned        string
	Unbanned      string
	RateLimited   string
	ForwardFailed string
}

type Verification struct {
	Required string
	Button   string
	Success  string
	Failed   string
}

type Settings struct {
	Title              string
	ToggleNotification string
	Automatic          string
	AdminLanguage      string
	VisitorLanguage    string
	Detail             string
	MenusPending       string
}

type Logs struct {
	Settings           string
	Detail             string
	DebugUntil         string
	Days               string
	DebugButton        string
	Clear              string
	Cleared            string
	ClearConfirm       string
	Actions            string
	Incidents          string
	NoEvents           string
	Throttled          string
	RetrySeconds       string
	UnknownEvent       string
	ActionAdmin        string
	ActionVisitor      string
	ActionLevel        string
	ActionRetention    string
	ActionBan          string
	ActionUnban        string
	ActionUnverify     string
	PollFailed         string
	PollResumed        string
	MenusFailed        string
	MenusSynced        string
	RetryDelayed       string
	RetryResumed       string
	ForwardQueued      string
	ForwardRetried     string
	UpdateFailed       string
	UpdateRetried      string
	ReplyFailed        string
	Rejected           string
	NoticeFailed       string
	ConfirmationFailed string
	DatabaseFailed     string
	Backlog            string
	BacklogCleared     string
}

var catalog = [...]*Language{&english, &chinese, &chineseMoe, &traditionalChinese, &russian, &german}

// Codes returns the languages in their display order in the settings panel.
func Codes() []string {
	codes := make([]string, len(catalog))
	for i, l := range catalog {
		codes[i] = l.Code
	}
	return codes
}

// Get returns a shared, read-only translation. Missing or unknown locales
// (including visitors from older databases) fall back to English.
func Get(code string) *Language {
	for _, l := range catalog {
		if l.Code == code {
			return l
		}
	}
	return &english
}

func Detect(code string) string {
	base, rest, _ := strings.Cut(strings.ToLower(strings.ReplaceAll(code, "_", "-")), "-")
	switch base {
	case "ru", "de":
		return base
	case "zh":
		// An explicit script takes precedence over the region (e.g. zh-Hans-HK).
		subtag, _, _ := strings.Cut(rest, "-")
		switch subtag {
		case "hant", "tw", "hk", "mo":
			return "zh_tw"
		}
		return "zh_cn"
	}
	return "en"
}
