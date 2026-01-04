package commands

import (
	"fmt"
	"strconv"

	"luckhack-ssh/pkg/bounty"
	"luckhack-ssh/pkg/ledger"
)

type BountiesHandler struct {
	Manager *bounty.Manager
}

func (h BountiesHandler) Name() string { return "bounties" }

func (h BountiesHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	if h.Manager == nil {
		return CommandResult{}, fmt.Errorf("bounty manager unavailable")
	}

	sub := flags["_sub"]
	if sub == "" || sub == "list" {
		open := h.Manager.ListOpen()
		if len(open) == 0 {
			return CommandResult{Message: "No open bounties", Level: "ok"}, nil
		}
		var lines []interface{}
		for _, b := range open {
			lines = append(lines, fmt.Sprintf("%s — %s (reward=%d MT, metric=%s)", b.ID, b.Title, b.RewardMT, b.Metric))
		}
		return CommandResult{Message: "open bounties", Level: "ok", Events: lines}, nil
	}

	if sub == "submit" {
		id := flags["--id"]
		scoreStr := flags["--score"]
		payload := flags["--payload"]
		if id == "" || scoreStr == "" {
			return CommandResult{}, fmt.Errorf("usage: bounties submit --id <bounty_id> --score <float> [--payload <data>]")
		}
		scoreVal, err := strconv.ParseFloat(scoreStr, 64)
		if err != nil {
			return CommandResult{}, fmt.Errorf("invalid score: %v", err)
		}
		sub, err := h.Manager.Submit(id, ctx.TeamID, payload, scoreVal)
		if err != nil {
			return CommandResult{}, err
		}
		if sub.Verified {
			for _, b := range h.Manager.ListOpen() {
				if b.ID == id && ctx.Ledger != nil {
					_, _ = ctx.Ledger.Credit(ctx.TeamID, ledger.TokenMT, b.RewardMT, "bounty", id)
					break
				}
			}
			return CommandResult{Message: fmt.Sprintf("Bounty submitted (%s) score=%.3f verified. Reward pending.", id, sub.Score), Level: "ok"}, nil
		}
		return CommandResult{Message: fmt.Sprintf("Bounty submitted (%s) score=%.3f not verified", id, sub.Score), Level: "warn"}, nil
	}

	return CommandResult{}, fmt.Errorf("unknown bounties subcommand")
}
