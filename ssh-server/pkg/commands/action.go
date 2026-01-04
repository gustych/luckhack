package commands

import (
	"fmt"
	"strconv"
)

type ActionHandler struct{}

func (h ActionHandler) Name() string {
	return "act"
}

func (h ActionHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	if ctx.GameState == nil {
		return CommandResult{}, fmt.Errorf("game state not available")
	}

	protocol := flags["--protocol"]
	kind := flags["--action"]
	amountStr := flags["--amount"]
	amount, err := strconv.Atoi(amountStr)
	if protocol == "" || kind == "" || err != nil {
		return CommandResult{}, fmt.Errorf("usage: act --protocol <name> --action <kind> --amount <int>")
	}

	points, err := ctx.GameState.ExecuteAction(protocol, kind, amount)
	if err != nil {
		return CommandResult{}, err
	}

	msg := fmt.Sprintf("action recorded protocol=%s kind=%s amount=%d (points≈%d)", protocol, kind, amount, points)
	return CommandResult{Message: msg, Level: "ok"}, nil
}
