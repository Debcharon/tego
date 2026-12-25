package i18n

var traditionalChinese = Language{
	Code: "zh_tw",
	Name: "繁體中文",
	Common: Common{
		NotificationOn:  "已開啟送達通知。",
		NotificationOff: "已關閉送達通知。",
		UnknownCommand:  "無法辨識這個指令。請傳送 /help 查看可用的指令。",
		NotAdmin:        "你沒有管理員權限。",
		Back:            "返回",
		Yes:             "是",
		No:              "否",
		Confirm:         "確認",
		Cancel:          "取消",
		Refresh:         "重新整理",
	},
	Commands: Commands{
		AdminStart:   "開啟管理面板",
		VisitorStart: "開始使用",
		Info:         "回覆轉傳的訊息以管理傳送者",
		Notification: "切換送達通知",
		Help:         "查看說明",
	},
	Admin: Admin{
		Help: `tego %s
直接回覆轉傳的訊息，機器人就會將回覆送給訪客。
/start - 開啟管理面板
/info - 回覆轉傳的訊息以管理傳送者
/help - 查看使用說明
單獨傳送數字 ID 即可查詢使用者。你可以在「設定」中調整語言、回覆確認通知和日誌設定，並在「運作狀態」中查看紀錄。
https://github.com/Debcharon/tego`,
		ReplyRequired:    "請回覆一則轉傳的訊息。",
		SenderNotFound:   "找不到這則訊息的傳送者。",
		UnsupportedReply: "目前無法使用這類訊息回覆訪客。",
		ReplySent: `回覆已送出。
收件者：%s %d`,
		BlockedByUser:   "這位使用者已停用機器人，無法回覆。",
		UserNotFound:    "找不到使用者。",
		VerificationOn:  "已啟用",
		VerificationOff: "未啟用",
		Home: `tego %s · 管理面板
請選擇操作。`,
		Users:    "使用者",
		Bans:     "封鎖名單",
		Verified: "已驗證的使用者",
		Status:   "運作狀態",
		StatusDetail: `tego %s
訪客驗證：%s
使用者：%d
已封鎖：%d
已驗證：%d
可回覆的訊息數：%d
執行時間：%s
待轉傳的訊息數：%d`,
		Empty:   "找不到符合條件的使用者。",
		Invalid: "此操作已失效，請傳送 /start 重新開啟面板。",
		UserDetail: `使用者：%s
ID：%d
已封鎖：%s
已驗證：%s
上次活動時間：%s`,
		Ban:      "封鎖",
		Unban:    "解除封鎖",
		Unverify: "撤銷驗證",
		ConfirmAction: `確定要執行「%s」嗎？
使用者：%s（%d）`,
		ListSummary:     "第 %d/%d 頁 · 共 %d 人",
		ListLegend:      "🚫 已封鎖 · ✓ 已驗證",
		LastSeenUnknown: "無紀錄",
		Search:          "查詢使用者",
		SearchHint:      "請單獨傳送使用者的數字 ID。如果你用數字回覆轉傳的訊息，訪客會收到這串數字。",
	},
	Visitor: Visitor{
		Start: `機器人會將訊息轉傳給管理員。管理員可以看到你的 Telegram 顯示名稱和使用者 ID，並透過機器人回覆你。
傳送 /notification 即可開啟或關閉送達通知，預設為關閉。`,
		Help: `tego %s
機器人會將訊息轉傳給管理員。管理員可以看到你的 Telegram 顯示名稱和使用者 ID，並透過機器人回覆你。
/start - 開始使用或取得新的驗證按鈕
/notification - 切換送達通知
/help - 查看使用說明
如果已啟用驗證，請先完成驗證，再重新傳送訊息。
https://github.com/Debcharon/tego`,
		Forwarded:     "你的訊息已轉傳給管理員。",
		Banned:        "你已遭封鎖，無法傳送訊息給管理員。",
		Unbanned:      "已解除對你的封鎖。",
		RateLimited:   "你傳送訊息的速度太快了。機器人會暫停轉傳訊息，最長一分鐘。請稍後重新傳送。",
		ForwardFailed: "訊息無法送達，請改傳純文字或稍後再試。",
	},
	Verification: Verification{
		Required: `機器人會將訊息轉傳給管理員。管理員可以看到你的 Telegram 顯示名稱和使用者 ID，並透過機器人回覆你。
傳送訊息前，請點選下方按鈕完成驗證。`,
		Button:  "開始驗證",
		Success: "驗證成功，請重新傳送訊息。",
		Failed:  "驗證失敗或已過期，請傳送 /start 再試一次。",
	},
	Settings: Settings{
		Title:              "設定",
		ToggleNotification: "切換回覆確認通知",
		Automatic:          "自動偵測",
		AdminLanguage:      "管理員語言",
		VisitorLanguage:    "訪客語言",
		Detail: `設定
管理員語言 · %s
訪客語言 · %s
%s
日誌層級 · %s`,
		MenusPending: "已儲存語言設定。指令選單同步失敗，稍後會自動重試。",
	},
	Logs: Logs{
		Settings: "日誌設定",
		Detail: `日誌層級 · %s
面板紀錄保留 %d 天`,
		DebugUntil:         "將於 %s UTC 恢復為 %s。",
		Days:               "%d 天",
		DebugButton:        "DEBUG · 30 分鐘",
		Clear:              "清除面板紀錄",
		Cleared:            "已清除面板紀錄。",
		ClearConfirm:       "確定要刪除所有管理操作和異常紀錄嗎？刪除後無法復原，服務日誌不受影響。",
		Actions:            "操作紀錄",
		Incidents:          "異常紀錄",
		NoEvents:           "尚無紀錄。",
		Throttled:          "已達請求頻率上限",
		RetrySeconds:       "%d 秒後重試",
		UnknownEvent:       "未知事件",
		ActionAdmin:        "管理員語言 →",
		ActionVisitor:      "訪客語言 →",
		ActionLevel:        "日誌層級 →",
		ActionRetention:    "紀錄保留時間 →",
		ActionBan:          "封鎖使用者",
		ActionUnban:        "解除封鎖使用者",
		ActionUnverify:     "撤銷驗證",
		PollFailed:         "取得更新失敗",
		PollResumed:        "已恢復接收更新",
		MenusFailed:        "指令選單同步失敗",
		MenusSynced:        "指令選單已同步",
		RetryDelayed:       "已延後重試轉傳",
		RetryResumed:       "已恢復重試轉傳",
		ForwardQueued:      "轉傳失敗，已加入重試佇列",
		ForwardRetried:     "重新轉傳成功",
		UpdateFailed:       "處理更新失敗",
		UpdateRetried:      "重新處理更新成功",
		ReplyFailed:        "回覆傳送失敗",
		Rejected:           "Telegram 拒絕了請求",
		NoticeFailed:       "通知傳送失敗",
		ConfirmationFailed: "驗證確認訊息傳送失敗",
		DatabaseFailed:     "資料庫操作失敗",
		Backlog:            "轉傳佇列出現積壓",
		BacklogCleared:     "轉傳佇列已降至門檻以下",
	},
}
