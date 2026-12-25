package i18n

var german = Language{
	Code: "de",
	Name: "Deutsch",
	Common: Common{
		NotificationOn:  "Zustellbestätigungen sind aktiviert.",
		NotificationOff: "Zustellbestätigungen sind deaktiviert.",
		UnknownCommand:  "Unbekannter Befehl. Sende /help, um die verfügbaren Befehle anzuzeigen.",
		NotAdmin:        "Du hast keine Administratorrechte.",
		Back:            "Zurück",
		Yes:             "ja",
		No:              "nein",
		Confirm:         "Bestätigen",
		Cancel:          "Abbrechen",
		Refresh:         "Aktualisieren",
	},
	Commands: Commands{
		AdminStart:   "Adminbereich öffnen",
		VisitorStart: "Bot starten",
		Info:         "Als Antwort senden, um den Absender zu verwalten",
		Notification: "Zustellbestätigungen ein- oder ausschalten",
		Help:         "Hilfe anzeigen",
	},
	Admin: Admin{
		Help: `tego %s
Antworte auf eine weitergeleitete Nachricht, um dem Besucher über den Bot zu schreiben.
/start - Adminbereich öffnen
/info - Als Antwort auf eine weitergeleitete Nachricht senden, um den Absender zu verwalten
/help - Hilfe anzeigen
Um einen Nutzer zu finden, sende seine numerische ID als separate Nachricht. Unter „Einstellungen“ kannst du die Sprachen, die Bestätigungen für Antworten und die Protokollierung festlegen. Den Verlauf findest du unter „Status“.
https://github.com/Debcharon/tego`,
		ReplyRequired:    "Bitte antworte auf eine weitergeleitete Nachricht.",
		SenderNotFound:   "Der Absender dieser Nachricht wurde nicht gefunden.",
		UnsupportedReply: "Nachrichten dieses Typs können nicht als Antwort gesendet werden.",
		ReplySent: `Antwort gesendet.
Empfänger: %s %d`,
		BlockedByUser:   "Dieser Nutzer hat den Bot gestoppt. Du kannst ihm nicht antworten.",
		UserNotFound:    "Nutzer nicht gefunden.",
		VerificationOn:  "aktiviert",
		VerificationOff: "deaktiviert",
		Home: `tego %s · Adminbereich
Wähle eine Aktion aus.`,
		Users:    "Nutzer",
		Bans:     "Gesperrte Nutzer",
		Verified: "Verifizierte Nutzer",
		Status:   "Status",
		StatusDetail: `tego %s
Verifizierung: %s
Nutzer: %d
Gesperrt: %d
Verifiziert: %d
Nachrichten mit Antwortmöglichkeit: %d
Laufzeit: %s
Ausstehende Weiterleitungen: %d`,
		Empty:   "Keine Nutzer gefunden.",
		Invalid: "Diese Aktion ist nicht mehr verfügbar. Sende /start, um den Adminbereich erneut zu öffnen.",
		UserDetail: `Nutzer: %s
ID: %d
Gesperrt: %s
Verifiziert: %s
Zuletzt aktiv: %s`,
		Ban:             "Sperren",
		Unban:           "Entsperren",
		Unverify:        "Verifizierung aufheben",
		ConfirmAction:   "Aktion „%s“ für %s (%d) bestätigen?",
		ListSummary:     "Seite %d/%d · %d Nutzer",
		ListLegend:      "🚫 Gesperrt · ✓ Verifiziert",
		LastSeenUnknown: "Unbekannt",
		Search:          "Nutzer suchen",
		SearchHint:      "Sende die numerische Nutzer-ID als separate Nachricht. Wenn du mit einer Zahl auf eine weitergeleitete Nachricht antwortest, erhält der Besucher diese Zahl.",
	},
	Visitor: Visitor{
		Start: `Der Bot leitet deine Nachrichten an den Admin weiter. Der Admin sieht deinen Telegram-Anzeigenamen und deine Nutzer-ID und antwortet über den Bot.
Mit /notification kannst du Zustellbestätigungen ein- oder ausschalten. Sie sind standardmäßig deaktiviert.`,
		Help: `tego %s
Der Bot leitet deine Nachrichten an den Admin weiter. Der Admin sieht deinen Telegram-Anzeigenamen und deine Nutzer-ID und antwortet über den Bot.
/start - Bot starten oder eine neue Schaltfläche zur Verifizierung anfordern
/notification - Zustellbestätigungen ein- oder ausschalten
/help - Hilfe anzeigen
Falls eine Verifizierung erforderlich ist, schließe sie zuerst ab und sende deine Nachricht erneut.
https://github.com/Debcharon/tego`,
		Forwarded:     "Deine Nachricht wurde an den Admin weitergeleitet.",
		Banned:        "Du wurdest gesperrt und kannst dem Admin keine Nachrichten mehr senden.",
		Unbanned:      "Deine Sperre wurde aufgehoben.",
		RateLimited:   "Du sendest zu viele Nachrichten. Die Zustellung wird für bis zu eine Minute ausgesetzt. Bitte warte und sende die Nachrichten dann erneut.",
		ForwardFailed: "Deine Nachricht konnte nicht zugestellt werden. Sende reinen Text oder versuche es später erneut.",
	},
	Verification: Verification{
		Required: `Der Bot leitet deine Nachrichten an den Admin weiter. Der Admin sieht deinen Telegram-Anzeigenamen und deine Nutzer-ID und antwortet über den Bot.
Tippe vor dem Senden auf die Schaltfläche unten, um dich zu verifizieren.`,
		Button:  "Verifizieren",
		Success: "Verifizierung erfolgreich. Bitte sende deine Nachricht erneut.",
		Failed:  "Die Verifizierung ist fehlgeschlagen oder abgelaufen. Sende /start, um es erneut zu versuchen.",
	},
	Settings: Settings{
		Title:              "Einstellungen",
		ToggleNotification: "Antwortbestätigungen umschalten",
		Automatic:          "Automatisch",
		AdminLanguage:      "Adminsprache",
		VisitorLanguage:    "Besuchersprache",
		Detail: `Einstellungen
Adminsprache · %s
Besuchersprache · %s
%s
Protokollstufe · %s`,
		MenusPending: "Sprache gespeichert. Der Bot versucht automatisch erneut, die Befehlsmenüs zu synchronisieren.",
	},
	Logs: Logs{
		Settings: "Protokolleinstellungen",
		Detail: `Protokollstufe · %s
Verlauf im Adminbereich · %d Tage`,
		DebugUntil:         "Um %s UTC wechselt die Protokollstufe zurück auf %s.",
		Days:               "%d Tage",
		DebugButton:        "DEBUG · 30 Min.",
		Clear:              "Verlauf im Adminbereich löschen",
		Cleared:            "Verlauf im Adminbereich gelöscht.",
		ClearConfirm:       "Alle aufgezeichneten Adminaktionen und Störungen löschen? Dies lässt sich nicht rückgängig machen. Die Dienstprotokolle bleiben erhalten.",
		Actions:            "Adminaktionen",
		Incidents:          "Störungen",
		NoEvents:           "Noch keine Einträge.",
		Throttled:          "Anfragelimit erreicht",
		RetrySeconds:       "Erneuter Versuch in %d s",
		UnknownEvent:       "Unbekanntes Ereignis",
		ActionAdmin:        "Adminsprache →",
		ActionVisitor:      "Besuchersprache →",
		ActionLevel:        "Protokollstufe →",
		ActionRetention:    "Aufbewahrungsdauer →",
		ActionBan:          "Nutzer gesperrt ·",
		ActionUnban:        "Nutzer entsperrt ·",
		ActionUnverify:     "Verifizierung aufgehoben ·",
		PollFailed:         "Abruf von Updates fehlgeschlagen",
		PollResumed:        "Abruf von Updates wieder aktiv",
		MenusFailed:        "Synchronisierung der Befehlsmenüs fehlgeschlagen",
		MenusSynced:        "Befehlsmenüs synchronisiert",
		RetryDelayed:       "Erneuter Weiterleitungsversuch verzögert",
		RetryResumed:       "Weiterleitungsversuche wieder aufgenommen",
		ForwardQueued:      "Nachricht zur erneuten Weiterleitung vorgemerkt",
		ForwardRetried:     "Erneute Weiterleitung erfolgreich",
		UpdateFailed:       "Verarbeitung des Updates fehlgeschlagen",
		UpdateRetried:      "Update beim erneuten Versuch verarbeitet",
		ReplyFailed:        "Zustellung der Antwort fehlgeschlagen",
		Rejected:           "Telegram hat eine Anfrage abgelehnt",
		NoticeFailed:       "Versand der Benachrichtigung fehlgeschlagen",
		ConfirmationFailed: "Bestätigung der Verifizierung konnte nicht gesendet werden",
		DatabaseFailed:     "Datenbankvorgang fehlgeschlagen",
		Backlog:            "Rückstau bei der Weiterleitung",
		BacklogCleared:     "Warteschlange für Weiterleitungen wieder unter dem Grenzwert",
	},
}
