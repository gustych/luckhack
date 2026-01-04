package commands

import (
	"luckhack-ssh/pkg/game"
	"luckhack-ssh/pkg/ledger"
)

// Context bundles dependencies passed to command handlers.
type Context struct {
	TeamID    string
	SessionID string
	GameState *game.GameState
	Ledger    *ledger.Registry
}

// CommandResult is a UI-agnostic result of executing a command.
type CommandResult struct {
	Message string
	Level   string // ok | warn | err
	Events  []interface{}
}

// Handler processes a command.
type Handler interface {
	Name() string
	Execute(ctx Context, flags map[string]string) (CommandResult, error)
}
