# tego

English | [简体中文](README_CN.md)

tego forwards private Telegram messages to one admin. **Reply to a forwarded message** to send your answer back through the bot. Visitors cannot see the admin’s personal account. The admin can see each visitor’s display name and Telegram user ID.

## Start with Docker Compose

1. Create a bot with [@BotFather](https://t.me/BotFather). Have the bot token and your own numeric Telegram user ID ready.
2. Download the project and create the configuration file.

   ```sh
   git clone https://github.com/Debcharon/tego.git
   cd tego
   cp .env.example .env
   ```

3. Edit `.env` and replace the first two values.

   ```dotenv
   BOT_TOKEN=your_bot_token
   ADMIN_ID=123456789
   BOT_LANG=en
   ```

   `BOT_LANG` is optional. Choose `en` (default), `zh_cn`, or `zh_cn_moe`. Keep `.env` private and out of Git.

4. Run `docker compose up -d`. Run it again after changing the configuration.

5. Send `/start` to the bot from your admin account to open the admin panel. Message the bot from another account, then use Telegram’s Reply action on the forwarded message. Check that the second account receives your reply.

Compose uses the latest release, `microcharon/tego:latest`. To try unreleased features from `master`, change the image in `docker-compose.yml` to `microcharon/tego:edge`.

### Run without Docker

Download the binary for your platform from [Releases](https://github.com/Debcharon/tego/releases), or run `go run .` from the project directory with Go 1.27.1 or later. Set the environment variables above first. The bot does not load `.env` itself. Use `-data-dir` to choose a data directory.

## Commands

In a private chat, send `/help` to see commands for your role and installed version. Use `/status` to check the bot and `/notification` to toggle your delivery confirmations (off by default).

| Admin command | How to use it |
| --- | --- |
| `/start` | Open the admin panel to browse users, check status, or change settings |
| `/info` | Reply to a forwarded message with this command to see who sent it |
| `/search 123456789` | Find a known user by numeric ID |
| `/ban`, `/unban` | Block or unblock a visitor |
| `/banlist` | List blocked visitors |
| `/unverify` | Revoke a visitor’s verification |

To block, unblock, or revoke verification, reply to a forwarded message with the command or add the user ID, as in `/ban 123456789`. Send searches as separate messages. Replying with a number sends it to the visitor.

## Optional visitor verification

Follow the [tego-verify deployment guide](https://github.com/Debcharon/tego-verify) to set up Cloudflare Turnstile or hCaptcha. In the bot’s environment, set `VERIFY_URL` to the app’s public HTTPS URL and `VERIFY_SIGNING_KEY` to the same key as the app. Restart the bot to apply the changes. Leave both values empty to skip verification.

Visitors send `/start` to get a verification button. After the bot confirms verification, they must **resend their original message**. The admin skips verification.

## Limits and data

- Each visitor can send 20 messages or commands per minute. The bot drops any excess, so visitors must resend those messages later.
- Run one instance per token. To back up or move the bot, stop it and copy `data/bot.db`. It stores preferences, bans, verification status, and message IDs. Message content stays out of the database.
- The bot deletes forwarding records older than 180 days. You can no longer reply through those messages after cleanup.
