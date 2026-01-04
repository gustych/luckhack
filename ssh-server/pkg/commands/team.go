package commands

import (
	"fmt"
)

type TeamHandler struct{}

func (h TeamHandler) Name() string { return "team" }

func (h TeamHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	sub := flags["_sub"]
	switch sub {
	case "info", "":
		return CommandResult{Message: fmt.Sprintf("team_id=%s", ctx.TeamID), Level: "ok"}, nil
	default:
		return CommandResult{}, fmt.Errorf("unknown team subcommand")
	}
}
