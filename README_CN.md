# tego

[English](README.md) | 简体中文

tego 把访客的 Telegram 私信转发给一位管理员。管理员只需在 Telegram 中回复这条转发消息。访客看不到管理员的个人账号，管理员可以看到访客的显示名和 Telegram 用户 ID。

> [!IMPORTANT]
> **不兼容变更 · 移除 `BOT_LANG`**
>
> 新版不再读取或导入 `BOT_LANG`，可从环境变量或 Compose 配置中移除。尚未保存面板设置时，管理员默认使用英文，访客默认自动识别。如需沿用原来的统一语言，请用管理员账号发送 `/start`，在 **Settings（设置）** 中将「管理员语言」和「访客语言」都选为原来的语言。

## 用 Docker Compose 启动

1. 在 [@BotFather](https://t.me/BotFather) 创建机器人，获取 Token。准备好管理员自己的 Telegram 数字用户 ID。
2. 下载项目并创建配置文件。

   ```sh
   git clone https://github.com/Debcharon/tego.git
   cd tego
   cp .env.example .env
   ```

3. 编辑 `.env`，填入以下两项。

   ```dotenv
   BOT_TOKEN=your_bot_token
   ADMIN_ID=123456789
   ```

   请勿公开或提交 `.env`。

4. 运行 `docker compose up -d`。修改配置后再次运行这条命令。

5. 用管理员账号私聊机器人，发送 `/start` 打开管理面板。再用另一个账号发消息给机器人，测试管理员能否收到消息并回复。

Compose 默认使用正式版 `microcharon/tego:latest`。如需体验 `master` 上尚未发布的功能，将 `docker-compose.yml` 中的镜像改为 `microcharon/tego:edge`。

### 不使用 Docker

从 [Releases](https://github.com/Debcharon/tego/releases) 下载对应平台的程序，或安装 Go 1.27.1 及以上版本后在项目目录运行 `go run .`。两种方式都需先设置上述环境变量，程序不会自动读取 `.env`。可用 `-data-dir` 指定数据目录。

## 私聊命令

| 命令 | 访客 | 管理员 |
| --- | --- | --- |
| `/start` | 开始使用或获取验证按钮 | 打开管理面板 |
| `/help` | 查看访客帮助 | 查看管理员帮助 |
| `/notification` | 切换送达提示（默认关闭） | — |
| `/info` | — | 用这条命令回复转发消息，打开用户详情 |

管理员也可以**单独发送数字用户 ID** 查找用户。回复转发消息时输入的数字会发给访客。

在用户详情中可封禁、解封或撤销验证，操作前需确认。管理面板还可查看封禁名单和已验证用户。

## 语言和日志

管理员发送 `/start` 打开面板。设置立即生效，重启后保留。

| 入口 | 功能 |
| --- | --- |
| 设置 | 切换回复确认提示，分别设置管理员和访客语言。两者都支持英文、简体中文、简体中文（萌系）、繁体中文、俄语和德语。 |
| 设置 → 日志设置 | 服务日志可选 `INFO`（默认）、`WARN` 或 `ERROR`。临时开启 `DEBUG` 可查看请求耗时，30 分钟后恢复原级别。面板记录可保留 7、30（默认）或 90 天，也可确认后清空。 |
| 运行概况 | 刷新运行时间和待转发数量，分页查看操作记录、异常及恢复情况。记录时间为 UTC。 |

管理员默认使用英文。首次切换简体中文请点 **Settings → Admin language → 简体中文**。访客默认使用**自动识别**，机器人按访客的 Telegram 语言发送消息。俄语和德语支持各地区变体。中文标签为 `zh-Hant`、`zh-TW`、`zh-HK` 或 `zh-MO` 时使用繁体中文，其余中文标签使用简体中文。明确指定的简繁体优先于地区。其他语言默认使用英文。

[Telegram 命令菜单](https://core.telegram.org/bots/api#setmycommands)只接受两字母语言码，自动识别时所有中文访客共用简体中文菜单。如需消息和菜单都使用繁体中文，请在「管理员语言」或「访客语言」中为对应角色选择「繁體中文」。验证网页的语言独立设置。

服务日志输出到标准错误，可用 `docker compose logs -f app` 查看。Compose 最多保留 3 个日志文件，每个 10 MB。面板记录独立保存，不受服务日志级别影响，清空面板记录也不会删除服务日志。两类日志均不记录消息正文、显示名或密钥，只有面板中的用户管理操作会记录目标用户 ID。

## 启用访客验证（可选）

按 [tego-verify 部署指南](https://github.com/Debcharon/tego-verify/blob/main/README.zh-CN.md) 配置 Cloudflare Turnstile 或 hCaptcha。在机器人端，将 `VERIFY_URL` 设为验证页的 HTTPS 地址，将 `VERIFY_SIGNING_KEY` 设为两端共用的签名密钥，然后重启机器人。不启用时两项都留空。

访客发送 `/start` 获取验证按钮，收到机器人的验证成功提示后，**重新发送原消息**。管理员免验证。

## 使用限制与数据

- 每位访客每分钟最多发送 20 条消息或命令，超出的内容会被丢弃，请稍后重发。
- 每个 Token 只运行一个实例。备份或迁移时，先停止机器人，再复制 `data/bot.db`。该文件保存机器人设置、面板记录、用户偏好、封禁、验证状态和转发记录，不保存消息正文。
- 机器人会清理超过 180 天的转发记录，清理后无法再通过这些旧消息回复访客。

## 维护翻译

机器人消息和 Telegram 命令菜单文案随程序一起编译。修改译文时，编辑 [internal/i18n](internal/i18n) 下对应的 `en.go`、`zh_cn.go`、`zh_cn_moe.go`、`zh_tw.go`、`ru.go` 或 `de.go`。新增文案时，在 [language.go](internal/i18n/language.go) 的对应结构体中添加字段，并补齐所有语言的译文。运行 `go test ./...` 检查空值和占位符是否一致，重新构建后生效。
