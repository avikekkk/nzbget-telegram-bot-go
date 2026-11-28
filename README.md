# NZBGet Bot

A Telegram bot for NZBGet. It searches Usenet through NZBHydra2, adds NZBs to NZBGet, and shows
the download queue as it moves.

You can add downloads from search results or by sending the bot a `.nzb` file. Everyone who adds
something can follow and cancel their own downloads. The owner can see and clear everything.

## What you need

- Go 1.26 or newer
- Telegram API ID and API hash from https://my.telegram.org/apps
- A bot token from BotFather
- NZBGet, with its XML-RPC API reachable from the machine that runs the bot
- Optional: NZBHydra2, for `/search` and for `/grab` with IDs

## Setup

Copy the example file and fill it in:

```bash
cp .env.example .env
```

```env
TELEGRAM_API_ID=123456
TELEGRAM_API_HASH=your_api_hash_here
TELEGRAM_BOT_TOKEN=your_bot_token_here
OWNER_ID=123456789
AUTHORIZED_CHAT_IDS=-1001234567890

NZBGET_URL=https://user:password@nzbget.example.com/xmlrpc
```

- These are required: `TELEGRAM_API_ID`, `TELEGRAM_API_HASH`, `TELEGRAM_BOT_TOKEN`, `OWNER_ID`
  and `NZBGET_URL`. Everything else has a default. `.env.example` lists every setting.
- `AUTHORIZED_CHAT_IDS` is optional. It is a comma-separated list of user or group IDs that may
  use the bot. Group IDs look like `-1001234567890`.
- `NZBGET_URL` is NZBGet's XML-RPC address, with the NZBGet login in it.
- `DATABASE_PATH` (default `nzbgetbot.db`) stores users added with `/auth` and who started each
  download. Both are kept after a restart.
- Logs are written to the console and to `logs/nzbgetbot.log`. The log file starts fresh on each
  run.

## Run

```bash
./start.sh
```

This builds `bin/nzbgetbot` and runs it. Press Ctrl+C to stop.

To build and run it yourself:

```bash
go build -o bin/nzbgetbot ./cmd/nzbgetbot
./bin/nzbgetbot
```

The bot checks that it can reach NZBGet before it connects to Telegram, and stops if it can't.
It logs in with its token on every start and does not save a session file.

## Commands

| Command | What it does |
|---|---|
| `/start`, `/help` | Show the list of commands |
| `/search <query> [--mx\|--mn]` | Search NZBHydra2. Newest first; `--mx` shows the largest first, `--mn` the smallest |
| `/grab <id> [id...]` | Add NZBs by the IDs shown under search results |
| `/grab` as a reply to a `.nzb` file | Add that file |
| `/status` | Show the download queue. Updates every 10 seconds |
| `/cancel <id> [id...]` | Cancel downloads, using the IDs from `/status` |
| `/server` | Show NZBGet's stats and the server's uptime, disk, CPU and RAM |
| `/logs` | Owner only. Send the current log file |
| `/clear` | Owner only. Delete everything in NZBGet's queue and history, after you confirm |
| `/auth [id]`, `/unauth [id]` | Owner only. Allow or remove a user or chat |

- The sort flags must be the last word of `/search`.
- Search results come with `PREV`, `NEXT`, `URL` and `CLOSE` buttons. `URL` opens the full list
  on a Telegraph page. Only the person who searched can use the buttons.
- You can only cancel downloads you started. The owner can cancel any of them.
- `/auth` and `/unauth` work on the user you reply to, an ID you type, or the current chat.

To set the `/` command menu, send `/setcommands` to [@BotFather](https://t.me/BotFather) and
paste:

```text
help - Show the bot commands
search - [query] search NZBs. Flags: --mx largest first, --mn smallest first
grab - [ID-1] [ID-2]... add NZBs from search results, or reply to a .nzb file
status - Live NZBGet queue status
cancel - [ID-1] [ID-2]... cancel queued downloads
server - NZBGet and system stats
logs - Bot log file (admin only)
clear - Wipe the NZBGet queue and history (admin only)
auth - [id] authorize a user or chat (admin only)
unauth - [id] remove authorization (admin only)
```

## Who can use the bot

- The owner (`OWNER_ID`).
- Any user or chat in `AUTHORIZED_CHAT_IDS`.
- Any user or chat the owner adds with `/auth`.

Everyone else gets `Unauthorized`. IDs in `.env` cannot be removed with `/unauth`; edit `.env`
instead.

## NZB search (NZBHydra2)

`/search` and `/grab` with IDs need NZBHydra2. Hydra hands the NZB to NZBGet through the NZBGet
downloader you set up in Hydra.

```env
NZBHYDRA_API_KEY=your_nzbhydra_api_key
# Hydra's API address, with the Hydra login in it
NZBHYDRA_API_URL=https://user:password@hydra.example.com/api
# Where one NZB is fetched from. The bot fills in {guid} and {api_key}
NZBHYDRA_GETNZB_URL=https://hydra.example.com/getnzb/api/{guid}?apikey={api_key}
# The downloader name exactly as it appears in Hydra (Config -> Downloaders)
NZBHYDRA_DOWNLOADER_NAME=NZBGet
SEARCH_RESULTS_PER_PAGE=5
# Hide search results after this many seconds. 0 means only when you press CLOSE
SEARCH_REDACT_SECONDS=0
```

## Tests

```bash
go test ./...
```

Most tests use fake servers, so they need no accounts. A few run against a real NZBGet and
NZBHydra2 when `NZBGET_URL` and `NZBHYDRA_API_URL` are set, and are skipped otherwise.

## Project layout

- `cmd/nzbgetbot/main.go`: starts the bot, sets up logging, handles Ctrl+C.
- `internal/config`: reads and checks `.env`.
- `internal/bot/bot.go`: Telegram setup, command routing, access checks.
- `internal/bot/search.go`: `/search` and its result pages.
- `internal/bot/nzb.go`: `/grab`, `/status` and `/cancel`.
- `internal/bot/clear.go`: `/clear`.
- `internal/bot/admin.go`: `/server`, `/logs`, `/auth`, `/unauth`, help text.
- `internal/nzbget`, `internal/xmlrpc`: NZBGet client.
- `internal/indexers`: NZBHydra2 client.
- `internal/telegraph`: publishes the full search results to Telegraph.
- `internal/store`: SQLite storage for access and download owners.
- `docs/NZBGET_API.md`: NZBGet's API reference.
