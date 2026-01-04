package commands

import (
	"fmt"
	"sort"
	"strings"

	"luckhack-ssh/pkg/glossary"
)

type GlossaryHandler struct{}

func (h GlossaryHandler) Name() string { return "glossary" }

func (h GlossaryHandler) Execute(ctx Context, flags map[string]string) (CommandResult, error) {
	// List all terms
	if flags["_sub"] == "" {
		names := make([]string, 0, len(glossary.Glossary))
		for name := range glossary.Glossary {
			names = append(names, name)
		}
		sort.Strings(names)
		var lines []interface{}
		for _, name := range names {
			t := glossary.Glossary[name]
			lines = append(lines, fmt.Sprintf("%s: %s", t.Name, t.Plain))
		}
		return CommandResult{Message: "glossary", Level: "ok", Events: lines}, nil
	}

	if flags["_sub"] == "search" {
		query := strings.ToLower(strings.TrimSpace(flags["--query"]))
		var lines []interface{}
		for _, t := range glossary.Glossary {
			if strings.Contains(strings.ToLower(t.Name), query) || strings.Contains(strings.ToLower(t.Plain), query) || strings.Contains(strings.ToLower(t.Analogy), query) {
				lines = append(lines, fmt.Sprintf("%s: %s", t.Name, t.Plain))
			}
		}
		return CommandResult{Message: "glossary search", Level: "ok", Events: lines}, nil
	}

	termName := strings.ToLower(flags["_sub"])
	if t, ok := glossary.Glossary[termName]; ok {
		var lines []interface{}
		lines = append(lines, fmt.Sprintf("=== %s ===", t.Name))
		lines = append(lines, t.Plain)
		if t.Analogy != "" {
			lines = append(lines, "Analogy: "+t.Analogy)
		}
		if t.Technical != "" {
			lines = append(lines, "Technical: "+t.Technical)
		}
		for _, ex := range t.Examples {
			lines = append(lines, "• "+ex)
		}
		return CommandResult{Message: "glossary entry", Level: "ok", Events: lines}, nil
	}

	return CommandResult{}, fmt.Errorf("term not found")
}
