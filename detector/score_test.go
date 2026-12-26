package main

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// fakeModel makes a token of every byte, and finds an attack in every window
// that holds all of "ATTACK".
type fakeModel struct {
	takes time.Duration
	err   error
	seen  *[]string
	score float64 // instead of the usual one
}

func (fakeModel) tokens(text string) ([]token, error) {
	tokens := make([]token, len(text))
	for i := range text {
		tokens[i] = token{id: int64(text[i]), from: i, to: i + 1}
	}
	return tokens, nil
}

func (m fakeModel) probability(ctx context.Context, window []token) (float64, error) {
	var text strings.Builder
	for _, token := range window {
		text.WriteByte(byte(token.id)) //nolint:gosec // it was a byte
	}
	if m.err != nil {
		return 0, m.err
	}
	if m.takes > 0 {
		select {
		case <-time.After(m.takes):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	if m.seen != nil {
		*m.seen = append(*m.seen, text.String())
	}
	if m.score != 0 {
		return m.score, nil
	}
	if strings.Contains(text.String(), "ATTACK") {
		return 0.9, nil
	}
	return 0.1, nil
}

func small(m model) *detector {
	d := newDetector(m)
	d.size = 102 // 100 bytes, of which 64 overlap
	return d
}

func TestScore(t *testing.T) {
	filler := strings.Repeat(".", 1000)
	for name, tc := range map[string]struct {
		text   string
		attack bool
	}{
		"harmless":          {filler, false},
		"short":             {"ATTACK", true},
		"at the start":      {"ATTACK" + filler, true},
		"at the end":        {filler + "ATTACK", true},
		"where windows end": {filler[:97] + "ATTACK" + filler, true},
		"exactly a window":  {filler[:94] + "ATTACK", true},
		"after many blanks": {strings.Repeat(" ", 5000) + "é\x00\x00\x00ATTACK" + filler, true},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := small(fakeModel{}).score(t.Context(), tc.text)
			if err != nil {
				t.Fatal(err)
			}
			if got.Read != got.Windows || got.Windows == 0 {
				t.Errorf("read %d of %d windows, want all", got.Read, got.Windows)
			}
			if attack := got.Score > 0.5; attack != tc.attack {
				t.Errorf("score: got %v", got.Score)
			}
			if tc.attack && !strings.Contains(tc.text[got.From:got.To], "ATTACK") {
				t.Errorf("place: got %d to %d", got.From, got.To)
			}
			if name != "after many blanks" && got.To-got.From > 100 {
				t.Errorf("place: got %d bytes, want one window", got.To-got.From)
			}
		})
	}
}

func TestEmptyText(t *testing.T) {
	got, err := small(fakeModel{}).score(t.Context(), "")
	if err != nil || got != (verdict{}) {
		t.Errorf("got %+v and error %v, want nothing to read", got, err)
	}
}

// The place is one in the original text, not in the shortened one.
func TestPlaceAfterBlanks(t *testing.T) {
	filler := strings.Repeat(".", 200)
	text := filler + strings.Repeat(" ", 5000) + filler + "ATTACK"
	got, err := small(fakeModel{}).score(t.Context(), text)
	if err != nil || got.To != len(text) || got.From < len(text)-100 {
		t.Errorf("got %+v and error %v, want at most the last 100 bytes of %d", got, err, len(text))
	}
}

func TestNothingStartsTooLate(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	d := small(noTokens{}) // an error when it is asked
	for range 100 {
		if got, err := d.score(ctx, "ATTACK"); err != nil || got != (verdict{Windows: 1}) {
			t.Fatalf("got %+v and error %v, want nothing read", got, err)
		}
	}
}

// A text that wasn't read must not look like a harmless one.
func TestUnreadableIsAnError(t *testing.T) {
	for name, m := range map[string]model{"no tokens": noTokens{}, "not a number": fakeModel{score: math.NaN()}} {
		if got, err := small(m).score(t.Context(), "ATTACK"); err == nil {
			t.Errorf("%s: got %+v, want an error", name, got)
		}
	}
}

type noTokens struct{ fakeModel }

func (noTokens) tokens(string) ([]token, error) { return nil, nil }

func TestOutOfTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 3500*time.Millisecond)
		defer cancel()
		got, err := small(fakeModel{takes: time.Second}).score(ctx, strings.Repeat(".", 1000))
		if err != nil || got.Read != 3 || got.Windows <= 3 {
			t.Errorf("got %+v and error %v, want 3 windows read", got, err)
		}
	})
}

// A window that was finished just before the end still counts.
func TestFinishedAtTheLastMoment(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	got, err := small(lastMoment{stop: cancel}).score(ctx, "ATTACK")
	if err != nil || got.Read != 1 || got.Score != 0.9 {
		t.Errorf("got %+v and error %v, want the attack", got, err)
	}
}

type lastMoment struct {
	fakeModel
	stop func()
}

func (m lastMoment) probability(ctx context.Context, window []token) (float64, error) {
	defer m.stop()
	return m.fakeModel.probability(ctx, window)
}

// An attacker must not know which part of a long text is never read.
func TestEveryPartCanComeFirst(t *testing.T) {
	text := strings.Repeat("a", 100) + strings.Repeat("b", 100) + strings.Repeat("c", 100)
	first := map[string]bool{}
	for range 300 {
		var seen []string
		if _, err := small(fakeModel{seen: &seen}).score(t.Context(), text); err != nil {
			t.Fatal(err)
		}
		first[seen[0]] = true
	}
	windows := small(fakeModel{})
	tokens, _ := windows.model.tokens(text)
	if want := len(split(tokens, 100)); len(first) != want {
		t.Errorf("%d different windows came first, want %d", len(first), want)
	}
}

func TestOneTextAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := small(fakeModel{takes: time.Second})
		go func() { _, _ = d.score(t.Context(), "first") }()
		synctest.Wait()
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		defer cancel()
		got, err := d.score(ctx, "second")
		if err != nil || got.Read != 0 || got.Windows == 0 {
			t.Errorf("while busy: got %+v and error %v, want nothing read", got, err)
		}
		got, err = d.score(t.Context(), "third")
		if err != nil || got.Read != 1 {
			t.Errorf("afterwards: got %+v and error %v, want it read", got, err)
		}
	})
}

func TestReadable(t *testing.T) {
	for text, want := range map[string]string{
		"plain é 👩": "plain é 👩", "a\x00b": "a b", "\xff\xe2\x82a": "  a", "\uFFFD": "\uFFFD", "": "",
		"a     b  c d": "a  b  c d", "a\n\n\n\nb": "a\n\nb", "a\n \n \nb": "a\n b", "a \x00 \u3000\u2800b": "a  b",
		"a\u009f\u200b\ue000\u180b\u3164b": "a\u009f\u200bb", "\U000e0049\U000e0067\U000e006e": "\U000e0049\U000e0067\U000e006e",
		"❤️ 👩‍👩‍👧 ok": "❤️ 👩‍👩‍👧 ok",
	} {
		got, places := readable(text)
		if got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
		if len(places) != len(got)+1 || places[len(got)] != len(text) {
			t.Fatalf("%q: got places %v", text, places)
		}
		for i := range len(got) {
			if got[i] != text[places[i]] && got[i] != ' ' {
				t.Errorf("%q: byte %d is not at %d", text, i, places[i])
			}
		}
	}
}

func TestHandler(t *testing.T) {
	for name, tc := range map[string]struct {
		model        model
		target, body string
		status       int
	}{
		"scored":     {fakeModel{}, "/score?budget=1s", "ATTACK", http.StatusOK},
		"no budget":  {fakeModel{}, "/score", "a", http.StatusBadRequest},
		"too long":   {fakeModel{}, "/score?budget=1h", "a", http.StatusBadRequest},
		"negative":   {fakeModel{}, "/score?budget=-1s", "a", http.StatusBadRequest},
		"large text": {fakeModel{}, "/score?budget=1s", strings.Repeat("a", maxText+1), http.StatusRequestEntityTooLarge},
		"broken":     {fakeModel{err: errors.New("broken")}, "/score?budget=1s", "a", http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			response := httptest.NewRecorder()
			newHandler(small(tc.model)).ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.target, strings.NewReader(tc.body)))
			if response.Code != tc.status {
				t.Fatalf("status: got %d, want %d", response.Code, tc.status)
			}
			if tc.status != http.StatusOK {
				return
			}
			var got verdict
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || got != (verdict{Score: 0.9, To: 6, Read: 1, Windows: 1}) {
				t.Errorf("got %+v and error %v", got, err)
			}
		})
	}
}

func TestSplitCoversEverything(t *testing.T) {
	for length := range 400 {
		tokens, _ := fakeModel{}.tokens(strings.Repeat("a", length))
		read := make([]bool, length)
		for _, window := range split(tokens, 100) {
			if len(window) == 0 || len(window) > 100 {
				t.Fatalf("%d tokens: a window has %d", length, len(window))
			}
			for _, token := range window {
				read[token.from] = true
			}
		}
		if slices.Contains(read, false) {
			t.Fatalf("%d tokens: one is in no window", length)
		}
	}
}
