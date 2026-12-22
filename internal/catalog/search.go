package catalog

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Filter narrows the callable tools. Zero fields match every tool.
type Filter struct {
	Query      string
	Category   Category
	ProviderID string
}

// MaxQuery is the longest search text, in characters. Search takes longer the more words it gets.
const MaxQuery = 200

// ValidQuery reports whether text from outside can be searched for.
func ValidQuery(q string) bool {
	return utf8.ValidString(q) && utf8.RuneCountInString(q) <= MaxQuery
}

// Match is a tool and the provider offering it.
type Match struct {
	Provider Provider
	Tool     Tool
}

// How much a word counts, by where it appears.
const (
	nameWeight        = 3
	categoryWeight    = 2
	descriptionWeight = 1
)

// Search returns the tools customers can call, best match for the query first.
// Without a query they are ordered by provider ID, then by position in the file.
// A tool needs only one of the query's words, so the last results can be weak.
func (c *Catalog) Search(f Filter) []Match {
	var found []Match
	for _, p := range c.Providers() {
		if !p.OwnKeyAllowed() || (f.ProviderID != "" && p.ID != f.ProviderID) {
			continue
		}
		for _, t := range p.Tools {
			if f.Category == "" || t.Category == f.Category {
				found = append(found, Match{Provider: p, Tool: t})
			}
		}
	}
	if strings.TrimSpace(f.Query) == "" {
		return found
	}

	return rank(found, words(f.Query))
}

// Callable returns one tool that customers can call.
func (c *Catalog) Callable(provider, id string) (Match, bool) {
	p, t, ok := c.Tool(provider, id)
	if !ok || !p.OwnKeyAllowed() {
		return Match{}, false
	}

	return Match{Provider: p, Tool: t}, true
}

// rank drops tools matching none of the query's words and sorts the rest. A
// word counts for more the fewer tools have it: "linkedin" says more than "find".
func rank(found []Match, query []string) []Match {
	indexes := make([]wordIndex, len(found))
	for i, m := range found {
		indexes[i] = index(m)
	}

	scores := make([]float64, len(found))
	for _, word := range query {
		hits := make([]int, len(found))
		tools := 0
		for i := range found {
			hits[i] = indexes[i].weight(word)
			if hits[i] > 0 {
				tools++
			}
		}
		for i, hit := range hits {
			if hit > 0 {
				scores[i] += float64(hit) / float64(tools)
			}
		}
	}

	type scored struct {
		match Match
		score float64
	}
	var kept []scored
	for i, score := range scores {
		if score > 0 {
			kept = append(kept, scored{found[i], score})
		}
	}
	slices.SortStableFunc(kept, func(a, b scored) int { return cmp.Compare(b.score, a.score) })

	ranked := make([]Match, len(kept))
	for i, k := range kept {
		ranked[i] = k.match
	}

	return ranked
}

type wordIndex struct {
	provider []string
	weights  map[string]int
}

func index(m Match) wordIndex {
	x := wordIndex{provider: words(m.Provider.ID + " " + m.Provider.Name), weights: map[string]int{}}
	add := func(text string, weight int) {
		for _, word := range words(text) {
			x.weights[word] = max(x.weights[word], weight)
		}
	}
	add(m.Tool.ID+" "+m.Tool.Name, nameWeight)
	add(m.Tool.Category.Label(), categoryWeight)
	add(m.Tool.Description, descriptionWeight)

	return x
}

// weight is how much a query word counts for this tool, or 0. A provider's name
// must match exactly: "scrape" isn't asking for ScrapeCreators.
func (x wordIndex) weight(query string) int {
	if slices.Contains(x.provider, query) {
		return nameWeight
	}
	best := 0
	for word, weight := range x.weights {
		if weight > best && sameWord(word, query) {
			best = weight
		}
	}

	return best
}

// words splits text into lowercase words without a plural s. Words under three
// letters ("a", "to") say nothing about a tool.
func words(text string) []string {
	var out []string
	for word := range strings.FieldsFuncSeq(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if utf8.RuneCountInString(word) < 3 {
			continue
		}
		if len(word) > 3 && strings.HasSuffix(word, "s") && !strings.HasSuffix(word, "ss") {
			word = strings.TrimSuffix(word, "s")
		}
		if !slices.Contains(out, word) {
			out = append(out, word)
		}
	}

	return out
}

// sameWord also accepts the start of a word, because people see results while
// they type, and other forms of it: "scrape" and "scraping", or "verify" and
// "verification". Those share at least four letters, and all but the last one
// of the shorter word. Four aren't enough when the lengths are far apart:
// "link" isn't "linkedin".
func sameWord(word, query string) bool {
	if strings.HasPrefix(word, query) {
		return true
	}
	shared := 0
	for shared < min(len(word), len(query)) && word[shared] == query[shared] {
		shared++
	}

	if shared == 4 && max(len(word), len(query))-min(len(word), len(query)) > 3 {
		return false
	}

	return shared >= max(4, min(len(word), len(query))-1)
}
