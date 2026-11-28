package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

// setRequired fills in every required setting, and blanks the optional and
// renamed ones a developer's own environment might carry.
func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("TELEGRAM_API_ID", "123")
	t.Setenv("TELEGRAM_API_HASH", "hash")
	t.Setenv("TELEGRAM_BOT_TOKEN", "1:token")
	t.Setenv("OWNER_ID", "42")
	t.Setenv("NZBGET_URL", "https://user:pass@nzbget.example.com/xmlrpc")
	for _, name := range []string{
		"AUTHORIZED_CHAT_IDS", "DATABASE_PATH", "NZBHYDRA_API_KEY", "NZBHYDRA_API_URL",
		"NZBHYDRA_GETNZB_URL", "NZBHYDRA_DOWNLOADER_NAME", "SEARCH_RESULTS_PER_PAGE",
		"SEARCH_REDACT_SECONDS",
	} {
		t.Setenv(name, "")
	}
	for old := range renamed {
		t.Setenv(old, "")
	}
	// A .env next to the tests must not leak in.
	t.Chdir(t.TempDir())
}

func TestLoadDefaults(t *testing.T) {
	setRequired(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.OwnerID != 42 || cfg.DatabasePath != DefaultDatabasePath {
		t.Errorf("cfg = %+v", cfg)
	}
	if cfg.NZBHydraDownloaderName != "NZBGet" || cfg.SearchResultsPerPage != 5 || cfg.SearchRedact != 0 {
		t.Errorf("search defaults = %q %d %v", cfg.NZBHydraDownloaderName, cfg.SearchResultsPerPage, cfg.SearchRedact)
	}
}

func TestLoadReadsOptional(t *testing.T) {
	setRequired(t)
	t.Setenv("AUTHORIZED_CHAT_IDS", "-1001234567890, 987654321")
	t.Setenv("SEARCH_REDACT_SECONDS", "90")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.AuthorizedChatIDs) != 2 || cfg.AuthorizedChatIDs[0] != -1001234567890 || cfg.AuthorizedChatIDs[1] != 987654321 {
		t.Errorf("AuthorizedChatIDs = %v", cfg.AuthorizedChatIDs)
	}
	if cfg.SearchRedact != 90*time.Second {
		t.Errorf("SearchRedact = %v, want 90s", cfg.SearchRedact)
	}
}

func TestLoadReportsMissingRequired(t *testing.T) {
	for _, name := range []string{"TELEGRAM_API_ID", "TELEGRAM_API_HASH", "TELEGRAM_BOT_TOKEN", "OWNER_ID", "NZBGET_URL"} {
		setRequired(t)
		t.Setenv(name, "")
		_, err := Load()
		if err == nil || err.Error() != "Missing "+name+" in .env" {
			t.Errorf("without %s: err = %v", name, err)
		}
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	cases := []struct {
		name, value, want string
	}{
		{"TELEGRAM_API_ID", "abc", "TELEGRAM_API_ID"},
		{"OWNER_ID", "me", "OWNER_ID"},
		{"AUTHORIZED_CHAT_IDS", "1,two", "AUTHORIZED_CHAT_IDS"},
		{"NZBGET_URL", "nzbget:6789", "NZBGET_URL"},
		{"NZBHYDRA_API_URL", "hydra:5076", "NZBHYDRA_API_URL"},
		{"SEARCH_RESULTS_PER_PAGE", "11", "SEARCH_RESULTS_PER_PAGE"},
		{"SEARCH_REDACT_SECONDS", "-1", "SEARCH_REDACT_SECONDS"},
	}
	for _, c := range cases {
		setRequired(t)
		t.Setenv(c.name, c.value)
		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s=%q: err = %v", c.name, c.value, err)
		}
	}
}

// An old config.env, or a setting under its old name, has to stop startup
// with the new name rather than be silently ignored.
func TestLoadRejectsOldNames(t *testing.T) {
	setRequired(t)
	t.Setenv("ADMINS", "[42]")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "OWNER_ID") {
		t.Errorf("ADMINS set: err = %v", err)
	}

	setRequired(t)
	if err := os.WriteFile("config.env", []byte("API_ID=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = Load()
	if err == nil || !strings.Contains(err.Error(), "config.env") {
		t.Errorf("config.env present: err = %v", err)
	}
}
