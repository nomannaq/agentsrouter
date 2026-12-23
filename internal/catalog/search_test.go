package catalog

import (
	"slices"
	"strings"
	"testing"
)

func ids(found []Match) []string {
	out := make([]string, len(found))
	for i, m := range found {
		out[i] = m.Provider.ID + "/" + m.Tool.ID
	}
	return out
}

// What an agent might type, and a tool that must be among the first three.
func TestSearchFindsTheRightTool(t *testing.T) {
	c := embedded(t)
	for query, want := range map[string]string{
		"find email address":                 "airscale/email-finder",
		"find someone's email from linkedin": "airscale/email-finder",
		"verify email":                       "hunter/email-verifier",
		"scrape a webpage":                   "scrapedo/scrape",
		"company data":                       "coresignal/company",
		"linkedin profile":                   "icypeas/profile",
		"google maps":                        "serpapi/google-maps",
		"search the web":                     "exa/search",
		"phone number lookup":                "trestle/reverse-phone",
		"google search results":              "serpapi/google-search",
		"answer a question":                  "exa/answer",
		"Instagram":                          "sociavault/instagram-profile",
		"website content as markdown":        "valyu/contents",
		"exa":                                "exa/search",
		"hunt":                               "hunter/email-finder",
		"serpap":                             "serpapi/google-search",
		"scrapecreat":                        "scrapecreators/tiktok-profile",
		"ip":                                 "serpapi/google-maps",
		"github issues":                      "github/list-issues",
		"open pull requests":                 "github/list-pull-requests",
		"in":                                 "sociavault/instagram-profile",
	} {
		got := ids(c.Search(Filter{Query: query}))
		first := got[:min(3, len(got))]
		if !slices.Contains(first, want) {
			t.Errorf("%q: first results %v, want %s among them", query, first, want)
		}
	}
}

func TestSearchFilters(t *testing.T) {
	c := embedded(t)
	all := c.Search(Filter{})
	if len(all) == 0 {
		t.Fatal("no callable tools")
	}
	for _, m := range all {
		if !m.Provider.OwnKeyAllowed() || m.Tool.ProviderID != m.Provider.ID {
			t.Errorf("%s/%s: approved %v, tool of %s", m.Provider.ID, m.Tool.ID, m.Provider.OwnKeyAllowed(), m.Tool.ProviderID)
		}
	}
	if got := ids(all); !slices.IsSorted(providersOf(got)) {
		t.Errorf("not ordered by provider: %v", got)
	}
	if blankQuery := c.Search(Filter{Query: "  "}); len(blankQuery) != len(all) {
		t.Errorf("a blank query found %d tools, want all %d", len(blankQuery), len(all))
	}

	want := 0
	for _, m := range all {
		if m.Tool.Category == CategoryPeople && m.Provider.ID == "hunter" {
			want++
		}
	}
	got := c.Search(Filter{Category: CategoryPeople, ProviderID: "hunter"})
	if want == 0 || len(got) != want {
		t.Errorf("hunter's people tools = %v, want %d", ids(got), want)
	}
	for name, filter := range map[string]Filter{
		"no such word":     {Query: "xylophone"},
		"only short words": {Query: "a to"},
		"no such provider": {ProviderID: "nobody"},
		"not approved":     {ProviderID: "decodo"},
		"none in category": {Category: CategoryScreenshots},
	} {
		if got := c.Search(filter); len(got) != 0 {
			t.Errorf("%s: %v, want nothing", name, ids(got))
		}
	}
}

func providersOf(ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i], _, _ = strings.Cut(id, "/")
	}
	return out
}

func TestCallable(t *testing.T) {
	c := embedded(t)
	if m, ok := c.Callable("exa", "search"); !ok || m.Provider.ID != "exa" || m.Tool.ID != "search" {
		t.Errorf("exa/search = %+v, %v", m, ok)
	}
	for _, id := range [][2]string{{"exa", "nothing"}, {"nobody", "search"}, {"decodo", "scrape"}} {
		if m, ok := c.Callable(id[0], id[1]); ok || m.Tool.ID != "" {
			t.Errorf("%v is callable: %+v", id, m)
		}
	}
}

func TestSameWord(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"scrape", "scraping", true},
		{"verify", "verification", true},
		{"verify", "verifier", true},
		{"find", "finder", true},
		{"company", "companie", true},
		{"people", "person", false},
		{"search", "serp", false},
		{"data", "date", false},
	} {
		if sameWord(tc.a, tc.b) != tc.want || sameWord(tc.b, tc.a) != tc.want {
			t.Errorf("sameWord(%q, %q) = %v, want %v", tc.a, tc.b, !tc.want, tc.want)
		}
	}
	// The start of a word finds the word, not the other way round.
	if !sameWord("webpage", "web") || sameWord("web", "webpage") {
		t.Error(`"web" must find "webpage", and "webpage" must not find "web"`)
	}
	if !sameWord("linkedin", "link") || sameWord("link", "linkedin") {
		t.Error(`"link" must find "linkedin", and "linkedin" must not find "link"`)
	}
}

func TestExampleCharge(t *testing.T) {
	c := embedded(t)
	for _, m := range c.Search(Filter{}) {
		amount, err := m.Tool.ExampleCharge()
		if err != nil || (amount == 0) != m.Tool.Pricing.Free {
			t.Errorf("%s/%s: example costs %d, %v", m.Provider.ID, m.Tool.ID, amount, err)
		}
		if m.Tool.Pricing.Free {
			continue
		}
		if m.Tool.Pricing.Fixed() && amount != m.Tool.Pricing.Price[0].AmountMicro {
			t.Errorf("%s/%s: fixed price %d, example costs %d", m.Provider.ID, m.Tool.ID, m.Tool.Pricing.Price[0].AmountMicro, amount)
		}
	}
	search, _ := c.Callable("exa", "search")
	answer, _ := c.Callable("exa", "answer")
	if search.Tool.Pricing.Fixed() || !answer.Tool.Pricing.Fixed() {
		t.Error("exa/search depends on its arguments and exa/answer doesn't")
	}
}

// "profile" is in many names and "linkedin" in few, so a tool that only
// mentions LinkedIn says more than another network's profile.
func TestRareWordsCountMore(t *testing.T) {
	got := ids(embedded(t).Search(Filter{Query: "linkedin profile"}))
	linkedin, tiktok := slices.Index(got, "aiark/export-person"), slices.Index(got, "scrapecreators/tiktok-profile")
	if linkedin < 0 || tiktok < 0 || linkedin > tiktok {
		t.Errorf("results %v, want aiark/export-person before scrapecreators/tiktok-profile", got)
	}
}

func TestSearchFindsAWordWhileItIsTyped(t *testing.T) {
	c := embedded(t)
	for _, q := range []string{"goo", "goog", "googl", "google"} {
		if got := ids(c.Search(Filter{Query: q})); !slices.Contains(got, "serpapi/google-search") {
			t.Errorf("%q found %v, want serpapi/google-search among them", q, got)
		}
	}
}

func TestSearchByRegion(t *testing.T) {
	c := embedded(t)
	all := c.Search(Filter{})
	total := 0
	for _, region := range Regions() {
		got := c.Search(Filter{Region: region})
		total += len(got)
		for _, m := range got {
			if m.Provider.DataRegion != region {
				t.Errorf("%s: %s is in %s", region, m.Provider.ID, m.Provider.DataRegion)
			}
		}
	}
	if eu := len(c.Search(Filter{Region: RegionEU})); eu == 0 || eu == len(all) || total != len(all) {
		t.Errorf("%d EU tools, %d in all regions, %d callable", eu, total, len(all))
	}
	people := c.Search(Filter{Region: RegionEU, Category: CategoryPeople, Query: "find email"})
	if len(people) == 0 {
		t.Error("the filters and a search don't combine")
	}
}

// "scrape" is a job, not the start of ScrapeCreators' name.
func TestAToolWordIsNotAProvidersName(t *testing.T) {
	for _, category := range []Category{"", CategorySocial} {
		if got := ids(embedded(t).Search(Filter{Query: "scrape", Category: category})); slices.Contains(got, "scrapecreators/tiktok-profile") {
			t.Errorf("%q: found %v", category, got)
		}
	}
}

// The Tools page filters after searching and the API while searching. Both must agree.
func TestFiltersOnlyRemoveResults(t *testing.T) {
	c := embedded(t)
	for _, query := range []string{"", "scrape", "hunt", "find email", "us phone number", "google"} {
		all := c.Search(Filter{Query: query})
		for _, category := range Categories() {
			want := slices.DeleteFunc(slices.Clone(all), func(m Match) bool { return m.Tool.Category != category })
			if got := c.Search(Filter{Query: query, Category: category}); !slices.Equal(ids(got), ids(want)) {
				t.Errorf("%q in %s: %v, want %v", query, category, ids(got), ids(want))
			}
		}
	}
}

func TestTwoLettersAreAWholeWord(t *testing.T) {
	c := embedded(t)
	if got := ids(c.Search(Filter{Query: "us phone number"})); slices.Contains(got, "scrapecreators/tiktok-profile") {
		t.Errorf("\"us\" found \"user\": %v", got)
	}
	if got := ids(c.Search(Filter{Query: "ai answer"})); !slices.Contains(got, "serply/google-search") {
		t.Errorf("\"ai\" didn't find AI overviews: %v", got)
	}
}

// Several tools share a name, so the description has to tell them apart.
func TestDescriptionsTellToolsApart(t *testing.T) {
	seen := map[string]string{}
	for _, m := range embedded(t).Search(Filter{}) {
		id := m.Provider.ID + "/" + m.Tool.ID
		// Without the provider's name, "Search the web with Exa." says what every search tool does.
		text := strings.ToLower(strings.ReplaceAll(m.Tool.Description, m.Provider.Name, ""))
		if other, ok := seen[text]; ok {
			t.Errorf("%s and %s have the same description: %q", other, id, m.Tool.Description)
		}
		seen[text] = id
	}
}
