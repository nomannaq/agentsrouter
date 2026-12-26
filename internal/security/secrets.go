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
// rules. So they get it in blocks. A secret at the edge of one is whole in the
// next, which starts earlier for a private key: those can be longer than the overlap.
const (
	blockSize    = 64 << 10
	blockOverlap = 8 << 10
)

// ownKeys finds our own keys, codes and tokens: a prefix, then 26 characters and
// a checksum of 7 in base32. See newCredential in accounts.
var ownKeys = config.Rule{
	ID:          "agentsrouter-key",
	Description: "An agentsrouter API key, code or token",
	Regex:       `ar_(?:live|code|at|rt)_[A-Z2-7]{33}`,
	Keywords:    []string{"ar_live_", "ar_code_", "ar_at_", "ar_rt_"},
	Confidence:  string(ConfidenceHigh),
}

// ruleAWS finds the ID of an AWS key, with the secret beside it if there is one.
// The ID isn't secret, and it is part of every signed download link.
const ruleAWS = "aws-access-token"

// Most rules were written for source code, where a quote or a space follows a
// key. In a web page it can be "<", "," or anything else that isn't part of one.
const (
	codeEnding = "(?:\\\\?['\"\\x60]|[\\s;)]|\\\\[nr]|$)"
	anyEnding  = `(?:[^A-Za-z0-9_+=-]|$)`
)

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

// privateKey replaces the regex of the rule for private keys, which takes any
// text between two headers. A page that only mentions the header twice would
// lose everything in between. This one asks for the key itself: headers such as
// "Proc-Type: 4,ENCRYPTED", then base64, with whatever source code or HTML puts
// between its lines. The end may be missing.
const (
	rulePrivateKey = "private-key"
	keyLineBreak   = "(?:[\\s\"'`,+>|*#]|\\\\[nrt]|<[^<>]{0,80}>|&[a-z0-9#]{2,6};)*"
	privateKey     = `(?i)-----BEGIN[ A-Z0-9_-]{0,100}PRIVATE KEY(?: BLOCK)?-----` +
		`(?:` + keyLineBreak + `(?:Proc-Type|DEK-Info|Version|Comment|Subject): [^\r\n\\<]{0,100}){0,5}` +
		keyLineBreak + `[a-z0-9+/=]{40,}(?:` + keyLineBreak + `[a-z0-9+/=]{16,})*(?:` + keyLineBreak + `[a-z0-9+/=]{1,15})?` +
		`(?:` + keyLineBreak + `-----END[ A-Z0-9_-]{0,100}KEY(?: BLOCK)?-----)?`
)

// curlRules find whatever stands where a curl command has its key. In
// documentation that is often a placeholder, such as YOUR-TOKEN.
var curlRules = []string{"curl-auth-header", "curl-auth-user"}

// jwtRules find signed tokens. Some providers use one as their page cursor.
var jwtRules = []string{"jwt", "jwt-base64"}

// cursorName matches the text before a page cursor, as in "nextCursor: " or
// "?page_token=". Without the cursor an agent can't get the next page. In the
// input of a call anyone who tricks the agent can write that text, so there it
// must be the name of the parameter, and the token its whole value.
var cursorName = regexp.MustCompile(`(?i)(?:cursor|(?:page|next|previous|prev|pagination|continuation)[_-]?token)["']?\s*[:=]\s*["']?$`)

func newRules() (*scan.Scanner, error) {
	rules, err := config.Default()
	if err != nil {
		return nil, fmt.Errorf("security: load rules: %w", err)
	}
	// The low ones guess at passwords. They are wrong most often, and by far the slowest.
	rules.Rules = slices.DeleteFunc(rules.Rules, func(r config.Rule) bool { return r.Confidence == "low" })
	for i := range rules.Rules {
		rules.Rules[i].Regex = strings.ReplaceAll(rules.Rules[i].Regex, codeEnding, anyEnding)
		if rules.Rules[i].ID == rulePrivateKey {
			rules.Rules[i].Regex = privateKey
		}
	}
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
	finished = true
	for start := 0; start < len(text); {
		end := min(start+blockSize, len(text))
		block := text[start:end]
		// By rule too: two can find the same value, and only one of them be sure.
		seen := map[[2]string]bool{}
		_, err := s.rules.Scan(ctx, &sources.Reader{Content: strings.NewReader(block)}, func(f report.Finding) error {
			finished = finished && !f.ComponentSetsTruncated
			for _, value := range secretValues(f) {
				key := [2]string{f.RuleID, value}
				if value == "" || seen[key] {
					continue
				}
				seen[key] = true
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
		next := blockSize - blockOverlap
		if key := strings.LastIndex(block, "-----BEGIN"); key > blockSize/2 {
			next = min(next, key)
		}
		start += next
	}
	return found, finished
}

func secretValues(f report.Finding) []string {
	var values []string
	placeholder := slices.Contains(curlRules, f.RuleID) && !strings.ContainsAny(f.Match.Value, "0123456789")
	if f.RuleID != ruleAWS && !placeholder {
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
		places := d.locate(at, start)
		if slices.Contains(jwtRules, f.RuleID) && cursorName.MatchString(d.visible[max(0, at-64):at]) && (!d.input || d.wholeValue(places)) {
			continue
		}
		for _, m := range places {
			m.rule, m.confidence = f.RuleID, Confidence(f.Confidence)
			m.remove = m.confidence == ConfidenceHigh
			m.replacement = "[secret removed: " + f.RuleID + "]"
			found = append(found, m)
		}
	}
}

// wholeValue reports whether a match is all of a string that stands after its
// name, and not after another string in a list.
func (d document) wholeValue(places []match) bool {
	if len(places) != 1 {
		return false
	}
	m := places[0]
	return m.piece > 0 && d.pieces[m.piece-1].name && m.from == 0 && m.to == len(d.pieces[m.piece].text)
}

func (m match) secret() bool { return m.rule != ruleHidden }

// findings reports each rule once for each string it matched in. Without a
// finished search it leaves out the places: a name in one may hold a secret that
// wasn't found yet.
func (d document) findings(matches []match, finished bool) []Finding {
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
	if !d.json || !finished || len(found) == 0 {
		return found
	}
	// A name can hold a secret itself, also one that we aren't sure enough about
	// to change the result. So the places come from a copy without any of them.
	all := slices.Clone(matches)
	for i := range all {
		all[i].remove = true
	}
	body, _ := d.without(all)
	where := places(body, wanted)
	for i := range found {
		found[i].Place = where[pieces[i]]
	}
	return found
}
