package commands

import (
	"fmt"

	"luckhack-ssh/pkg/ledger"
)

type LedgerHandler struct {
	Ledger *ledger.Registry
}

func (h LedgerHandler) Name() string { return "ledger" }

func (h LedgerHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	if h.Ledger == nil {
		return CommandResult{}, fmt.Errorf("ledger unavailable")
	}

	sub := flags["_sub"]
	if sub == "" || sub == "info" {
		bal := h.Ledger.GetBalance(ctx.TeamID)
		return CommandResult{Message: fmt.Sprintf("Balance — AT=%d MT=%d", bal.AT, bal.MT), Level: "ok"}, nil
	}

	if sub == "export" {
		return CommandResult{Message: "Ledger stored server-side (export)", Level: "ok"}, nil
	}

	return CommandResult{}, fmt.Errorf("unknown ledger subcommand")
}
