package commands

import (
	"fmt"
	"strconv"
	"strings"
)

type ForecastHandler struct{}

func (h ForecastHandler) Name() string {
	return "forecast"
}

func (h ForecastHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	if ctx.GameState == nil {
		return CommandResult{}, fmt.Errorf("game state not available")
	}

	protocol := flags["--protocol"]
	ev, evErr := parseIntFlag(flags["--ev"])
	sd, sdErr := parseIntFlag(flags["--sd"])

	if protocol == "" || evErr != nil || sdErr != nil {
		return CommandResult{}, fmt.Errorf("usage: forecast submit --protocol <name> --ev <int> --sd <int>")
	}

	if err := ctx.GameState.SubmitForecast(protocol, ev, sd); err != nil {
		return CommandResult{}, err
	}

	msg := fmt.Sprintf("forecast recorded for %s (ev=%d sd=%d)", protocol, ev, sd)
	return CommandResult{Message: msg, Level: "ok"}, nil
}

func parseIntFlag(v string) (int, error) {
	if strings.TrimSpace(v) == "" {
		return 0, fmt.Errorf("missing")
	}
	return strconv.Atoi(v)
}
