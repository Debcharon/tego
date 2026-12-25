package i18n

var chinese = Language{
	Code: "zh_cn",
	Name: "简体中文",
	Common: Common{
		NotificationOn:  "已开启送达提示。",
		NotificationOff: "已关闭送达提示。",
		UnknownCommand:  "未知命令。发送 /help 查看可用命令。",
		NotAdmin:        "您不是管理员",
		Back:            "返回",
		Yes:             "是",
		No:              "否",
		Confirm:         "确认",
		Cancel:          "取消",
		Refresh:         "刷新",
	},
	Commands: Commands{
		AdminStart:   "打开管理面板",
		VisitorStart: "开始使用",
		Info:         "回复转发消息管理发送者",
		Notification: "切换送达提示",
		Help:         "查看帮助",
	},
	Admin: Admin{
		Help: `tego %s
回复转发消息即可通过机器人回信。
/start - 打开管理面板
/info - 回复转发消息，管理发送者
/help - 查看帮助
单独发送数字 ID 即可查找用户。在「设置」中调整语言、回复确认提示和日志，在「运行概况」中查看记录。
https://github.com/Debcharon/tego`,
		ReplyRequired:    "请回复一条转发消息。",
		SenderNotFound:   "找不到这条消息的发送者。",
		UnsupportedReply: "暂不支持回复当前类型的消息",
		ReplySent: `消息已回复
接收者：%s %d`,
		BlockedByUser:   "此用户已停用机器人，无法回复",
		UserNotFound:    "无此用户",
		VerificationOn:  "已启用",
		VerificationOff: "未启用",
		Home: `tego %s · 管理面板
请选择操作：`,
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
		Empty:   "暂无用户。",
		Invalid: "此面板操作已失效，请发送 /start 重新打开。",
		UserDetail: `用户：%s
ID：%d
已封禁：%s
已验证：%s
最后活跃：%s`,
		Ban:             "封禁",
		Unban:           "解封",
		Unverify:        "撤销验证",
		ConfirmAction:   "确认执行 %s？对象：%s（%d）",
		ListSummary:     "第 %d/%d 页 · 共 %d 人",
		ListLegend:      "🚫 已封禁 · ✓ 已验证",
		LastSeenUnknown: "暂无记录",
		Search:          "搜索用户",
		SearchHint:      "请单独发送数字用户 ID。回复转发消息时输入的数字会发给访客。",
	},
	Visitor: Visitor{
		Start: `消息会转交管理员。管理员可以查看你的 Telegram 显示名和用户 ID，并通过机器人回复。
发送 /notification 可切换送达提示，默认关闭。`,
		Help: `tego %s
消息会转交管理员。管理员可以查看你的 Telegram 显示名和用户 ID，并通过机器人回复。
/start - 开始使用或获取新的验证按钮
/notification - 切换消息送达提示
/help - 查看本帮助
如启用了验证，请先完成验证，再重新发送原消息。
https://github.com/Debcharon/tego`,
		Forwarded:     "您的消息已被转发给我的主人",
		Banned:        "您已被封禁，将无法向我的主人发送消息",
		Unbanned:      "您已被解除封禁",
		RateLimited:   "发送过于频繁，之后最多一分钟内的消息不会被转达，请稍后重新发送。",
		ForwardFailed: "消息未能送达，请改发纯文本或稍后重试。",
	},
	Verification: Verification{
		Required: `消息会转交管理员。管理员可以查看你的 Telegram 显示名和用户 ID，并通过机器人回复。
发送消息前，请点击下方按钮完成验证。`,
		Button:  "开始验证",
		Success: "验证成功，请重新发送消息。",
		Failed:  "验证失败或已过期，请发送 /start 重试。",
	},
	Settings: Settings{
		Title:              "设置",
		ToggleNotification: "切换回复确认提示",
		Automatic:          "自动识别",
		AdminLanguage:      "管理员语言",
		VisitorLanguage:    "访客语言",
		Detail: `设置
管理员语言 · %s
访客语言 · %s
%s
日志级别 · %s`,
		MenusPending: "语言已保存，命令菜单同步失败，将自动重试。",
	},
	Logs: Logs{
		Settings: "日志设置",
		Detail: `日志级别 · %s
面板记录保留 %d 天`,
		DebugUntil:         "将在 %s UTC 恢复为 %s。",
		Days:               "%d 天",
		DebugButton:        "DEBUG · 30 分钟",
		Clear:              "清空面板记录",
		Cleared:            "面板记录已清空。",
		ClearConfirm:       "确认删除全部操作记录和异常记录？清空后无法恢复，服务日志不受影响。",
		Actions:            "操作记录",
		Incidents:          "异常记录",
		NoEvents:           "暂无记录。",
		Throttled:          "触发限流",
		RetrySeconds:       "%d 秒后重试",
		UnknownEvent:       "未知事件",
		ActionAdmin:        "管理员语言 →",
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
