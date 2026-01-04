package commands

import "fmt"

// Registry holds registered handlers.
type Registry struct {
	handlers map[string]Handler
}

// NewRegistry creates a registry.
func NewRegistry() *Registry {
	return &Registry{handlers: make(map[string]Handler)}
}

// Register adds a handler.
func (r *Registry) Register(h Handler) {
	if h == nil {
		return
	}
	r.handlers[h.Name()] = h
}

// Handler returns a handler by name.
func (r *Registry) Handler(name string) Handler {
	return r.handlers[name]
}

// Execute dispatches to a handler.
func (r *Registry) Execute(name string, ctx Context, flags map[string]string) (CommandResult, error) {
	h := r.Handler(name)
	if h == nil {
		return CommandResult{}, fmt.Errorf("unknown command: %s", name)
	}
	return h.Execute(ctx, flags)
}
