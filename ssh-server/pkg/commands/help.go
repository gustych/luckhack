package commands

type HelpHandler struct{}

func (h HelpHandler) Name() string { return "help" }

func (h HelpHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	return CommandResult{Message: "showing help", Level: "ok"}, nil
}
