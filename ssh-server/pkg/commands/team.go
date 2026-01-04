package commands

import (
	"fmt"
	"strings"

	"luckhack-ssh/pkg/teams"
)

type TeamHandler struct {
	Registry *teams.Registry
}

func (h TeamHandler) Name() string { return "team" }

func (h TeamHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	if h.Registry == nil {
		return CommandResult{}, fmt.Errorf("team registry unavailable")
	}

	sub := flags["_sub"]
	switch sub {
	case "info":
		team, err := h.Registry.GetByID(ctx.TeamID)
		if err != nil {
			return CommandResult{}, err
		}
		lines := []interface{}{
			fmt.Sprintf("Team ID: %s", team.ID),
			fmt.Sprintf("Team Name: %s", team.Name),
			fmt.Sprintf("Email: %s", team.Email),
			fmt.Sprintf("Status: %s", team.Status),
			fmt.Sprintf("Created: %s", team.CreatedAt.Format("2006-01-02 15:04:05")),
			fmt.Sprintf("SSH Keys: %d registered", len(team.SSHPublicKeys)),
		}
		return CommandResult{Message: "Team Info", Level: "ok", Events: lines}, nil

	case "list-keys":
		team, err := h.Registry.GetByID(ctx.TeamID)
		if err != nil {
			return CommandResult{}, err
		}
		var lines []interface{}
		lines = append(lines, fmt.Sprintf("Registered SSH keys for %s:", team.Name))
		for i, key := range team.SSHPublicKeys {
			preview := key
			if len(key) > 50 {
				preview = key[:50] + "..."
			}
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, preview))
		}
		return CommandResult{Message: "SSH Keys", Level: "ok", Events: lines}, nil

	case "add-key":
		// This one is tricky because the key might have spaces and be in remaining parts
		// The generic parser puts everything after the command into flags/args
		// We might need to handle this differently or rely on the flags logic passed in.
		// For now, let's assume the user provided it cleanly or we error out telling them to quote it?
		// Actually, `add-key` usually takes one argument.
		// In the new architecture, flags["_sub"] is the subcommand. 
		// We need to access the raw args to get the key if it wasn't flagged.
		// But `CommandResult` doesn't give us raw args easily.
		// Let's assume the user passes the key as a flag? No, CLI UX is `team add-key <key>`
		// We need to look at how `main.go` parsed it: `strings.Join(parts[2:], " ")`
		
		// FIXME: The current `CommandContext` or `flags` might not carry enough info for unstructured args.
		// I will rely on a new convention: flags["_args"] contains the joined remaining arguments.
		
		key := flags["_args"]
		if key == "" {
			return CommandResult{}, fmt.Errorf("usage: team add-key <ssh_public_key>")
		}

		if err := h.Registry.AddSSHKey(ctx.TeamID, key); err != nil {
			return CommandResult{}, err
		}
		return CommandResult{Message: "SSH key added successfully", Level: "ok"}, nil
	}

	return CommandResult{}, fmt.Errorf("unknown team subcommand")
}