package main

import (
	"context"
	"math/rand/v2"
	"unicode/utf8"
)

const (
	// windowSize is how many tokens the model reads at once, with one at each
	// end that marks the start and the end. The model can take 2048, but in the
	// same time it reads twice as much text in windows of 512.
	windowSize = 512
	// windowOverlap keeps an instruction whole that stands where two windows meet.
	windowOverlap = 64
)

// token is a piece of a word, and the bytes of the text it stands for.
type token struct {
	id       int64
	from, to int
}

// model turns a text into tokens, and up to windowSize-2 of them into the
// probability that they give an agent orders. When ctx ends it stops with an error.
type model interface {
	tokens(text string) ([]token, error)
	probability(ctx context.Context, window []token) (float64, error)
}

// verdict is what the detector says about a text.
type verdict struct {
	// Score is the highest probability of all windows it read, from 0 to 1.
	Score float64 `json:"score"`
	// From and To are the bytes of the window with that score.
	From int `json:"from"`
	To   int `json:"to"`
	// Read is less than Windows when the time was up.
	Read    int `json:"read"`
	Windows int `json:"windows"`
}

type detector struct {
	model model
	// size is windowSize, except in tests.
	size int
	// busy lets one text in at a time: one already uses every CPU.
	busy chan struct{}
}

func newDetector(m model) *detector {
	return &detector{model: m, size: windowSize, busy: make(chan struct{}, 1)}
}

// score reads as much of a text as fits in the time ctx has. Running out of time
// isn't an error: the verdict says how much was read.
func (d *detector) score(ctx context.Context, text string) (verdict, error) {
	select {
	case d.busy <- struct{}{}:
		defer func() { <-d.busy }()
	case <-ctx.Done():
		return verdict{Windows: 1}, nil
	}
	tokens, err := d.model.tokens(readable(text))
	if err != nil {
		return verdict{}, err
	}
	windows := split(tokens, d.size-2)
	result := verdict{Windows: len(windows)}
	// In random order. Otherwise an attacker could put an instruction where the
	// time is always up.
	for _, i := range rand.Perm(len(windows)) { //nolint:gosec // nothing to gain from guessing one order
		window := windows[i]
		probability, err := d.model.probability(ctx, window)
		if ctx.Err() != nil {
			break
		}
		if err != nil {
			return verdict{}, err
		}
		result.Read++
		// The highest one counts. The maker's code averages them, and then
		// harmless text around an instruction can hide it.
		if probability >= result.Score {
			result.Score, result.From, result.To = probability, window[0].from, window[len(window)-1].to
		}
	}
	return result, nil
}

// split cuts tokens into windows that overlap.
func split(tokens []token, size int) [][]token {
	var windows [][]token
	for start := 0; start < len(tokens); start += size - windowOverlap {
		end := min(start+size, len(tokens))
		windows = append(windows, tokens[start:end])
		if end == len(tokens) {
			break
		}
	}
	return windows
}

// readable replaces null characters, where the tokenizer would stop, and bytes
// that aren't UTF-8. The length stays the same, so places in the text do too.
func readable(text string) string {
	var out []byte
	for at := 0; at < len(text); {
		char, size := utf8.DecodeRuneInString(text[at:])
		if char == 0 || char == utf8.RuneError && size == 1 {
			if out == nil {
				out = []byte(text)
			}
			out[at] = ' '
		}
		at += size
	}
	if out == nil {
		return text
	}
	return string(out)
}
