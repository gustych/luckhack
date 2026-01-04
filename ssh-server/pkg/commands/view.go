package commands

type ViewHandler struct{}

func (h ViewHandler) Name() string { return "view" }

func (h ViewHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	target := flags["_sub"]
	if target == "" {
		target = flags[""]
	}
	if target == "" {
		target = "arena"
	}
	return CommandResult{Message: "view=" + target, Level: "ok", Events: []interface{}{"view:" + target}}, nil
}
