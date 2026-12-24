package home

import (
	"strings"

	"app/handlers/tools"
)

// prompt is something to ask an agent.
type prompt struct {
	label string
	text  string
	// tools can answer it, as provider/tool. The first is the one to suggest when
	// no provider of them is connected.
	tools []string
}

var prompts = []prompt{
	{
		"Web search", "Use AgentsRouter to find five recent articles about AI agents, and sum up each in one sentence with its link.",
		[]string{"exa/search", "valyu/search", "keenable/search", "tinyfish/search", "octen/search", "search1api/search", "serply/google-search", "serpapi/google-search", "sociavault/google-search"},
	},
	{
		"Read a page", "Use AgentsRouter to read https://en.wikipedia.org/wiki/Web_scraping and give me the three main points.",
		[]string{"scrapegraphai/scrape", "valyu/contents", "scrapingdog/scrape", "scrapingant/scrape", "scrapedo/scrape"},
	},
	{
		"Places", "Use AgentsRouter to find three well-rated coffee shops in Berlin, with their addresses and ratings.",
		[]string{"outscraper/google-maps-search", "serpapi/google-maps"},
	},
	{
		"GitHub", "Use AgentsRouter to list the open issues in my GitHub repositories, oldest first.",
		[]string{"github/search-issues"},
	},
}

type listedPrompt struct {
	Label    string         `json:"label"`
	Text     string         `json:"text"`
	Provider tools.Provider `json:"provider"`
}

// listPrompts pairs each prompt with a connected provider, or else with the first
// one offered here. It leaves out a prompt that no provider can answer: GitHub
// isn't offered on a server without its sign-in.
func listPrompts(listed map[string]tools.Provider) []listedPrompt {
	found := []listedPrompt{}
	for _, p := range prompts {
		var chosen tools.Provider
		for _, tool := range p.tools {
			id, _, _ := strings.Cut(tool, "/")
			provider := listed[id]
			if chosen.ID == "" || (provider.Connected && !chosen.Connected) {
				chosen = provider
			}
		}
		if chosen.ID != "" {
			found = append(found, listedPrompt{p.label, p.text, chosen})
		}
	}

	return found
}
