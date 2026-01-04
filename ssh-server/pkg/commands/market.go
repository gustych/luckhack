package commands

import (
	"fmt"
	"strconv"

	"luckhack-ssh/pkg/ledger"
	"luckhack-ssh/pkg/validation"
)

type MarketHandler struct{}

func (h MarketHandler) Name() string { return "market" }

func (h MarketHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	item := flags["--item"]
	bidStr := flags["--bid"]

	if item == "" || bidStr == "" {
		return CommandResult{}, fmt.Errorf("usage: market bid --item <name> --bid <int>")
	}

	if err := validation.ValidateProtocol(item); err != nil {
		return CommandResult{}, fmt.Errorf("invalid item name: %v", err)
	}
	if err := validation.ValidateFlagValue("--item", item); err != nil {
		return CommandResult{}, fmt.Errorf("invalid item value: %v", err)
	}

	bid, err := strconv.Atoi(bidStr)
	if err != nil {
		return CommandResult{}, fmt.Errorf("invalid bid amount")
	}

	if ctx.Ledger != nil {
		if _, err := ctx.Ledger.Debit(ctx.TeamID, ledger.TokenMT, bid, "market bid", item); err != nil {
			return CommandResult{}, err
		}
	} else {
		return CommandResult{}, fmt.Errorf("ledger unavailable")
	}

	return CommandResult{Message: fmt.Sprintf("Bid placed: %s for %d MT", item, bid), Level: "ok"}, nil
}
