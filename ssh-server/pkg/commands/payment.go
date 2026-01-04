package commands

import (
	"fmt"

	"luckhack-ssh/pkg/payments"
	"luckhack-ssh/pkg/teams"
	"luckhack-ssh/pkg/wallets"
)

type PaymentHandler struct {
	Teams   *teams.Registry
	Wallets *wallets.Registry
	Monitor *payments.Monitor
}

func (h PaymentHandler) Name() string { return "payment" }

func (h PaymentHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	sub := flags["_sub"]
	switch sub {
	case "status":
		status, err := h.Wallets.CheckPaymentStatus(ctx.TeamID)
		if err != nil {
			return CommandResult{}, fmt.Errorf("no wallet bound")
		}
		return CommandResult{Message: fmt.Sprintf("Payment Status: %s", status), Level: "ok"}, nil

	case "simulate":
		if h.Monitor != nil {
			h.Monitor.Confirm(ctx.TeamID)
		}
		if err := h.Wallets.VerifyPayment(ctx.TeamID, "system", wallets.PaymentCrypto); err != nil {
			return CommandResult{}, err
		}
		return CommandResult{Message: "Payment marked as verified (simulated)", Level: "ok"}, nil
	}

	return CommandResult{}, fmt.Errorf("unknown payment subcommand")
}
