package security

import (
	"bytes"
	"cmp"
	"encoding/json/jsontext"
	"errors"
	"io"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

const maxPlace = 200

// piece is one string of a result: a JSON string or object name, or the whole
// of a text. from and to are where it stands in the body, with its quotes.
type piece struct {
	from, to int
	text     string
}

// document is the text of a result, in two forms: the pieces as they are, and
// all of them together as the rules read it, without hidden characters.
type document struct {
	body   []byte
	json   bool
	pieces []piece
	// complete is false when the text was longer than the limit.
	complete bool

	visible string
	runs    []run
}

// run ties a stretch of the visible text to where it comes from.
type run struct {
	at, size int // in the visible text
	piece    int
	from, to int // in the piece. Longer than size for a character that spelled another.
}

// match is something found in one piece, and what to put there instead. For
// hidden text it only names the piece: without removes that from each it changes.
type match struct {
	piece, from, to int
	rule            string
	confidence      Confidence
	remove          bool
	replacement     string
}

func readText(body []byte, limit int) document {
	w := &writer{limit: limit}
	text := string(body)
	w.add(0, text)
	return document{
		body: body, pieces: []piece{{0, len(body), text}}, complete: !w.full,
		visible: w.text.String(), runs: w.runs,
	}
}

// readJSON reads one or more JSON values, up to the limit. Values follow their
// name, as in "password: abc", because some rules need to see both.
func readJSON(body []byte, limit int) (document, error) {
	doc := document{body: body, json: true}
	w := &writer{limit: limit}
	dec := newDecoder(body)
	name := ""
	for !w.full && len(doc.pieces) < maxParts {
		raw, isName, err := nextString(dec)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return document{}, err
		}
		end := int(dec.InputOffset())
		// The error only says that invalid UTF-8 was replaced.
		unquoted, _ := jsontext.AppendUnquote(nil, raw)
		text := string(unquoted)
		if name != "" {
			w.label(name)
		}
		w.add(len(doc.pieces), text)
		w.text.WriteByte('\n')
		doc.pieces = append(doc.pieces, piece{end - len(raw), end, text})
		name = ""
		if isName {
			name = text
		}
	}
	doc.complete = !w.full && len(doc.pieces) < maxParts
	doc.visible, doc.runs = w.text.String(), w.runs
	return doc, nil
}

// newDecoder accepts what providers send in practice: repeated names, invalid
// UTF-8, and several values after each other.
func newDecoder(body []byte) *jsontext.Decoder {
	return jsontext.NewDecoder(bytes.NewReader(body), jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
}

// nextString returns the next string as written, or nil for a value of another
// kind, which ends the name before it.
func nextString(dec *jsontext.Decoder) (raw jsontext.Value, isName bool, err error) {
	for {
		if dec.PeekKind() != '"' {
			if _, err := dec.ReadToken(); err != nil {
				return nil, false, err
			}
			continue
		}
		raw, err := dec.ReadValue()
		if err != nil {
			return nil, false, err
		}
		kind, length := dec.StackIndex(dec.StackDepth())
		return raw, kind == '{' && length%2 == 1, nil
	}
}

// writer builds the visible text.
type writer struct {
	text  strings.Builder
	runs  []run
	limit int
	full  bool
}

func (w *writer) label(name string) {
	for _, char := range name {
		if shown, ok := visible(char); ok && w.text.Len() < w.limit {
			w.text.WriteRune(shown)
		}
	}
	w.text.WriteString(": ")
}

func (w *writer) add(piece int, text string) {
	for at := 0; at < len(text); {
		char, size := utf8.DecodeRuneInString(text[at:])
		shown, ok := visible(char)
		if !ok {
			at += size
			continue
		}
		if w.text.Len() >= w.limit || len(w.runs) >= maxParts {
			w.full = true
			return
		}
		start := w.text.Len()
		if shown == char {
			w.text.WriteString(text[at : at+size]) // as it is, also when it isn't valid UTF-8
		} else {
			w.text.WriteRune(shown)
		}
		w.extend(run{at: start, size: w.text.Len() - start, piece: piece, from: at, to: at + size})
		at += size
	}
}

// extend adds a run, or lengthens the last one when nothing hidden is between.
func (w *writer) extend(next run) {
	if n := len(w.runs) - 1; n >= 0 {
		last := &w.runs[n]
		plain := last.size == last.to-last.from && next.size == next.to-next.from
		if plain && last.piece == next.piece && last.to == next.from && last.at+last.size == next.at {
			last.size += next.size
			last.to = next.to
			return
		}
	}
	w.runs = append(w.runs, next)
}

// locate returns where the visible text from start to end comes from, once for
// each piece it covers. Hidden characters in between belong to it.
func (d document) locate(start, end int) []match {
	var found []match
	first := sort.Search(len(d.runs), func(i int) bool { return d.runs[i].at+d.runs[i].size > start })
	for _, r := range d.runs[first:] {
		if r.at >= end {
			break
		}
		from, to := r.from, r.to
		if r.size == r.to-r.from {
			from += max(0, start-r.at)
			to -= max(0, r.at+r.size-end)
		}
		if n := len(found) - 1; n >= 0 && found[n].piece == r.piece {
			found[n].to = to
			continue
		}
		found = append(found, match{piece: r.piece, from: from, to: to})
	}
	return found
}

// without returns the body with every removable match replaced. Everything
// around the changed strings stays byte for byte the same.
func (d document) without(matches []match) ([]byte, bool) {
	matches = slices.DeleteFunc(slices.Clone(matches), func(m match) bool { return !m.remove })
	if len(matches) == 0 {
		return d.body, false
	}
	slices.SortStableFunc(matches, func(a, b match) int {
		return cmp.Or(cmp.Compare(a.piece, b.piece), cmp.Compare(a.from, b.from), cmp.Compare(b.to, a.to))
	})

	out := make([]byte, 0, len(d.body))
	copied := 0
	for i := 0; i < len(matches); {
		p := d.pieces[matches[i].piece]
		var text strings.Builder
		at := 0
		for current := matches[i].piece; i < len(matches) && matches[i].piece == current; i++ {
			m := matches[i]
			// Where two overlap, no part of either stays.
			if m.from >= at {
				text.WriteString(p.text[at:m.from])
				text.WriteString(m.replacement)
			}
			at = max(at, m.to)
		}
		text.WriteString(p.text[at:])

		clean := withoutHidden(text.String())
		out = append(out, d.body[copied:p.from]...)
		if d.json {
			// The error only says that invalid UTF-8 was replaced.
			out, _ = jsontext.AppendQuote(out, clean)
		} else {
			out = append(out, clean...)
		}
		copied = p.to
	}
	return append(out, d.body[copied:]...), true
}

// places returns the JSON Pointers of some pieces. It reads the body that goes
// out, so a secret used as an object name isn't in them.
func places(body []byte, wanted map[int]bool) map[int]string {
	found := make(map[int]string, len(wanted))
	dec := newDecoder(body)
	for i := 0; len(found) < len(wanted); i++ {
		if _, _, err := nextString(dec); err != nil {
			break
		}
		if wanted[i] {
			place := string(dec.StackPointer())
			if len(place) > maxPlace {
				place = strings.ToValidUTF8(place[:maxPlace], "")
			}
			found[i] = place
		}
	}
	return found
}
