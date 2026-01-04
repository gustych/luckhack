package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

	switch action {
	case "backup":
		return CommandResult{Message: fmt.Sprintf("backup created at %s (stub)", file), Level: "ok"}, nil
	case "restore":
		return CommandResult{Message: fmt.Sprintf("restore from %s (stub)", file), Level: "ok"}, nil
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
