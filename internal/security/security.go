// Package security checks what a tool returned before the agent gets it. It
// removes secrets and hidden characters, with fixed rules and no AI, and asks a
// detector whether the rest gives the agent orders. It sees content and never
// credentials.
package security

import (
	"bytes"
	"context"
	"mime"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/betterleaks/betterleaks/v2/scan"
)

// Limits for one result. Past either, the rest goes out unchecked.
const (
	maxText = 1 << 20
	// maxParts limits how many strings and escaped characters a result has, and
	// into how many parts hidden characters may cut them. Each takes memory,
	// even an empty one.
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
	// Place is a JSON Pointer to the string, with a * for each name that isn't
	// plain, cut to 200 characters. It is "header" for a header, and empty when
	// the result isn't JSON.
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

	// detectorURL is empty when there is no detector.
	detectorURL string
	detector    *http.Client
	maxScan     time.Duration
	// One turn for each org, by its ID: a chan struct{} with room for one.
	scans *sync.Map
	// pausedUntil is a time in Unix nanoseconds, or 0 while the detector is up.
	pausedUntil *atomic.Int64
}

// New loads the rules. audit records changes to an org's settings. detectorURL
// is where the detector answers. Without it every result stays unscanned.
func New(audit AuditLog, detectorURL string) (*Service, error) {
	if err := checkDetectorURL(detectorURL); err != nil {
		return nil, err
	}
	rules, err := newRules()
	if err != nil {
		return nil, err
	}
	return &Service{
		audit: audit, rules: rules, maxText: maxText, maxTime: maxTime,
		detectorURL: strings.TrimRight(detectorURL, "/"), detector: newDetectorClient(), maxScan: maxScan, scans: &sync.Map{}, pausedUntil: &atomic.Int64{},
	}, nil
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
	result.Findings = doc.findings(matches, finished)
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

// placeHeader is the place of what was found in a header.
const placeHeader = "header"

// CleanHeader removes secrets from the values of a result's headers. It changes
// the map it gets.
func (s *Service) CleanHeader(ctx context.Context, header http.Header) Result {
	ctx, cancel := context.WithTimeout(ctx, s.maxTime)
	defer cancel()
	var all bytes.Buffer
	if err := header.Write(&all); err != nil {
		return Result{Status: StatusUnchecked}
	}
	result := s.Clean(ctx, "text/plain", all.Bytes())
	for i := range result.Findings {
		result.Findings[i].Place = placeHeader
	}
	if !result.Changed {
		return result
	}
	for name, values := range header {
		for i, value := range values {
			// With its name, because some rules and page cursors need it.
			line := s.Clean(ctx, "text/plain", []byte(name+": "+value))
			values[i] = strings.TrimPrefix(string(line.Body), name+": ")
			if line.Status == StatusUnchecked {
				result.Status = StatusUnchecked
			}
		}
	}
	return result
}

// read finds the text in a result, or reports that it has none, like an image.
func (s *Service) read(contentType string, body []byte) (document, bool) {
	mediaType, params, _ := mime.ParseMediaType(contentType)
	if wide(params["charset"], body) {
		return document{}, false
	}
	saysJSON := strings.HasSuffix(mediaType, "json")
	start := bytes.TrimLeft(bytes.TrimPrefix(body, byteOrderMark), " \t\r\n")
	if saysJSON || bytes.HasPrefix(start, []byte("{")) || bytes.HasPrefix(start, []byte("[")) {
		if doc, err := readJSON(body, s.maxText); err == nil {
			return doc, true
		}
	}
	isText := saysJSON || strings.HasPrefix(mediaType, "text/")
	if !isText && (!utf8.Valid(body) || bytes.IndexByte(body, 0) >= 0) {
		return document{}, false
	}
	doc := readText(body, s.maxText)
	// The names and the values of broken JSON don't stand next to each other.
	doc.complete = doc.complete && !saysJSON
	return doc, true
}

// wide reports whether a text uses two or four bytes for each character. Half
// of those are null, so removing null characters would destroy it.
func wide(charset string, body []byte) bool {
	charset = strings.ToLower(charset)
	return strings.HasPrefix(charset, "utf-16") || strings.HasPrefix(charset, "utf-32") ||
		bytes.HasPrefix(body, []byte("\xFF\xFE")) || bytes.HasPrefix(body, []byte("\xFE\xFF"))
}
