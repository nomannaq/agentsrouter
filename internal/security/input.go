package security

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"net/url"
	"regexp"
	"slices"
)

const (
	// maxInput is as much text as a request may have, so none is too long.
	maxInput = 2 << 20
	// maxInputFindings is lower than for results: nothing but the limit of
	// requests stops an agent that repeats a refused call.
	maxInputFindings = 5
)

// guessRules find more than secrets: a placeholder after "curl -H", or any ID
// near the word Heroku. In an input they are only reported, because a refused
// call costs more than a word that is missing from a result.
var guessRules = []string{"curl-auth-header", "curl-auth-user", "heroku-api-key"}

// Input says what secrets the arguments of a call hold.
type Input struct {
	// Secret is true when a rule is sure that it found one.
	Secret bool
	// Finished is false when not all of it was checked.
	Finished bool
	// Findings has the sure ones first.
	Findings []Finding
}

// CheckInput looks for secrets in the arguments of a call, which are JSON. An
// agent encodes what it puts in a web address, so it also reads them decoded.
func (s *Service) CheckInput(ctx context.Context, args []byte) Input {
	ctx, cancel := context.WithTimeout(ctx, s.maxTime)
	defer cancel()

	input := s.checkInput(ctx, args)
	decoded := decodeQuery(args)
	if bytes.Equal(decoded, args) {
		return input.and(Input{Finished: true}) // for the limit
	}

	// Both, because a + can also be part of a key.
	return input.and(s.checkInput(ctx, decoded))
}

// percentEncoded is text as web addresses write it, such as %2F. One character
// can take several of these.
var percentEncoded = regexp.MustCompile(`(?:%[0-9A-Fa-f]{2})+`)

// decodeQuery decodes JSON as if its strings were query strings, with a + for a
// space. It writes what it decodes as JSON, so that a quote doesn't end its string.
func decodeQuery(args []byte) []byte {
	spaced := bytes.ReplaceAll(args, []byte("+"), []byte(" "))
	return percentEncoded.ReplaceAllFunc(spaced, func(encoded []byte) []byte {
		text, err := url.PathUnescape(string(encoded))
		if err != nil {
			return encoded
		}
		// The error only says that invalid UTF-8 was replaced.
		quoted, _ := jsontext.AppendQuote(nil, text)
		return quoted[1 : len(quoted)-1]
	})
}

func (s *Service) checkInput(ctx context.Context, args []byte) Input {
	doc, err := readJSON(args, maxInput)
	if err != nil {
		return Input{}
	}
	doc.input = true
	matches, finished := s.findSecrets(ctx, doc)
	for i := range matches {
		if slices.Contains(guessRules, matches[i].rule) {
			matches[i].confidence, matches[i].remove = ConfidenceMedium, false
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int { return sureBefore(a.remove, b.remove) })

	return Input{
		Secret:   len(matches) > 0 && matches[0].remove,
		Finished: finished && doc.complete,
		Findings: doc.findings(matches, finished),
	}
}

// and joins what two readings of the same input found.
func (i Input) and(other Input) Input {
	findings := slices.Clone(i.Findings)
	for _, f := range other.Findings {
		if !slices.Contains(findings, f) {
			findings = append(findings, f)
		}
	}
	slices.SortStableFunc(findings, func(a, b Finding) int { return sureBefore(a.Removed, b.Removed) })

	return Input{
		Secret:   i.Secret || other.Secret,
		Finished: i.Finished && other.Finished,
		Findings: findings[:min(len(findings), maxInputFindings)],
	}
}

func sureBefore(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	default:
		return 1
	}
}
