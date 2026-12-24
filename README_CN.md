# tego

[English](README.md) | 简体中文

tego 把访客的 Telegram 私信转发给一位管理员。管理员只需在 Telegram 中回复这条转发消息。访客看不到管理员的个人账号，管理员可以看到访客的显示名和 Telegram 用户 ID。

## 用 Docker Compose 启动

1. 在 [@BotFather](https://t.me/BotFather) 创建机器人，获取 Token。准备好管理员自己的 Telegram 数字用户 ID。
2. 下载项目并创建配置文件。

   ```sh
   git clone https://github.com/Debcharon/tego.git
   cd tego
   cp .env.example .env
   ```

3. 编辑 `.env`，将前两项替换为实际值。

   ```dotenv
   BOT_TOKEN=your_bot_token
   ADMIN_ID=123456789
   BOT_LANG=zh_cn
   ```

   `BOT_LANG` 可选，支持 `en`（默认）、`zh_cn` 和 `zh_cn_moe`。请勿公开或提交 `.env`。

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

在用户详情中可封禁、解封或撤销验证，操作前需确认。管理面板还可查看封禁名单、已验证用户和运行概况，在「设置」中可切换回复确认提示。

## 启用访客验证（可选）

按 [tego-verify 部署指南](https://github.com/Debcharon/tego-verify/blob/main/README.zh-CN.md) 配置 Cloudflare Turnstile 或 hCaptcha。在机器人端，将 `VERIFY_URL` 设为验证页的 HTTPS 地址，将 `VERIFY_SIGNING_KEY` 设为两端共用的签名密钥，然后重启机器人。不启用时两项都留空。

访客发送 `/start` 获取验证按钮，收到机器人的验证成功提示后，**重新发送原消息**。管理员免验证。

## 使用限制与数据

- 每位访客每分钟最多发送 20 条消息或命令，超出的内容会被丢弃，请稍后重发。
- 每个 Token 只运行一个实例。备份或迁移时，先停止机器人，再复制 `data/bot.db`。该文件保存用户设置、封禁、验证状态和转发记录，不保存消息正文。
- 机器人会清理超过 180 天的转发记录，清理后无法再通过这些旧消息回复访客。
