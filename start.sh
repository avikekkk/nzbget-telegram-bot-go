#!/usr/bin/env bash
#
# Build and run the bot in the foreground. Press Ctrl+C to stop it.
#
# Works from any directory: it changes to the repo first, because the bot reads
# .env and writes its log and database relative to the working directory.
#
set -euo pipefail

cd "$(dirname "$(readlink -f "$0")")"

if [[ ! -f .env ]]; then
    echo "start.sh: .env not found in $(pwd)" >&2
    echo "  cp .env.example .env   and fill it in" >&2
    exit 1
fi

# Binaries go under bin/ so the build cannot collide with a directory of the
# same name, and the repo root stays clean.
go build -o bin/nzbgetbot ./cmd/nzbgetbot

# exec, so Ctrl+C goes straight to the bot and it can shut down cleanly.
exec ./bin/nzbgetbot
