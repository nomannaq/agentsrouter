package relay

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func TestKeyScrubberWithEmptySecret(t *testing.T) {
	const body = "provider response"
	if got := keyScrubber(nil).header(body); got != body {
		t.Fatalf("scrubbed body = %q, want %q", got, body)
	}
}

func TestKeyScrubber(t *testing.T) {
	scrub := keyScrubber([]byte("j+/"))
	for _, tc := range []struct {
		name, input, want string
	}{
		{"raw", "before j+/ after", "before [REDACTED] after"},
		{"uppercase percent", "%6A%2B%2F", "[REDACTED]"},
		{"lowercase percent", "%6a%2b%2f", "[REDACTED]"},
		{"uppercase unicode escape", `\u006A\u002B\u002F`, "[REDACTED]"},
		{"lowercase unicode escape", `\u006a\u002b\u002f`, "[REDACTED]"},
		{"escaped slash", `j+\/`, "[REDACTED]"},
		{"mixed", `j%2b\u002F`, "[REDACTED]"},
		{"two at boundaries", `j+/ between %6a+\/`, "[REDACTED] between [REDACTED]"},
		{"near miss", `j%2c\/`, `j%2c\/`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := scrub.header(tc.input); got != tc.want {
				t.Errorf("scrubbed = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestKeyScrubberPreservesSupportedKeyCharacters(t *testing.T) {
	scrub := keyScrubber([]byte(`"\é😀`))
	for _, input := range []string{
		`"\é😀`,
		`\"\\é😀`,
		`%22%5c%c3%A9%F0%9f%98%80`,
		`\u0022\u005C\u00e9\uD83D\uDe00`,
	} {
		if got := scrub.header(input); got != redactedKey {
			t.Errorf("scrubbed %q = %q, want %q", input, got, redactedKey)
		}
	}
}

func regexpScrubber(secret []byte) *regexp.Regexp {
	if len(secret) == 0 {
		return regexp.MustCompile(`\b\B`)
	}

	var pattern strings.Builder
	// Printable ASCII keys without spaces match byte for byte. The validators
	// also accept UTF-8, so keep each non-ASCII rune together for raw and JSON
	// matches and percent-encode all of its UTF-8 bytes.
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

func TestScrubberMatchesRegexp(t *testing.T) {
	for _, tc := range scrubCases() {
		t.Run(tc.name, func(t *testing.T) {
			checkScrubber(t, tc.secret, tc.body)
		})
	}
}

type scrubCase struct{ name, secret, body string }

func scrubCases() []scrubCase {
	return []scrubCase{
		{"empty key", "", "body"},
		{"mixed", "j+/é😀", `x j%2b\/%C3%a9\uD83d\uDe00 y`},
		{"adjacent and overlapping", "aaa", `aaaaaaa%61\u0061a`},
		{"partial prefixes", "aé", `%61%c3aé\u0061\u00E`},
		{"percent prefers raw", "%2", "before %252%252 after"},
		{"percent needs encoded", "%2x", "before %252x after"},
		{"ambiguous after a miss", "%2x", "%25%252x|%252x"},
		{"backslash prefers raw", "\\u", `\u005cu`},
		{"backslash needs encoded", "\\ux", `\u005Cux`},
		{"escaped and raw quotes", "\"/\\", `\"\/\\%22\u002f%5C`},
		{"astral", "😀", `😀%f0%9F%98%80\uD83d\uDE00\uD83D😀`},
		{"invalid UTF-8", "\xffx", "é\xffx�x%ef%bf%bdx"},
		{"valid UTF-8 after miss", "�x", "�\xc3\xa9x\x80x"},
	}
}

func checkScrubber(t *testing.T, secret, body string) {
	t.Helper()
	scrub := keyScrubber([]byte(secret))
	want := regexpScrubber([]byte(secret)).ReplaceAllString(body, redactedKey)
	if got := scrub.header(body); got != want {
		t.Errorf("header = %q, want %q for key %q and input %q", got, want, secret, body)
	}
	if got := string(scrub.body([]byte(body))); got != want {
		t.Errorf("body = %q, want %q for key %q and input %q", got, want, secret, body)
	}
}

func FuzzScrubber(f *testing.F) {
	for _, tc := range scrubCases() {
		f.Add(tc.secret, tc.body)
	}
	f.Fuzz(func(t *testing.T, secret, body string) {
		if len(secret) > 256 || len(body) > 64<<10 {
			t.Skip()
		}
		checkScrubber(t, secret, body)
	})
}

func TestScrubberRepeatedPercent(t *testing.T) {
	// Keys with % use the regexp, which is linear (RE2) but slower per byte.
	input := []byte(strings.Repeat("%25", (64<<10)/3))
	scrub := keyScrubber([]byte(strings.Repeat("%", 64)))
	start := time.Now()
	got := scrub.body(input)
	if elapsed := time.Since(start); elapsed >= time.Second {
		t.Errorf("scrubbing repeated percent encodings took %s", elapsed)
	}
	if len(got) >= len(input) || !strings.HasPrefix(string(got), redactedKey) {
		t.Fatal("repeated percent encodings were not scrubbed")
	}
}

func BenchmarkKeyScrubber(b *testing.B) {
	const payload = "{\"results\":[{\"text\":\"Some search results from the provider.\"}]}"
	for _, tc := range []struct {
		name string
		size int
	}{{"3KB", 3 << 10}, {"1MiB", 1 << 20}, {"10MiB", 10 << 20}} {
		b.Run(tc.name, func(b *testing.B) {
			input := []byte(strings.Repeat(payload, tc.size/len(payload)+1)[:tc.size])
			key := []byte("synthetic+/=&<abcdef0123456789")
			copy(input[len(input)/2:], key)
			b.SetBytes(int64(tc.size))
			b.ReportAllocs()
			for b.Loop() {
				_ = keyScrubber(key).body(input)
			}
		})
	}
}

// Two secrets that overlap are removed as one span: the old single scan kept
// the end of the second one.
func TestScrubbersRemoveOverlappingSecrets(t *testing.T) {
	all := scrubbers{keyScrubber([]byte("abcdefgh")), keyScrubber([]byte("efghijkl"))}
	for input, want := range map[string]string{
		"xxabcdefghijklyy":   "xx[REDACTED]yy",
		"xxefghijklabcdefgh": "xx[REDACTED][REDACTED]",
		"abcdefgh efghijkl":  "[REDACTED] [REDACTED]",
		"nothing here":       "nothing here",
	} {
		if got := all.header(input); got != want {
			t.Errorf("header(%q) = %q, want %q", input, got, want)
		}
	}
}
