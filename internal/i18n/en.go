package i18n

var english = Language{
	Code: "en",
	Name: "English",
	Common: Common{
		NotificationOn:  "Delivery confirmations are on.",
		NotificationOff: "Delivery confirmations are off.",
		UnknownCommand:  "Unknown command. Send /help to see available commands.",
		NotAdmin:        "You have no permission.",
		Back:            "Back",
		Yes:             "yes",
		No:              "no",
		Confirm:         "Confirm",
		Cancel:          "Cancel",
		Refresh:         "Refresh",
	},
	Commands: Commands{
		AdminStart:   "Open admin panel",
		VisitorStart: "Start the bot",
		Info:         "Reply to manage the sender",
		Notification: "Toggle delivery confirmations",
		Help:         "Show help",
	},
	Admin: Admin{
		Help: `tego %s
Reply to a forwarded message to send an answer through the bot.
/start - Open the admin panel
/info - Reply to a forwarded message to manage its sender
/help - Show this help
Send a numeric user ID as a separate message to find a user. Manage languages, reply confirmations and logging in Settings. View history in Status.
https://github.com/Debcharon/tego`,
		ReplyRequired:    "Please reply to a forwarded message.",
		SenderNotFound:   "Could not find the sender of this message.",
		UnsupportedReply: "Do not support to reply the user this type of message.",
		ReplySent: `Replied.
Receiver: %s %d`,
		BlockedByUser:   "This user stopped the bot so you cannot reply.",
		UserNotFound:    "User not found.",
		VerificationOn:  "enabled",
		VerificationOff: "disabled",
		Home: `tego %s · Admin panel
Choose an action:`,
		Users:    "Users",
		Bans:     "Banned users",
		Verified: "Verified users",
		Status:   "Status",
		StatusDetail: `tego %s
Verification: %s
Users: %d
Banned: %d
Verified: %d
Replyable message links: %d
Uptime: %s
Pending forwards: %d`,
		Empty:   "No users found.",
		Invalid: "This panel action is no longer available. Send /start to reopen it.",
		UserDetail: `User: %s
ID: %d
Banned: %s
Verified: %s
Last active: %s`,
		Ban:             "Ban",
		Unban:           "Unban",
		Unverify:        "Revoke verification",
		ConfirmAction:   "Confirm %s for %s (%d)?",
		ListSummary:     "Page %d/%d · %d users",
		ListLegend:      "🚫 Banned · ✓ Verified",
		LastSeenUnknown: "Unknown",
		Search:          "Find user",
		SearchHint:      "Send a numeric user ID as a separate message. If you reply with a number, the visitor receives it.",
	},
	Visitor: Visitor{
		Start: `Your messages go to the admin, who can see your Telegram display name and user ID. Replies arrive through this bot.
Use /notification to toggle delivery confirmations. They are off by default.`,
		Help: `tego %s
Your messages go to the admin, who can see your Telegram display name and user ID. Replies arrive through this bot.
/start - Start or request a fresh verification button
/notification - Toggle delivery confirmations
/help - Show this help
If verification is enabled, complete it first, then send your message again.
https://github.com/Debcharon/tego`,
		Forwarded:     "Your message has been forwarded to the admin.",
		Banned:        "You won't be able to send messages to the admin because you have been banned.",
		Unbanned:      "You have been unbanned.",
		RateLimited:   "You're sending messages too quickly. Further messages won't be delivered for up to a minute; please wait and send them again.",
		ForwardFailed: "Your message could not be delivered. Try sending plain text or try again later.",
	},
	Verification: Verification{
		Required: `Your messages go to the admin, who can see your Telegram display name and user ID. Replies arrive through this bot.
Tap the button below to verify before sending a message.`,
		Button:  "Verify",
		Success: "Verification complete. Please send your message again.",
		Failed:  "Verification failed or expired. Send /start to try again.",
	},
	Settings: Settings{
		Title:              "Settings",
		ToggleNotification: "Toggle reply confirmation",
		Automatic:          "Auto",
		AdminLanguage:      "Admin language",
		VisitorLanguage:    "Visitor language",
		Detail: `Settings
Admin language · %s
Visitor language · %s
%s
Log level · %s`,
		MenusPending: "Language saved. Retrying command menu sync automatically.",
	},
	Logs: Logs{
		Settings: "Log settings",
		Detail: `Log level · %s
Panel history · %d days`,
		DebugUntil:         "At %s UTC the level returns to %s.",
		Days:               "%d days",
		DebugButton:        "DEBUG · 30 min",
		Clear:              "Clear panel history",
		Cleared:            "Panel history cleared.",
		ClearConfirm:       "Delete all admin actions and incidents? This cannot be undone. Service logs are unaffected.",
		Actions:            "Admin actions",
		Incidents:          "Incidents",
		NoEvents:           "No entries yet.",
		Throttled:          "Rate limited",
		RetrySeconds:       "Retry in %d s",
		UnknownEvent:       "Unknown event",
		ActionAdmin:        "Admin language →",
		ActionVisitor:      "Visitor language →",
		ActionLevel:        "Log level →",
		ActionRetention:    "History retention →",
		ActionBan:          "Banned",
		ActionUnban:        "Unbanned",
		ActionUnverify:     "Revoked verification for",
		PollFailed:         "Polling failed",
		PollResumed:        "Polling resumed",
		MenusFailed:        "Command menu sync failed",
		MenusSynced:        "Command menus synced",
		RetryDelayed:       "Forward retry delayed",
		RetryResumed:       "Forward retries resumed",
		ForwardQueued:      "Forward queued for retry",
		ForwardRetried:     "Forward retry succeeded",
		UpdateFailed:       "Update processing failed",
		UpdateRetried:      "Update retry succeeded",
		ReplyFailed:        "Reply delivery failed",
		Rejected:           "Telegram rejected a request",
		NoticeFailed:       "Notification failed",
		ConfirmationFailed: "Verification confirmation failed",
		DatabaseFailed:     "Database operation failed",
		Backlog:            "Forward queue backed up",
		BacklogCleared:     "Forward queue back below threshold",
	},
}
