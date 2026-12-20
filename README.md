# tego

English | [简体中文](README_CN.md)

A single-admin Telegram message relay bot written in Go. The admin replies through the bot without exposing their personal account. The admin can see each visitor's Telegram display name and user ID.

## Setup

Install Go 1.27.1 or later and create a Telegram bot. Configure the process environment:

```dotenv
BOT_TOKEN=your_bot_token
ADMIN_ID=123456789
BOT_LANG=en
```

`BOT_TOKEN` and `ADMIN_ID` are required; use your positive numeric Telegram user ID for `ADMIN_ID`. `BOT_LANG` defaults to `en` and also supports `zh_cn` and `zh_cn_moe`. Configuration comes from environment variables, not `.env` files loaded by the binary.

For local PowerShell execution:

```powershell
$env:BOT_TOKEN = "your_bot_token"
$env:ADMIN_ID = "123456789"
$env:BOT_LANG = "en"
go run .
```

For Bash, export the variables and run `go run .`. Use `-data-dir /path/to/data` to select the SQLite directory. Build with `go build -trimpath -ldflags="-s -w" -o bot .`.

For Docker Compose, copy `.env.example` to `.env`, set `BOT_TOKEN` and `ADMIN_ID`, then run `docker compose up -d`. Compose mounts `data/` for persistence and pulls `microcharon/tego:latest`.

## Commands

| Command | Purpose |
| --- | --- |
| `/start` | Visitor introduction or verification; admin opens the inline-button panel |
| `/help` | Usage help for visitors or admin |
| `/status` | Running status; admin also sees version and verification mode |
| `/notification` | Toggle delivery confirmation for yourself |
| `/info` | Reply to a forwarded message to see the sender, last activity and management buttons (admin) |
| `/search <user ID>` | Find a known user by exact numeric ID (admin) |
| `/ban` | Admin: reply to a forwarded message or provide user ID |
| `/unban` | Admin: reply to a forwarded message or provide user ID |
| `/banlist` | Admin: browse banned users |
| `/unverify` | Admin: reply to a forwarded message or provide user ID to revoke verification |

The visitor menu shows `/start`, `/help`, and `/notification`; the admin menu shows `/start`, `/help`, `/info`, `/search`, `/ban`, and `/unban`. Other commands remain available by typing them. `/start` opens the admin panel with user lists, ban and verification controls, status, and notification settings. Panel buttons work only in the admin's private chat.

Choose **Find user** and send a standalone numeric ID, or type `/search 123456789`. Numeric replies to forwarded messages still go to the visitor. User details show the last activity in UTC based on processing time, or “Unknown” for legacy records without a timestamp. Ban, unban and revocation buttons require confirmation.

The bot stores preferences, bans, verification state, message mappings, pending forwards and polling offset in `data/bot.db` (SQLite). Run only one bot instance per token and data directory.

Delivered update IDs prevent most duplicate actions after an update replay, but a crash after Telegram accepts a message can still cause a duplicate on retry.

If Telegram rejects a forward with 400 or 403, the bot tries to notify the visitor. On 5xx errors it saves only the identifiers, attempt count and retry time in SQLite. Retries start at 1 second, double up to 30 seconds and log a warning on the fifth failure. Later forwards from that visitor wait in order while other visitors can continue. Pending forwards survive restarts. Banning a user or revoking verification cancels their pending forwards. Ambiguous network failures can delay later updates while the bot retries at the current offset.

At startup and daily, the bot removes expired verification challenges and message mappings older than 180 days; replies through removed mappings no longer work. Preferences, bans, and verification state are retained. Back up `data/bot.db` before maintenance, and stop the bot before running `VACUUM`. Telegram's `retry_after` is respected when rate limited.

To keep one visitor from stalling the bot, each visitor may send 20 messages or commands per minute; extra ones are dropped, and the visitor is told once per minute. Banned visitors are told about the ban at most once every 10 minutes and are otherwise ignored. These counters are kept in memory and reset on restart.

## Optional visitor verification

Set both `VERIFY_URL` and `VERIFY_SIGNING_KEY` to enable visitor verification. The [tego-verify](https://github.com/Debcharon/tego-verify) Mini App handles Cloudflare Turnstile or hCaptcha. Use its production HTTPS URL and share a key generated with `openssl rand -hex 32` with the Vercel project. Keep the signing key and CAPTCHA secrets out of Git.

When enabled, visitors must pass the CAPTCHA before relaying messages; `/start` requests the verification button, and `/help` and `/status` remain available. Requesting a button with 30 seconds or less remaining refreshes the challenge. Wait for confirmation from the bot before resending the message. The admin is exempt, but bans still apply. Invalid verification settings stop startup; service outages do not bypass verification.

For Docker Compose, put both variables in `.env` or export them. Select `CAPTCHA_PROVIDER` and its keys in tego-verify; the bot needs no provider setting.

## Releases and containers

A `v1.YYYYMMDD.N` tag on `master` triggers tests, GitHub Release archives and checksums, and Docker Hub and GHCR images tagged with the version and `latest`. Each push to `master` publishes an unreleased `edge` image to both registries.

Use `microcharon/tego:latest` for the newest release, pin a published version tag, or use `edge` to follow `master`. Check the intended commit before pushing a release tag.
