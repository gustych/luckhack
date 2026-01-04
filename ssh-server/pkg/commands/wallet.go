package commands

import (
	"fmt"

	"luckhack-ssh/pkg/teams"
	"luckhack-ssh/pkg/validation"
	"luckhack-ssh/pkg/wallets"
)

type WalletHandler struct {
	Teams   *teams.Registry
	Wallets *wallets.Registry
}

func (h WalletHandler) Name() string { return "wallet" }

func (h WalletHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	if h.Wallets == nil {
		return CommandResult{}, fmt.Errorf("wallet registry unavailable")
	}

	sub := flags["_sub"]
	switch sub {
	case "info", "":
		binding, err := h.Wallets.GetBinding(ctx.TeamID)
		if err != nil {
			return CommandResult{Message: "No wallet bound. Use: wallet bind <address>", Level: "warn"}, nil
		}
		return CommandResult{Message: fmt.Sprintf("Wallet=%s Payment=%s", binding.WalletAddress, binding.PaymentStatus), Level: "ok"}, nil

	case "bind":
		addr := flags["--address"]
		if addr == "" {
			return CommandResult{}, fmt.Errorf("usage: wallet bind --address <evm_address>")
		}
		if err := validation.ValidateWalletAddress(addr); err != nil {
			return CommandResult{}, err
		}
		team, err := h.Teams.GetByID(ctx.TeamID)
		if err != nil {
			return CommandResult{}, err
		}
		if _, err := h.Wallets.BindWallet(ctx.TeamID, team.Name, addr); err != nil {
			return CommandResult{}, err
		}
		return CommandResult{Message: "Wallet bound", Level: "ok"}, nil

	case "history":
		ops := h.Wallets.GetOperations(ctx.TeamID, 10)
		if len(ops) == 0 {
			return CommandResult{Message: "No wallet operations", Level: "ok"}, nil
		}
		var lines []interface{}
		for _, op := range ops {
			lines = append(lines, fmt.Sprintf("[%s] %s: %s", op.Timestamp.Format("15:04:05"), op.Operation, op.Message))
		}
		return CommandResult{Message: "wallet history", Level: "ok", Events: lines}, nil
	}

	return CommandResult{}, fmt.Errorf("unknown wallet subcommand")
}
