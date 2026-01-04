package commands

import (
	"fmt"
	"luckhack-ssh/pkg/duel"
	"luckhack-ssh/pkg/ledger"
	"luckhack-ssh/pkg/validation"
)

type DuelsHandler struct {
	Queue *duel.Queue
}

func (h DuelsHandler) Name() string { return "duels" }

func (h DuelsHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	sub := flags["_sub"]
	switch sub {
	case "status":
		if h.Queue == nil {
			return CommandResult{}, fmt.Errorf("duel queue unavailable")
		}
		return CommandResult{Message: fmt.Sprintf("Duel queue: %d waiting", h.Queue.WaitingCount()), Level: "ok"}, nil

	case "pop":
		if h.Queue == nil {
			return CommandResult{}, fmt.Errorf("duel queue unavailable")
		}
		if match, ok := h.Queue.PopMatch(); ok {
			return CommandResult{Message: fmt.Sprintf("Match paired: %s vs %s (pot=%d MT)", match.Teams[0], match.Teams[1], match.EntryMT), Level: "ok"}, nil
		}
		return CommandResult{Message: "Not enough teams to match", Level: "warn"}, nil

	case "queue", "":
		entryStr := flags["--entry"]
		entry := 10
		if entryStr != "" {
			v, err := validation.ValidateInteger("entry", entryStr, validation.MinEntryFee, validation.MaxEntryFee)
			if err != nil {
				return CommandResult{}, err
			}
			entry = v
		}

		if ctx.Ledger != nil {
			if _, err := ctx.Ledger.Debit(ctx.TeamID, ledger.TokenMT, entry, "duel entry", "duels queue"); err != nil {
				return CommandResult{}, err
			}
		}

		if h.Queue != nil {
			if err := h.Queue.Enqueue(ctx.TeamID, entry); err != nil {
				return CommandResult{}, err
			}
			if match, ok := h.Queue.PopMatch(); ok {
				return CommandResult{Message: fmt.Sprintf("Match found: %s vs %s (pot=%d MT)", match.Teams[0], match.Teams[1], match.EntryMT), Level: "ok"}, nil
			}
			return CommandResult{Message: fmt.Sprintf("Queued for duel with %d MT entry. Waiting=%d", entry, h.Queue.WaitingCount()), Level: "ok"}, nil
		}

		return CommandResult{Message: fmt.Sprintf("Queued for duel with %d MT entry. Matchmaking...", entry), Level: "ok"}, nil
	}

	return CommandResult{}, fmt.Errorf("unknown duels subcommand")
}
