package commands

type ClearHandler struct{}

func (h ClearHandler) Name() string { return "clear" }

func (h ClearHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	return CommandResult{Message: "logs cleared", Level: "ok", Events: []interface{}{"clear_logs"}}, nil
}
