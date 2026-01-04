package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"luckhack-ssh/pkg/ledger"
	"luckhack-ssh/pkg/sessions"
	"luckhack-ssh/pkg/teams"
	"luckhack-ssh/pkg/wallets"
)

type AdminHandler struct {
	Teams    *teams.Registry
	Sessions *sessions.Manager
	Wallets  *wallets.Registry
	Ledger   *ledger.Registry
}

func (h AdminHandler) Name() string { return "admin" }

func (h AdminHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	if !h.isAdmin(ctx.TeamID) {
		return CommandResult{}, fmt.Errorf("access denied")
	}

	sub := flags["_sub"]
	file := flags["--file"]
	if file == "" {
		file = "state_backup.json"
	}

	sanitizedPath, err := h.sanitizePath(file)
	if err != nil {
		return CommandResult{}, err
	}
	file = sanitizedPath

	switch sub {
	case "backup":
		return h.backup(ctx, file)
	case "restore":
		return h.restore(ctx, file)
	}

	return CommandResult{}, fmt.Errorf("unknown admin subcommand")
}

func (h AdminHandler) isAdmin(teamID string) bool {
	if teamID == "" {
		return false
	}
	for _, id := range strings.Split(os.Getenv("ADMIN_TEAM_IDS"), ",") {
		if strings.TrimSpace(id) == teamID {
			return true
		}
	}
	return false
}

func (h AdminHandler) sanitizePath(file string) (string, error) {
	backupDir := os.Getenv("BACKUP_DIR")
	if backupDir == "" {
		backupDir = "./backups"
	}
	clean := filepath.Clean(file)
	if filepath.IsAbs(clean) || strings.Contains(clean, "..") {
		return "", fmt.Errorf("invalid backup path")
	}
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return "", fmt.Errorf("failed to prepare backup dir")
	}
	return filepath.Join(backupDir, clean), nil
}

type backupBundle struct {
	Teams     json.RawMessage `json:"teams"`
	Sessions  json.RawMessage `json:"sessions"`
	Wallets   json.RawMessage `json:"wallets"`
	Ledger    json.RawMessage `json:"ledger"`
	Timestamp time.Time       `json:"timestamp"`
}

func (h AdminHandler) backup(ctx Context, file string) (CommandResult, error) {
	bundle := backupBundle{Timestamp: time.Now()}

	// Read raw files directly if possible, or dump from memory if we had a dump method.
	// The original code read files. We will assume the files exist on disk at the paths
	// provided in the Context (we need to add file paths to Context or struct).

	// For now, we will rely on the fact that `teamsFile` etc are constants in main.
	// We should pass them in.

	if ctx.TeamsFile != "" {
		if data, err := os.ReadFile(ctx.TeamsFile); err == nil {
			bundle.Teams = data
		}
	}
	if ctx.SessionsFile != "" {
		if data, err := os.ReadFile(ctx.SessionsFile); err == nil {
			bundle.Sessions = data
		}
	}
	if ctx.WalletsFile != "" {
		if data, err := os.ReadFile(ctx.WalletsFile); err == nil {
			bundle.Wallets = data
		}
	}
	if ctx.LedgerFile != "" {
		if data, err := os.ReadFile(ctx.LedgerFile); err == nil {
			bundle.Ledger = data
		}
	}

	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return CommandResult{}, err
	}
	if err := os.WriteFile(file, raw, 0600); err != nil {
		return CommandResult{}, err
	}
	return CommandResult{Message: fmt.Sprintf("Backup saved to %s", file), Level: "ok"}, nil
}

func (h AdminHandler) restore(ctx Context, file string) (CommandResult, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return CommandResult{}, err
	}
	var bundle backupBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return CommandResult{}, err
	}

	if ctx.TeamsFile != "" {
		_ = os.WriteFile(ctx.TeamsFile, bundle.Teams, 0600)
	}
	if ctx.SessionsFile != "" {
		_ = os.WriteFile(ctx.SessionsFile, bundle.Sessions, 0600)
	}
	if ctx.WalletsFile != "" {
		_ = os.WriteFile(ctx.WalletsFile, bundle.Wallets, 0600)
	}
	if ctx.LedgerFile != "" {
		_ = os.WriteFile(ctx.LedgerFile, bundle.Ledger, 0600)
	}

	// Reload registries
	if h.Teams != nil {
		_ = h.Teams.Load()
	}
	if h.Sessions != nil {
		_ = h.Sessions.Load()
	}
	if h.Wallets != nil {
		_ = h.Wallets.Load()
	}
	if h.Ledger != nil {
		_ = h.Ledger.Load()
	}

	return CommandResult{Message: fmt.Sprintf("Restore complete from %s", file), Level: "ok"}, nil
}
