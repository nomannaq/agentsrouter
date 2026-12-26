package security

import (
	"bytes"
	"context"
	"regexp"
	"slices"
)

// Input says what secrets the arguments of a call hold.
type Input struct {
	// Secret is true when a rule is sure that it found one.
	Secret bool
	// Finished is false when not all of it was checked.
	Finished bool
	// Findings has the sure ones first.
	Findings []Finding
}

// percentEncoded is a character as web addresses write it, such as %2F.
var percentEncoded = regexp.MustCompile(`%([0-9A-Fa-f]{2})`)

// CheckInput looks for secrets in the arguments of a call, which are JSON. An
// agent encodes what it puts in a web address, so it also reads them decoded.
func (s *Service) CheckInput(ctx context.Context, args []byte) Input {
	ctx, cancel := context.WithTimeout(ctx, s.maxTime)
	defer cancel()

	input := s.checkInput(ctx, args)
	if !percentEncoded.Match(args) {
		return input
	}
	// Both, because a decoded character can also hide where a key ends.
	second := s.checkInput(ctx, decodePercent(args))
	for _, f := range second.Findings {
		if !slices.Contains(input.Findings, f) {
			input.Findings = append(input.Findings, f)
		}
	}
	input.Secret = input.Secret || second.Secret
	input.Finished = input.Finished && second.Finished
	input.Findings = sureFirst(input.Findings)

	return input
}

// decodePercent decodes what stands in JSON as a query string has it, with a +
// for a space. It writes JSON escapes, so that a decoded quote doesn't end its string.
func decodePercent(args []byte) []byte {
	return percentEncoded.ReplaceAll(bytes.ReplaceAll(args, []byte("+"), []byte(" ")), []byte(`\u00$1`))
}

func (s *Service) checkInput(ctx context.Context, args []byte) Input {
	doc, err := readJSON(args, s.maxText)
	if err != nil {
		return Input{}
	}
	matches, finished := s.findSecrets(ctx, doc)
	slices.SortStableFunc(matches, func(a, b match) int { return sureBefore(a.remove, b.remove) })

	return Input{
		Secret:   len(matches) > 0 && matches[0].remove,
		Finished: finished && doc.complete,
		Findings: doc.findings(matches, finished),
	}
}

func sureFirst(findings []Finding) []Finding {
	slices.SortStableFunc(findings, func(a, b Finding) int { return sureBefore(a.Removed, b.Removed) })

	return findings[:min(len(findings), maxFindings)]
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
