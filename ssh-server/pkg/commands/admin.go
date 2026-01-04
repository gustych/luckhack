package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type AdminHandler struct{}

func (h AdminHandler) Name() string { return "admin" }

func (h AdminHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	if !isAdmin(ctx.TeamID) {
		return CommandResult{}, fmt.Errorf("admin access denied")
	}

	action := flags["_sub"]
	file := flags["--file"]
	if file == "" {
		file = "state_backup.json"
	}
	if !isSafeBackupPath(file) {
		return CommandResult{}, fmt.Errorf("invalid backup path")
	}

	type backupBundle struct {
		Teams     json.RawMessage `json:"teams"`
		Sessions  json.RawMessage `json:"sessions"`
		Wallets   json.RawMessage `json:"wallets"`
		Ledger    json.RawMessage `json:"ledger"`
		Timestamp time.Time       `json:"timestamp"`
	}

	backupDir := os.Getenv("BACKUP_DIR")
	if backupDir == "" {
		backupDir = "./backups"
	}

	switch action {
	case "backup":
		bundle := backupBundle{Timestamp: time.Now()}
		if data, err := os.ReadFile(ctx.TeamsFile); err == nil {
			bundle.Teams = data
		}
		if data, err := os.ReadFile(ctx.SessionsFile); err == nil {
			bundle.Sessions = data
		}
		if data, err := os.ReadFile(ctx.WalletsFile); err == nil {
			bundle.Wallets = data
		}
		if data, err := os.ReadFile(ctx.LedgerFile); err == nil {
			bundle.Ledger = data
		}

		if err := os.MkdirAll(backupDir, 0755); err != nil {
			return CommandResult{}, fmt.Errorf("make backup dir: %w", err)
		}
		full := filepath.Join(backupDir, file)
		data, err := json.MarshalIndent(bundle, "", "  ")
		if err != nil {
			return CommandResult{}, fmt.Errorf("encode bundle: %w", err)
		}
		if err := os.WriteFile(full, data, 0600); err != nil {
			return CommandResult{}, fmt.Errorf("write backup: %w", err)
		}
		return CommandResult{Message: fmt.Sprintf("backup created at %s", full), Level: "ok"}, nil
	case "restore":
		full := filepath.Join(backupDir, file)
		data, err := os.ReadFile(full)
		if err != nil {
			return CommandResult{}, fmt.Errorf("read backup: %w", err)
		}
		var bundle backupBundle
		if err := json.Unmarshal(data, &bundle); err != nil {
			return CommandResult{}, fmt.Errorf("decode backup: %w", err)
		}

		if len(bundle.Teams) > 0 {
			_ = os.WriteFile(ctx.TeamsFile, bundle.Teams, 0600)
		}
		if len(bundle.Sessions) > 0 {
			_ = os.WriteFile(ctx.SessionsFile, bundle.Sessions, 0600)
		}
		if len(bundle.Wallets) > 0 {
			_ = os.WriteFile(ctx.WalletsFile, bundle.Wallets, 0600)
		}
		if len(bundle.Ledger) > 0 {
			_ = os.WriteFile(ctx.LedgerFile, bundle.Ledger, 0600)
		}

		return CommandResult{Message: fmt.Sprintf("restore applied from %s", full), Level: "ok"}, nil
	default:
		return CommandResult{}, fmt.Errorf("usage: admin <backup|restore> --file <name>")
	}
}

func isAdmin(teamID string) bool {
	admins := strings.Split(os.Getenv("ADMIN_TEAM_IDS"), ",")
	for _, id := range admins {
		if strings.TrimSpace(id) == "" {
			continue
		}
		if strings.TrimSpace(id) == teamID {
			return true
		}
	}
	return false
}

func isSafeBackupPath(path string) bool {
	clean := filepath.Clean(path)
	if filepath.IsAbs(clean) || strings.Contains(clean, "..") {
		return false
	}
	backupDir := os.Getenv("BACKUP_DIR")
	if backupDir == "" {
		backupDir = "./backups"
	}
	full := filepath.Join(backupDir, clean)
	return strings.HasPrefix(full, filepath.Clean(backupDir))
}
