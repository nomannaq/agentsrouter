package home

import (
	"strings"
	"testing"

	"app/handlers/tools"
	"app/internal/catalog"
)

func TestPromptsUseToolsOfTheCatalog(t *testing.T) {
	all, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range prompts {
		for _, name := range p.tools {
			provider, tool, _ := strings.Cut(name, "/")
			if _, ok := all.Callable(provider, tool); !ok {
				t.Errorf("%s: %s can't be called", p.label, name)
			}
		}
	}
}

func TestPromptsPreferAConnectedProvider(t *testing.T) {
	listed := map[string]tools.Provider{
		"exa":    {ID: "exa"},
		"octen":  {ID: "octen"},
		"serply": {ID: "serply", Connected: true},
	}
	// Nothing here can answer the other prompts.
	if got := listPrompts(listed); len(got) != 1 || got[0].Provider.ID != "serply" {
		t.Errorf("one connected: %+v", got)
	}
	delete(listed, "serply")
	if got := listPrompts(listed); len(got) != 1 || got[0].Provider.ID != "exa" {
		t.Errorf("none connected: %+v", got)
	}
}
