package commands

import (
	"fmt"
)

type AdminHandler struct{}

func (h AdminHandler) Name() string { return "admin" }

func (h AdminHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	return CommandResult{}, fmt.Errorf("admin commands require elevated access (run via legacy path)")
}
