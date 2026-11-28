// Package config loads and validates bot configuration from the environment.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// DefaultDatabasePath is used when DATABASE_PATH is not set.
const DefaultDatabasePath = "nzbgetbot.db"

// Error is returned when required environment configuration is missing or invalid.
type Error struct {
	msg string
}

func (e *Error) Error() string { return e.msg }

func configErrorf(format string, args ...any) error {
	return &Error{msg: fmt.Sprintf(format, args...)}
}

// Bot holds every setting the bot needs to run.
type Bot struct {
	TelegramAPIID     int
	TelegramAPIHash   string
	TelegramBotToken  string
	OwnerID           int64
	AuthorizedChatIDs []int64

	// NZBGetURL is the NZBGet XML-RPC endpoint, basic-auth credentials included.
	NZBGetURL string

	// NZBHydraAPIKey and NZBHydraAPIURL drive searches. NZBHydraGetNZBURL is a
	// template with {guid} and {api_key} placeholders for fetching one NZB.
	NZBHydraAPIKey    string
	NZBHydraAPIURL    string
	NZBHydraGetNZBURL string
	// NZBHydraDownloaderName is the downloader as configured in Hydra, which
	// hands grabbed NZBs over to NZBGet.
	NZBHydraDownloaderName string

	SearchResultsPerPage int
	// SearchRedact is how long a search result message stays visible before it
	// is redacted automatically. Zero keeps results until CLOSE is tapped.
	SearchRedact time.Duration

	// DatabasePath is the SQLite file holding runtime authorizations and the
	// owner of each download.
	DatabasePath string
}

// renamed maps settings this bot used to read to their current names, so an
// old .env fails loudly instead of being silently ignored.
var renamed = map[string]string{
	"API_ID":          "TELEGRAM_API_ID",
	"API_HASH":        "TELEGRAM_API_HASH",
	"BOT_TOKEN":       "TELEGRAM_BOT_TOKEN",
	"ADMINS":          "OWNER_ID",
	"AUTH_CHATS":      "AUTHORIZED_CHAT_IDS",
	"NZBGET_BASE":     "NZBGET_URL",
	"NZBHYDRA_API":    "NZBHYDRA_API_KEY",
	"NZBHYDRA_URL":    "NZBHYDRA_GETNZB_URL",
	"DOWNLOADER_NAME": "NZBHYDRA_DOWNLOADER_NAME",
	"AUTOREDACT":      "SEARCH_REDACT_SECONDS",
	"DATA_DIR":        "DATABASE_PATH",
}

func clean(value string) string { return strings.TrimSpace(value) }

func env(name string) string { return clean(os.Getenv(name)) }

func checkRenamed() error {
	for old, current := range renamed {
		if env(old) != "" {
			return configErrorf("%s has been renamed to %s; update .env", old, current)
		}
	}
	return nil
}

func parseAuthorizedChatIDs(value string) ([]int64, error) {
	if value == "" {
		return nil, nil
	}

	var chatIDs []int64
	for _, part := range strings.Split(strings.ReplaceAll(value, "\n", ","), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, configErrorf("AUTHORIZED_CHAT_IDS must be a comma-separated list of chat IDs")
		}
		chatIDs = append(chatIDs, id)
	}
	return chatIDs, nil
}

// parseSeconds reads a whole number of seconds, at least min.
func parseSeconds(name, value string, fallback time.Duration, min int) (time.Duration, error) {
	if value == "" {
		return fallback, nil
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds < min {
		return 0, configErrorf("%s must be a whole number of seconds, at least %d", name, min)
	}
	return time.Duration(seconds) * time.Second, nil
}

func parseResultsPerPage(value string) (int, error) {
	if value == "" {
		return 5, nil
	}
	count, err := strconv.Atoi(value)
	if err != nil || count < 1 || count > 10 {
		return 0, configErrorf("SEARCH_RESULTS_PER_PAGE must be a whole number from 1 to 10")
	}
	return count, nil
}

// parseAbsoluteURL rejects a bare host or relative path up front: either one
// fails every request later with a protocol error that says nothing about
// which setting is wrong.
func parseAbsoluteURL(name, value, example string) (string, error) {
	if value == "" {
		return "", nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", configErrorf("%s must be an absolute URL, such as %s", name, example)
	}
	return value, nil
}

// Load reads .env plus the process environment and returns a validated config.
func Load() (*Bot, error) {
	// A missing .env is fine when the environment is already populated.
	if err := godotenv.Load(); err != nil {
		if _, statErr := os.Stat("config.env"); statErr == nil {
			return nil, configErrorf("config.env has been renamed to .env; rename the file")
		}
	}
	if err := checkRenamed(); err != nil {
		return nil, err
	}

	telegramAPIIDRaw := env("TELEGRAM_API_ID")
	telegramAPIHash := env("TELEGRAM_API_HASH")
	telegramBotToken := env("TELEGRAM_BOT_TOKEN")
	ownerIDRaw := env("OWNER_ID")
	nzbgetURL := env("NZBGET_URL")

	if telegramAPIIDRaw == "" {
		return nil, configErrorf("Missing TELEGRAM_API_ID in .env")
	}
	if telegramAPIHash == "" {
		return nil, configErrorf("Missing TELEGRAM_API_HASH in .env")
	}
	if telegramBotToken == "" {
		return nil, configErrorf("Missing TELEGRAM_BOT_TOKEN in .env")
	}
	if ownerIDRaw == "" {
		return nil, configErrorf("Missing OWNER_ID in .env")
	}
	if nzbgetURL == "" {
		return nil, configErrorf("Missing NZBGET_URL in .env")
	}

	telegramAPIID, err := strconv.Atoi(telegramAPIIDRaw)
	if err != nil {
		return nil, configErrorf("TELEGRAM_API_ID must be an integer")
	}

	ownerID, err := strconv.ParseInt(ownerIDRaw, 10, 64)
	if err != nil {
		return nil, configErrorf("OWNER_ID must be a Telegram numeric user ID")
	}

	cfg := &Bot{
		TelegramAPIID:    telegramAPIID,
		TelegramAPIHash:  telegramAPIHash,
		TelegramBotToken: telegramBotToken,
		OwnerID:          ownerID,
		NZBHydraAPIKey:   env("NZBHYDRA_API_KEY"),
	}

	if cfg.AuthorizedChatIDs, err = parseAuthorizedChatIDs(env("AUTHORIZED_CHAT_IDS")); err != nil {
		return nil, err
	}
	if cfg.NZBGetURL, err = parseAbsoluteURL("NZBGET_URL", nzbgetURL, "https://user:password@nzbget.example.com/xmlrpc"); err != nil {
		return nil, err
	}

	if cfg.NZBHydraAPIURL, err = parseAbsoluteURL("NZBHYDRA_API_URL", env("NZBHYDRA_API_URL"), "https://user:password@hydra.example.com/api"); err != nil {
		return nil, err
	}
	cfg.NZBHydraGetNZBURL = env("NZBHYDRA_GETNZB_URL")
	cfg.NZBHydraDownloaderName = env("NZBHYDRA_DOWNLOADER_NAME")
	if cfg.NZBHydraDownloaderName == "" {
		cfg.NZBHydraDownloaderName = "NZBGet"
	}

	if cfg.SearchResultsPerPage, err = parseResultsPerPage(env("SEARCH_RESULTS_PER_PAGE")); err != nil {
		return nil, err
	}
	if cfg.SearchRedact, err = parseSeconds("SEARCH_REDACT_SECONDS", env("SEARCH_REDACT_SECONDS"), 0, 0); err != nil {
		return nil, err
	}

	cfg.DatabasePath = env("DATABASE_PATH")
	if cfg.DatabasePath == "" {
		cfg.DatabasePath = DefaultDatabasePath
	}

	return cfg, nil
}
