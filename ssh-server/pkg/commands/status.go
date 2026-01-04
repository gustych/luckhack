package commands

import "fmt"

type StatusHandler struct{}

func (h StatusHandler) Name() string { return "status" }

func (h StatusHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	return CommandResult{Message: fmt.Sprintf("session=%s team=%s", ctx.SessionID, ctx.TeamID), Level: "ok"}, nil
}
