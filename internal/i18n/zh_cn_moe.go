package i18n

var chineseMoe = Language{
	Code: "zh_cn_moe",
	Name: "简体中文（萌系）",
	Common: Common{
		NotificationOn:  "送达提示已开启，咱转达后会告诉你哦。",
		NotificationOff: "送达提示已关闭，咱会安静地帮你转达啦。",
		UnknownCommand:  "咱不认识这条命令，发 /help 看看能用哪些吧。",
		NotAdmin:        "不听不听，不是Master的话咱不听",
		Back:            "返回",
		Yes:             "是",
		No:              "否",
		Confirm:         "确认",
		Cancel:          "取消",
		Refresh:         "刷新",
	},
	Commands: Commands{
		AdminStart:   "打开 Master 管理面板",
		VisitorStart: "开始聊天吧",
		Info:         "回复转发消息管理发送者",
		Notification: "切换送达提示",
		Help:         "看看怎么用",
	},
	Admin: Admin{
		Help: `tego %s
Master 回复转发消息，咱就帮你把话带给对方哦。
/start - 打开管理面板
/info - 回复转发消息，管理发送者
/help - 查看帮助
单独发来数字 ID 就能找人啦。去「设置」调整语言、回复确认提示和日志吧。「运行概况」里可以翻看记录哦。
https://github.com/Debcharon/tego`,
		ReplyRequired:    "Master，请回复一条转发消息哦。",
		SenderNotFound:   "咦，这消息是谁发的，咱不知道诶，Master别打我好不好（〃｀ 3′〃）",
		UnsupportedReply: "咱还不能发送这种消息的说{{{(>_<)}}}",
		ReplySent: `咱已经告诉它啦，厉害吧( •̀ ω •́ )✧
接收者：%s %d`,
		BlockedByUser:   "呜哇——，它不和咱玩了啦＞﹏＜，咱要Master抱抱",
		UserNotFound:    "呐……咱没找到这个人的说::>_<::",
		VerificationOn:  "已启用",
		VerificationOff: "未启用",
		Home: `tego %s · Master 管理面板
选一个操作吧：`,
		Users:    "用户",
		Bans:     "封禁名单",
		Verified: "已验证用户",
		Status:   "运行概况",
		StatusDetail: `tego %s
访客验证：%s
用户：%d
已封禁：%d
已验证：%d
可回复的消息映射：%d
运行时间：%s
待转发：%d`,
		Empty:   "现在还没有用户哟。",
		Invalid: "这个面板操作失效啦，发送 /start 再打开吧。",
		UserDetail: `用户：%s
ID：%d
已封禁：%s
已验证：%s
最后活跃：%s`,
		Ban:             "封禁",
		Unban:           "解封",
		Unverify:        "撤销验证",
		ConfirmAction:   "确认执行 %s 吗？对象：%s（%d）",
		ListSummary:     "第 %d/%d 页 · 共 %d 人",
		ListLegend:      "🚫 已封禁 · ✓ 已验证",
		LastSeenUnknown: "暂无记录",
		Search:          "搜索用户",
		SearchHint:      "Master，单独发来数字用户 ID 就能找人啦。回复转发消息时，咱会把数字发给对方哦。",
	},
	Visitor: Visitor{
		Start: `咱会把消息转给 Master。Master 可以看到你的 Telegram 显示名和用户 ID，回复也会由咱送达哦。
发送 /notification 可切换送达提示，默认关闭。`,
		Help: `tego %s
咱会把消息转给 Master。Master 可以看到你的 Telegram 显示名和用户 ID，回复也会由咱送达哦。
/start - 开始使用或获取新的验证按钮
/notification - 切换消息送达提示
/help - 查看帮助
如需验证，完成后请重新发送原消息。
https://github.com/Debcharon/tego`,
		Forwarded:     "咱已经把你的话告诉Master了哦(●'◡'●)",
		Banned:        "那个……Master说现在不想和你玩，对不起的说<(＿　＿)>",
		Unbanned:      "那个……之前抱歉了……不过Master说我现在又可以和你玩了O(∩_∩)O",
		RateLimited:   "慢、慢一点啦！咱记不过来了的说(＠_＠;) 之后一分钟里的话咱可能没法告诉Master哦，等一下再重新说吧~",
		ForwardFailed: "消息未能送达，请改发纯文本或稍后重试。",
	},
	Verification: Verification{
		Required: `咱会把消息转给 Master。Master 可以看到你的 Telegram 显示名和用户 ID，回复也会由咱送达哦。
发送消息前，请点击下方按钮完成验证。`,
		Button:  "开始验证",
		Success: "验证成功，请重新发送消息。",
		Failed:  "验证失败或已过期，请发送 /start 重试。",
	},
	Settings: Settings{
		Title:              "设置",
		ToggleNotification: "切换回复确认提示",
		Automatic:          "自动识别",
		AdminLanguage:      "Master 的语言",
		VisitorLanguage:    "访客的语言",
		Detail: `设置
Master 的语言 · %s
访客的语言 · %s
%s
日志级别 · %s`,
		MenusPending: "语言记好啦，命令菜单稍后会再试着同步哦。",
	},
	Logs: Logs{
		Settings: "日志设置",
		Detail: `日志级别 · %s
面板记录会保留 %d 天哦。`,
		DebugUntil:         "到 %s UTC 就会切回 %s 啦。",
		Days:               "%d 天",
		DebugButton:        "DEBUG · 30 分钟",
		Clear:              "清空面板记录",
		Cleared:            "面板记录清空啦。",
		ClearConfirm:       "要清空所有操作记录和异常记录吗？删掉就找不回来啦，服务日志不受影响。",
		Actions:            "操作记录",
		Incidents:          "异常记录",
		NoEvents:           "这里还没有记录哦。",
		Throttled:          "触发限流",
		RetrySeconds:       "%d 秒后重试",
		UnknownEvent:       "未知事件",
		ActionAdmin:        "Master 的语言 →",
		ActionVisitor:      "访客语言 →",
		ActionLevel:        "日志级别 →",
		ActionRetention:    "记录保留时间 →",
		ActionBan:          "封禁用户",
		ActionUnban:        "解封用户",
		ActionUnverify:     "撤销验证",
		PollFailed:         "获取更新失败",
		PollResumed:        "获取更新已恢复",
		MenusFailed:        "命令菜单同步失败",
		MenusSynced:        "命令菜单同步已恢复",
		RetryDelayed:       "转发重试延迟",
		RetryResumed:       "转发重试已恢复",
		ForwardQueued:      "转发失败，已加入重试队列",
		ForwardRetried:     "转发重试成功",
		UpdateFailed:       "处理更新失败",
		UpdateRetried:      "更新重试成功",
		ReplyFailed:        "回复发送失败",
		Rejected:           "Telegram 拒绝了请求",
		NoticeFailed:       "通知发送失败",
		ConfirmationFailed: "验证回执发送失败",
		DatabaseFailed:     "数据库操作失败",
		Backlog:            "转发队列积压",
		BacklogCleared:     "转发队列已回落",
	},
}
