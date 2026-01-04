package commands

import (
	"fmt"
)

type SessionHandler struct{}

func (h SessionHandler) Name() string { return "session" }

func (h SessionHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	sub := flags["_sub"]
	if sub == "logout" {
		return CommandResult{Message: "logout requested", Level: "ok"}, nil
	}
	if sub == "info" || sub == "" {
		return CommandResult{Message: fmt.Sprintf("session=%s team=%s", ctx.SessionID, ctx.TeamID), Level: "ok"}, nil
	}
	return CommandResult{}, fmt.Errorf("unknown session subcommand")
}
