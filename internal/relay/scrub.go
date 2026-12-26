package relay

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const redactedKey = "[REDACTED]"

// scrubber replaces a provider key in a response, raw and in the forms a
// response can carry it in. For each rune of the key, a match accepts the raw
// rune, its UTF-8 bytes as %XX, its UTF-16 units as \uXXXX (hex digits in
// either case), and for / " \ a backslash escape.
//
// The fast path scans once, without backtracking. That is exact for keys
// without '%', '\' or invalid UTF-8: a rune's forms then start with different
// bytes (the raw rune's first byte, '%', "\u", or '\' followed by / or "), so
// at most one form can match at any position, and matching never needs to
// back up. Other keys use the regexp, which backtracks.
type scrubber struct {
	forms [][]keyForm // per key rune
	start [256]bool   // bytes that can start a match
	slow  *regexp.Regexp
}

type keyForm struct {
	text string
	hex  bool // input hex digits match in either case
}

func keyScrubber(secret []byte) *scrubber {
	s := &scrubber{}
	if len(secret) == 0 {
		return s
	}
	if !utf8.Valid(secret) || bytes.ContainsAny(secret, "%\\\uFFFD") {
		s.slow = keyRegexp(secret)
		return s
	}
	for _, char := range string(secret) {
		raw := string(char)
		var percent, unicode strings.Builder
		for i := range len(raw) {
			fmt.Fprintf(&percent, "%%%02x", raw[i])
		}
		for _, unit := range utf16.Encode([]rune{char}) {
			fmt.Fprintf(&unicode, `\u%04x`, unit)
		}
		forms := []keyForm{{text: raw}, {text: percent.String(), hex: true}, {text: unicode.String(), hex: true}}
		if char == '/' || char == '"' {
			forms = append(forms, keyForm{text: `\` + raw})
		}
		s.forms = append(s.forms, forms)
	}
	s.start[s.forms[0][0].text[0]] = true
	s.start['%'] = true
	s.start['\\'] = true
	return s
}

// requestScrubber removes the stored key and, for HTTP Basic, the forms a
// provider may echo on their own: the password, and the base64 credentials.
// The username alone is not secret (Twilio echoes the Account SID).
func requestScrubber(req *http.Request, secret []byte) scrubbers {
	all := scrubbers{keyScrubber(secret)}
	username, password, ok := req.BasicAuth()
	if !ok {
		return all
	}
	pair := []byte(username + ":" + password)
	defer clear(pair)
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding} {
		all = append(all, keyScrubber([]byte(enc.EncodeToString(pair))))
	}
	// A password under 8 bytes could match ordinary words in the response.
	// It is still removed as part of the stored key and the base64 credentials.
	if username != "" && len(password) >= 8 {
		all = append(all, keyScrubber([]byte(password)))
	}
	return all
}

// scrubbers removes several secrets. Each finds its matches in the original
// input, and the union of them all is replaced, so where two overlap no part
// of either survives.
type scrubbers []*scrubber

func (all scrubbers) body(input []byte) []byte {
	var spans [][2]int
	for _, s := range all {
		spans = append(spans, s.spans(input)...)
	}
	if len(spans) == 0 {
		return input
	}
	slices.SortFunc(spans, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	out := make([]byte, 0, len(input))
	copied := 0
	for i := 0; i < len(spans); {
		start, end := spans[i][0], spans[i][1]
		for i++; i < len(spans) && spans[i][0] < end; i++ {
			end = max(end, spans[i][1])
		}
		out = append(append(out, input[copied:start]...), redactedKey...)
		copied = end
	}
	return append(out, input[copied:]...)
}

func (all scrubbers) header(input string) string {
	return string(all.body([]byte(input)))
}

func (s *scrubber) body(input []byte) []byte {
	return scrubbers{s}.body(input)
}

func (s *scrubber) header(input string) string {
	return scrubbers{s}.header(input)
}

// spans returns where the key matches in input: left to right, not overlapping.
func (s *scrubber) spans(input []byte) [][2]int {
	var spans [][2]int
	if s.slow != nil {
		for _, match := range s.slow.FindAllIndex(input, -1) {
			spans = append(spans, [2]int{match[0], match[1]})
		}
		return spans
	}
	if s.forms == nil {
		return nil
	}
	for pos := 0; pos < len(input); pos++ {
		if !s.start[input[pos]] {
			continue
		}
		end := s.matchAt(input, pos)
		if end < 0 {
			continue
		}
		spans = append(spans, [2]int{pos, end})
		pos = end - 1
	}
	return spans
}

// matchAt returns where a match starting at pos ends, or -1.
func (s *scrubber) matchAt(input []byte, pos int) int {
	for _, forms := range s.forms {
		width := 0
		for _, form := range forms {
			if hasForm(input[pos:], form) {
				width = len(form.text)
				break
			}
		}
		if width == 0 {
			return -1
		}
		pos += width
	}
	return pos
}

// hasForm reports whether input starts with form. Encoded forms hold
// lower-case hex, so an input letter A-F also matches its lower case.
func hasForm(input []byte, form keyForm) bool {
	if len(input) < len(form.text) {
		return false
	}
	for i := range len(form.text) {
		b := input[i]
		if form.hex && b >= 'A' && b <= 'F' {
			b += 'a' - 'A'
		}
		if b != form.text[i] {
			return false
		}
	}
	return true
}

// keyRegexp matches the same forms as scrubber, with backtracking, for keys
// the fast path can't handle.
func keyRegexp(secret []byte) *regexp.Regexp {
	var pattern strings.Builder
	for _, char := range string(secret) {
		raw := string(char)
		pattern.WriteString("(?:")
		pattern.WriteString(regexp.QuoteMeta(raw))
		pattern.WriteByte('|')
		for i := range len(raw) {
			fmt.Fprintf(&pattern, "%%(?i:%02x)", raw[i])
		}
		pattern.WriteByte('|')
		for _, unit := range utf16.Encode([]rune{char}) {
			fmt.Fprintf(&pattern, `\\u(?i:%04x)`, unit)
		}
		switch char {
		case '/', '"', '\\':
			pattern.WriteString(`|\\`)
			pattern.WriteString(regexp.QuoteMeta(raw))
		}
		pattern.WriteByte(')')
	}
	return regexp.MustCompile(pattern.String())
}

func responseHeaders(headers http.Header, scrub scrubbers) http.Header {
	drop := map[string]bool{
		"connection": true, "keep-alive": true, "proxy-authenticate": true,
		"proxy-authorization": true, "proxy-connection": true, "te": true,
		"trailer": true, "transfer-encoding": true, "upgrade": true,
		"content-length": true, "set-cookie": true,
	}
	for name, values := range headers {
		if !strings.EqualFold(name, "Connection") {
			continue
		}
		for _, value := range values {
			for token := range strings.SplitSeq(value, ",") {
				drop[strings.ToLower(strings.TrimSpace(token))] = true
			}
		}
	}

	filtered := make(http.Header, len(headers))
	for name, values := range headers {
		lower := strings.ToLower(name)
		if drop[lower] || strings.HasPrefix(lower, "x-ar-") {
			continue
		}
		for _, value := range values {
			filtered.Add(name, scrub.header(value))
		}
	}
	return filtered
}

// dropChecksums removes the headers that describe the exact bytes of a body, for
// one that we changed. responseHeaders already dropped Content-Length, which the
// server sets again, and the transport Content-Encoding when it decompressed.
func dropChecksums(header http.Header) {
	for _, name := range []string{"ETag", "Digest", "Content-Digest", "Repr-Digest", "Content-MD5"} {
		header.Del(name)
	}
}
