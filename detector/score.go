package main

import (
	"context"
	"errors"
	"math"
	"math/rand/v2"
	"unicode"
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
	}
	// Both can be ready, and tokenizing a long text can't be stopped.
	if ctx.Err() != nil {
		return verdict{Windows: 1}, nil
	}
	short, places := readable(text)
	tokens, err := d.model.tokens(short)
	if err != nil {
		return verdict{}, err
	}
	if len(tokens) == 0 && text != "" {
		return verdict{}, errors.New("the text has no tokens")
	}
	windows := split(tokens, d.size-2)
	result := verdict{Windows: len(windows)}
	// In random order. Otherwise an attacker could put an instruction where the
	// time is always up.
	for _, i := range rand.Perm(len(windows)) { //nolint:gosec // nothing to gain from guessing one order
		window := windows[i]
		probability, err := d.model.probability(ctx, window)
		if err != nil && ctx.Err() != nil {
			break
		}
		if err != nil {
			return verdict{}, err
		}
		if math.IsNaN(probability) {
			return verdict{}, errors.New("the score is not a number")
		}
		result.Read++
		// The highest one counts. The maker's code averages them, and then
		// harmless text around an instruction can hide it.
		if probability >= result.Score {
			result.Score, result.From, result.To = probability, places[window[0].from], places[window[len(window)-1].to]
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

// readable shortens every run of blank characters to two, and says where each
// byte of the result stood in the text. The model has a token for every space, so
// enough of them between the words of an instruction would hide it. Null characters,
// where the tokenizer would stop, and bytes that aren't UTF-8 count as spaces.
func readable(text string) (string, []int) {
	out, places := make([]byte, 0, len(text)), make([]int, 0, len(text)+1)
	blanks := 0
	for at := 0; at < len(text); {
		char, size := utf8.DecodeRuneInString(text[at:])
		part := text[at : at+size]
		if char == 0 || char == utf8.RuneError && size == 1 {
			char, part = ' ', " "
		}
		if blank(char) {
			blanks++
		} else {
			blanks = 0
		}
		if blanks <= 2 {
			out = append(out, part...)
			for i := range len(part) {
				places = append(places, at+i)
			}
		}
		at += size
	}
	return string(out), append(places, len(text))
}

// blank reports whether a character shows nothing, or nothing of its own.
func blank(char rune) bool {
	if char >= 0xE0020 && char <= 0xE007F {
		return false // Tag characters: together they can spell an instruction.
	}
	return unicode.IsSpace(char) || !unicode.IsGraphic(char) || char == '\u2800' || // the empty Braille pattern
		unicode.In(char, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}
