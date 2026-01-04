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
	sub := flags["_sub"]
	args := flags["_args"]

	// "glossary search <term>"
	if sub == "search" {
		query := strings.ToLower(args)
		var matches []interface{}
		for _, t := range glossary.Glossary {
			if strings.Contains(strings.ToLower(t.Name), query) || 
			   strings.Contains(strings.ToLower(t.Plain), query) || 
			   strings.Contains(strings.ToLower(t.Analogy), query) {
				matches = append(matches, fmt.Sprintf("%s: %s", t.Name, t.Plain))
			}
		}
		if len(matches) == 0 {
			return CommandResult{Message: "No matches found", Level: "warn"}, nil
		}
		return CommandResult{Message: "Search Results", Level: "ok", Events: matches}, nil
	}

	// "glossary <term>" or just "glossary"
	termName := sub
	if termName == "" {
		// List all
		var names []string
		for name := range glossary.Glossary {
			names = append(names, name)
		}
		sort.Strings(names)
		var lines []interface{}
		for _, name := range names {
			t := glossary.Glossary[name]
			lines = append(lines, fmt.Sprintf("%s: %s", t.Name, t.Plain))
		}
		return CommandResult{Message: "Glossary Terms", Level: "ok", Events: lines}, nil
	}

	// Lookup term
	if t, ok := glossary.Glossary[strings.ToLower(termName)]; ok {
		var lines []interface{}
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
		return CommandResult{Message: fmt.Sprintf("=== %s ===", t.Name), Level: "ok", Events: lines}, nil
	}

	return CommandResult{}, fmt.Errorf("term not found: %s", termName)
}