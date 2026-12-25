# tego

English | [简体中文](README_CN.md)

tego forwards private Telegram messages to one admin. **Reply to a forwarded message** to send your answer back through the bot. Visitors cannot see the admin’s personal account. The admin can see each visitor’s display name and Telegram user ID.

> [!IMPORTANT]
> **Breaking change · `BOT_LANG` removed**
>
> The bot ignores `BOT_LANG` and does not import its previous value. Remove it from your environment or Compose file. Without saved panel settings, the admin language defaults to English and visitor language to Auto. To keep the previous language for everyone, send `/start` as the admin and select it for both **Admin language** and **Visitor language** under **Settings**.

## Start with Docker Compose

1. Create a bot with [@BotFather](https://t.me/BotFather). Have the bot token and your own numeric Telegram user ID ready.
2. Download the project and create the configuration file.

   ```sh
   git clone https://github.com/Debcharon/tego.git
   cd tego
   cp .env.example .env
   ```

3. Edit `.env` and set both values.

   ```dotenv
   BOT_TOKEN=your_bot_token
   ADMIN_ID=123456789
   ```

   Keep `.env` private and out of Git.

4. Run `docker compose up -d`. Run it again after changing the configuration.

5. Send `/start` to the bot from your admin account to open the admin panel. Message the bot from another account, then use Telegram’s Reply action on the forwarded message. Check that the second account receives your reply.

Compose uses the latest release, `microcharon/tego:latest`. To try unreleased features from `master`, change the image in `docker-compose.yml` to `microcharon/tego:edge`.

### Run without Docker

Download the binary for your platform from [Releases](https://github.com/Debcharon/tego/releases), or run `go run .` from the project directory with Go 1.27.1 or later. Set the environment variables above first. The bot does not load `.env` itself. Use `-data-dir` to choose a data directory.

## Private chat commands

| Command | Visitor | Admin |
| --- | --- | --- |
| `/start` | Start or request a verification button | Open the admin panel |
| `/help` | Show visitor help | Show admin help |
| `/notification` | Toggle delivery confirmations (off by default) | — |
| `/info` | — | Reply to a forwarded message with this command to open the sender’s details |

Admins can also **send a numeric user ID as a separate message** to find a user. Replying with a number sends it to the visitor.

Open the user’s details to ban, unban, or revoke verification. Each action requires confirmation. The panel also lists banned and verified users.

## Languages and logs

Send `/start` as the admin. Changes in **Settings** take effect immediately and survive restarts.

| Panel | What you can do |
| --- | --- |
| Settings | Toggle reply confirmations and choose separate languages for the admin and visitors. Both support English, Simplified Chinese, a playful Simplified Chinese variant, Traditional Chinese, Russian and German. |
| Settings → Log settings | Choose `INFO` (default), `WARN` or `ERROR` for service logs. `DEBUG` adds request timings for 30 minutes, then restores the previous level. Keep panel history for 7, 30 (default) or 90 days, or clear it after confirmation. |
| Status | Refresh uptime and pending forwards. Browse admin actions and incidents, including retries and recoveries. Times are in UTC. |

The admin defaults to English. Visitors default to **Auto**, which uses their Telegram language for bot messages. Russian and German include regional variants. Chinese uses Traditional Chinese for `zh-Hant`, `zh-TW`, `zh-HK` and `zh-MO`, and Simplified Chinese otherwise. An explicit script takes precedence over the region. Other languages fall back to English.

[Telegram command menus](https://core.telegram.org/bots/api#setmycommands) accept only two-letter language codes, so **Auto** uses one Simplified Chinese menu for all Chinese locales. To use Traditional Chinese for both messages and menus, select **繁體中文** under **Admin language** or **Visitor language** for the relevant role. The verification site has its own language settings.

Service logs go to stderr. Use `docker compose logs -f app` to view them. Compose rotates up to three 10 MB files. Panel history is independent of the service log level. Clearing it leaves service logs intact. Neither log includes message bodies, display names or secrets. Only moderation entries in the panel include the affected user ID.

## Optional visitor verification

Follow the [tego-verify deployment guide](https://github.com/Debcharon/tego-verify) to set up Cloudflare Turnstile or hCaptcha. In the bot’s environment, set `VERIFY_URL` to the app’s public HTTPS URL and `VERIFY_SIGNING_KEY` to the same key as the app. Restart the bot to apply the changes. Leave both values empty to skip verification.

Visitors send `/start` to get a verification button. After the bot confirms verification, they must **resend their original message**. The admin skips verification.

## Limits and data

- Each visitor can send 20 messages or commands per minute. The bot drops any excess, so visitors must resend those messages later.
- Run one instance per token. To back up or move the bot, stop it and copy `data/bot.db`. It stores settings, panel history, visitor preferences, bans, verification status and message IDs. Message content stays out of the database.
- The bot deletes forwarding records older than 180 days. You can no longer reply through those messages after cleanup.

## Editing translations

Bot messages and Telegram menu descriptions are compiled into the binary. Edit the corresponding file in [internal/i18n](internal/i18n) (`en.go`, `zh_cn.go`, `zh_cn_moe.go`, `zh_tw.go`, `ru.go` or `de.go`). For a new message, add a field to the relevant group in [language.go](internal/i18n/language.go) and fill it in for every language. Run `go test ./...` to check for missing text and mismatched placeholders, then rebuild the bot.
