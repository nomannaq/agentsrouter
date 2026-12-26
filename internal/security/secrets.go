package security

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/betterleaks/betterleaks/v2/config"
	"github.com/betterleaks/betterleaks/v2/report"
	"github.com/betterleaks/betterleaks/v2/scan"
	"github.com/betterleaks/betterleaks/v2/sources"
)

// A rule can't stop halfway through a text, and Scan checks the time only between
// rules. So they get it in blocks. A secret at the edge of one is whole in the next.
const (
	blockSize    = 64 << 10
	blockOverlap = 8 << 10
)

// ownKeys finds our own keys, codes and tokens: a prefix, then 26 characters and
// a checksum of 7 in base32. See newCredential in accounts.
var ownKeys = config.Rule{
	ID:          "agentsrouter-key",
	Description: "An agentsrouter API key, code or token",
	Regex:       `\b(ar_(?:live|code|at|rt)_[A-Z2-7]{33})\b`,
	Keywords:    []string{"ar_live_", "ar_code_", "ar_at_", "ar_rt_"},
	Confidence:  string(ConfidenceHigh),
}

// ruleAWS finds the ID of an AWS key, with the secret beside it if there is one.
// The ID isn't secret, and it is part of every signed download link.
const ruleAWS = "aws-access-token"

// secretParts are the second halves of a key that are secret too. The others,
// such as client IDs, user names and host names, stay in the result.
var secretParts = []string{
	"alibaba-sts-security-token",
	"aws-secret-access-key",
	"exoscale-api-secret",
	"ovh-consumer-key",
	"polymarket-api-secret",
	"polymarket-passphrase",
}

// jwtRules find signed tokens. Some providers use one as their page cursor.
var jwtRules = []string{"jwt", "jwt-base64"}

// cursorName matches the text before a page cursor, as in "nextCursor: " or
// "?page_token=". Without the cursor an agent can't get the next page.
var cursorName = regexp.MustCompile(`(?i)(?:cursor|(?:page|next|previous|prev|pagination|continuation)[_-]?token)["']?\s*[:=]\s*["']?$`)

func newRules() (*scan.Scanner, error) {
	rules, err := config.Default()
	if err != nil {
		return nil, fmt.Errorf("security: load rules: %w", err)
	}
	// The low ones guess at passwords. They are wrong most often, and by far the slowest.
	rules.Rules = slices.DeleteFunc(rules.Rules, func(r config.Rule) bool { return r.Confidence == "low" })
	rules.Rules = append(rules.Rules, ownKeys)
	// No allow signatures: anyone could write betterleaks:allow on a page.
	scanner, err := scan.New(rules, scan.WithAllowSignatures(), scan.WithPrecompile())
	if err != nil {
		return nil, fmt.Errorf("security: compile rules: %w", err)
	}
	return scanner, nil
}

// findSecrets returns the secrets in a document, and whether it got to the end.
func (s *Service) findSecrets(ctx context.Context, doc document) (found []match, finished bool) {
	text := doc.visible
	for start := 0; start < len(text); start += blockSize - blockOverlap {
		end := min(start+blockSize, len(text))
		block := text[start:end]
		seen := map[string]bool{}
		_, err := s.rules.Scan(ctx, &sources.Reader{Content: strings.NewReader(block)}, func(f report.Finding) error {
			for _, value := range secretValues(f) {
				if value == "" || seen[value] {
					continue
				}
				seen[value] = true
				found = append(found, doc.occurrences(f, value, start, end)...)
			}
			return nil
		})
		if err != nil {
			return found, false
		}
		if end == len(text) {
			break
		}
	}
	return found, true
}

func secretValues(f report.Finding) []string {
	var values []string
	if f.RuleID != ruleAWS {
		values = append(values, f.Match.Value)
	}
	for _, set := range f.ComponentSets {
		for _, part := range set.Components {
			if slices.Contains(secretParts, part.RuleID) {
				values = append(values, part.Match.Value)
			}
		}
	}
	return values
}

// occurrences finds every place in a block with this value.
func (d document) occurrences(f report.Finding, value string, start, end int) []match {
	var found []match
	for {
		at := strings.Index(d.visible[start:end], value)
		if at < 0 {
			return found
		}
		at += start
		start = at + len(value)
		if slices.Contains(jwtRules, f.RuleID) && cursorName.MatchString(d.visible[max(0, at-64):at]) {
			continue
		}
		for _, m := range d.locate(at, start) {
			m.rule, m.confidence = f.RuleID, Confidence(f.Confidence)
			m.remove = m.confidence == ConfidenceHigh
			m.replacement = "[secret removed: " + f.RuleID + "]"
			found = append(found, m)
		}
	}
}

func (m match) secret() bool { return m.rule != ruleHidden }

// findings reports each rule once for each string it matched in.
func findings(json bool, body []byte, matches []match) []Finding {
	type key struct {
		piece int
		rule  string
	}
	var found []Finding
	var pieces []int
	seen := map[key]bool{}
	wanted := map[int]bool{}
	for _, m := range matches {
		k := key{m.piece, m.rule}
		if seen[k] {
			continue
		}
		if len(found) == maxFindings {
			break
		}
		seen[k], wanted[m.piece] = true, true
		found = append(found, Finding{Rule: m.rule, Confidence: m.confidence, Removed: m.remove})
		pieces = append(pieces, m.piece)
	}
	if !json || len(found) == 0 {
		return found
	}
	where := places(body, wanted)
	for i := range found {
		found[i].Place = where[pieces[i]]
	}
	return found
}
