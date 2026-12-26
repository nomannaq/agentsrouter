package security

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const (
	// cutoff is the score from which a result is flagged. It was chosen with the
	// first half of the evaluation: Wolf's own 0.5 flagged 1.7% of the harmless
	// texts there, and this 0.5% (1.2% and 0.7% since the detector shortens blanks).
	cutoff = 0.999
	// maxScan is how long a result waits for the detector, with the wait for its turn.
	maxScan = 3 * time.Second
	// scanGrace is for the answer to arrive. The detector can't stop while it
	// splits a text into tokens.
	scanGrace = 500 * time.Millisecond

	// healthTime is how long the detector has to say that it is up, which it can
	// also while it reads a text. When it doesn't, nobody asks it for pauseTime.
	healthTime = time.Second
	pauseTime  = 10 * time.Second

	// maxNarrow is how many fields of a flagged passage the detector reads once
	// more to find the one to name.
	maxNarrow = 5
)

// Guard says whether a result may hold instructions to the agent.
type Guard string

const (
	// GuardClean means all of it was read and nothing was found.
	GuardClean   Guard = "clean"
	GuardFlagged Guard = "flagged"
	// GuardUnscanned means that not all of it was read, or nothing, and that
	// nothing was found in the rest.
	GuardUnscanned Guard = "unscanned"
)

// Verdict is what the detector says about a result.
type Verdict struct {
	Guard Guard
	// Score is from 0 to 1. It means nothing for GuardUnscanned.
	Score float64
	// Whole is false for a result that was flagged before all of it was read.
	Whole bool
	// Place is the field that is flagged also by itself, or else the one where the
	// flagged passage starts. It is written as in a Finding.
	Place string
}

// HasDetector is false when nothing is ever scanned.
func (s *Service) HasDetector() bool { return s.detectorURL != "" }

// Scan asks the detector whether a result holds instructions to the agent. Give
// it the result after Clean. The verdict can be used also after an error.
func (s *Service) Scan(ctx context.Context, orgID int64, contentType string, body []byte) (Verdict, error) {
	unscanned := Verdict{Guard: GuardUnscanned}
	if !s.HasDetector() {
		return unscanned, nil
	}
	doc, ok := s.read(contentType, body)
	if !ok {
		return unscanned, nil
	}
	// What stands between the strings can take the text past the limit, and the
	// detector refuses a longer one.
	text := doc.visible[:min(len(doc.visible), s.maxText)]
	whole := doc.complete && !doc.smuggles && len(text) == len(doc.visible)
	if strings.TrimSpace(text) == "" {
		if whole {
			return Verdict{Guard: GuardClean, Whole: true}, nil
		}
		return unscanned, nil
	}
	end := time.Now().Add(s.maxScan)
	got, err := s.askInTurn(ctx, orgID, text, end)
	if err != nil {
		return unscanned, fmt.Errorf("security: detector: %w", err)
	}
	whole = whole && got.Read == got.Windows
	switch {
	case got.Score >= cutoff:
		return Verdict{Guard: GuardFlagged, Score: got.Score, Whole: whole, Place: s.placeOf(ctx, orgID, doc, doc.locate(got.From, got.To), end)}, nil
	case !whole:
		return unscanned, nil
	default:
		return Verdict{Guard: GuardClean, Score: got.Score, Whole: true}, nil
	}
}

// answer is what the detector answers. See verdict in detector/score.go.
type answer struct {
	Score         float64
	From, To      int
	Read, Windows int
}

// askInTurn lets an org have one text at a time with the detector, which reads
// one at a time itself. Otherwise an org with many long texts would keep the
// others out. A few such orgs together still can. Waiting takes from the time
// to read, which is up at end.
func (s *Service) askInTurn(ctx context.Context, orgID int64, text string, end time.Time) (answer, error) {
	outOfTime := answer{Windows: 1}
	if !s.available(ctx) {
		return outOfTime, nil
	}
	// The channels stay for as long as the process runs, like the relay's slots.
	value, _ := s.scans.LoadOrStore(orgID, make(chan struct{}, 1))
	turn := value.(chan struct{})
	timer := time.NewTimer(time.Until(end))
	defer timer.Stop()
	select {
	case turn <- struct{}{}:
		defer func() { <-turn }()
	case <-timer.C:
		return outOfTime, nil
	case <-ctx.Done():
		return outOfTime, nil
	}
	// Again, because the one before may have found it down.
	if !s.available(ctx) {
		return outOfTime, nil
	}
	budget := time.Until(end).Milliseconds()
	if budget <= 0 {
		return outOfTime, nil
	}
	got, err := s.ask(ctx, text, budget)
	if err != nil {
		s.checkHealth(ctx)
	}

	return got, err
}

// available is false while the detector is down. Otherwise one that hangs would
// hold every call for seconds, and with it the relay's slots.
func (s *Service) available(ctx context.Context) bool {
	until := s.pausedUntil.Load()
	if until == 0 {
		return true
	}

	return time.Now().UnixNano() >= until && s.checkHealth(ctx)
}

// checkHealth asks whether the detector is up, and starts or ends the pause. A
// failed request doesn't start one by itself: someone can build results that take
// too long to read, and would switch the detector off for everyone.
func (s *Service) checkHealth(ctx context.Context) bool {
	healthCtx, cancel := context.WithTimeout(ctx, healthTime)
	defer cancel()
	req, err := http.NewRequestWithContext(healthCtx, http.MethodGet, s.detectorURL+"/health", nil)
	if err != nil {
		return false
	}
	resp, err := s.detector.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
	up := err == nil && resp.StatusCode == http.StatusOK
	switch {
	case up:
		s.pausedUntil.Store(0)
	case ctx.Err() == nil: // Else the agent left, which says nothing about the detector.
		s.pausedUntil.Store(time.Now().Add(pauseTime).UnixNano())
	}

	return up
}

func (s *Service) ask(ctx context.Context, text string, budget int64) (answer, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(budget)*time.Millisecond+scanGrace)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/score?budget=%dms", s.detectorURL, budget), strings.NewReader(text))
	if err != nil {
		return answer{}, err
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	resp, err := s.detector.Do(req)
	if err != nil {
		return answer{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return answer{}, fmt.Errorf("HTTP %d for %d bytes", resp.StatusCode, len(text))
	}
	got := answer{Score: -1} // An answer without a score must not pass for a harmless one.
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&got); err != nil {
		return answer{}, errors.New("the answer can't be read")
	}
	if got.Score < 0 || got.Score > 1 || got.Score > 0 && got.Read == 0 || got.Read < 0 || got.Windows < 1 || got.Read > got.Windows ||
		got.From < 0 || got.From > got.To || got.To > len(text) {
		return answer{}, errors.New("the answer makes no sense")
	}

	return got, nil
}

// placeOf names the field that a flagged passage is about. A name on the way
// there can be a secret, so it searches for those once more, as findings does.
func (s *Service) placeOf(ctx context.Context, orgID int64, doc document, passage []match, end time.Time) string {
	if !doc.json || len(passage) == 0 {
		return ""
	}
	flagged := s.narrow(ctx, orgID, doc, passage, end)
	ctx, cancel := context.WithTimeout(ctx, s.maxTime)
	defer cancel()
	secrets, finished := s.findSecrets(ctx, doc)

	return doc.findings(slices.Concat([]match{{piece: flagged}}, secrets), finished)[0].Place
}

// narrow finds the field of a passage that is flagged also by itself, the longest
// first, because a passage can hold all of a short result. It returns the first
// one when none is, or when the time is up.
func (s *Service) narrow(ctx context.Context, orgID int64, doc document, passage []match, end time.Time) int {
	first := passage[0].piece
	if len(passage) == 1 {
		return first
	}
	slices.SortStableFunc(passage, func(a, b match) int { return cmp.Compare(b.to-b.from, a.to-a.from) })
	for _, field := range passage[:min(len(passage), maxNarrow)] {
		text := readText([]byte(doc.pieces[field.piece].text[field.from:field.to]), s.maxText).visible
		got, err := s.askInTurn(ctx, orgID, text, end)
		if err != nil {
			break // The result is flagged all the same.
		}
		if got.Score >= cutoff {
			return field.piece
		}
	}
	return first
}

// checkDetectorURL takes an empty address too: then nothing is scanned.
func checkDetectorURL(address string) error {
	if address == "" {
		return nil
	}
	// The error leaves the address out, because it can hold a password.
	if u, err := url.Parse(address); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("security: the detector's address must look like http://detector:8080")
	}

	return nil
}

func newDetectorClient() *http.Client {
	return &http.Client{
		// Never through a proxy from the environment: it would see the results.
		Transport: &http.Transport{
			Proxy:       nil,
			DialContext: (&net.Dialer{Timeout: time.Second}).DialContext,
			// Shorter than the detector's own, or it could close one that we are about to use.
			IdleConnTimeout: time.Minute,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
