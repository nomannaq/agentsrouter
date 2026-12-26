// Package security checks what a tool returned before the agent gets it. It
// removes secrets and hidden characters, with fixed rules and no AI. It sees
// content and never credentials.
package security

import (
	"context"
	"mime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/betterleaks/betterleaks/v2/scan"
)

// Limits for one result. Past either, the rest goes out unchecked.
const (
	maxText = 1 << 20
	// maxParts limits how many strings a result has, and into how many parts
	// hidden characters may cut them. Each takes memory, even an empty one.
	maxParts = 1 << 18
	maxTime  = time.Second
)

// maxFindings is how many findings a result reports. It limits what we store,
// not what is removed.
const maxFindings = 20

// Status says how far a result was checked for secrets.
type Status string

const (
	// StatusClean means all of it was checked and nothing was removed.
	StatusClean Status = "clean"
	// StatusRedacted means all of it was checked and secrets were removed.
	StatusRedacted Status = "redacted"
	// StatusUnchecked means some or all of it wasn't checked. Secrets found
	// in the rest were still removed.
	StatusUnchecked Status = "unchecked"
)

// Confidence is how sure a rule is that it found a secret.
type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
)

// Finding is something a rule found. It never holds the text itself.
type Finding struct {
	Rule       string
	Confidence Confidence
	// Place is a JSON Pointer to the string, cut to 200 characters. It is
	// empty when the result isn't JSON.
	Place string
	// Removed is false when the rule isn't sure enough to change the result.
	Removed bool
}

// Result is a checked tool result. Body is the input itself when nothing changed.
type Result struct {
	Body     []byte
	Changed  bool
	Status   Status
	Findings []Finding
}

// Service checks tool results. It is safe for concurrent use.
type Service struct {
	audit   AuditLog
	rules   *scan.Scanner
	maxText int
	maxTime time.Duration
}

// New loads the rules. audit records changes to an org's settings.
func New(audit AuditLog) (*Service, error) {
	rules, err := newRules()
	if err != nil {
		return nil, err
	}
	return &Service{audit: audit, rules: rules, maxText: maxText, maxTime: maxTime}, nil
}

// Clean removes secrets, null characters and hidden text from a result. What
// it can't check, it returns as it is, with StatusUnchecked.
func (s *Service) Clean(ctx context.Context, contentType string, body []byte) Result {
	if len(body) == 0 {
		return Result{Body: body, Status: StatusClean}
	}
	ctx, cancel := context.WithTimeout(ctx, s.maxTime)
	defer cancel()

	doc, ok := s.read(contentType, body)
	if !ok {
		return Result{Body: body, Status: StatusUnchecked}
	}
	matches, finished := s.findSecrets(ctx, doc)
	for i, p := range doc.pieces {
		if withoutHidden(p.text) != p.text {
			matches = append(matches, match{piece: i, rule: ruleHidden, confidence: ConfidenceHigh, remove: true})
		}
	}

	result := Result{Body: body, Status: StatusClean}
	result.Body, result.Changed = doc.without(matches)
	result.Findings = findings(doc.json, result.Body, matches)
	for _, m := range matches {
		if m.secret() && m.remove {
			result.Status = StatusRedacted
		}
	}
	if !finished || !doc.complete {
		result.Status = StatusUnchecked
	}
	return result
}

// read finds the text in a result, or reports that it has none, like an image.
func (s *Service) read(contentType string, body []byte) (document, bool) {
	mediaType, _, _ := mime.ParseMediaType(contentType)
	saysJSON := strings.HasSuffix(mediaType, "json")
	if start := strings.TrimLeft(string(body[:min(len(body), 64)]), " \t\r\n"); saysJSON || strings.HasPrefix(start, "{") || strings.HasPrefix(start, "[") {
		if doc, err := readJSON(body, s.maxText); err == nil {
			return doc, true
		}
	}
	if !saysJSON && !strings.HasPrefix(mediaType, "text/") && !utf8.Valid(body) {
		return document{}, false
	}
	doc := readText(body, s.maxText)
	// A letter can be written as \u0067 in JSON, which only a parser undoes.
	doc.complete = doc.complete && !saysJSON
	return doc, true
}
