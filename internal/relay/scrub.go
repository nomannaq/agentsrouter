package relay

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf16"
)

const redactedKey = "[REDACTED]"

func keyScrubber(secret []byte) *regexp.Regexp {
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

func responseHeaders(headers http.Header, scrub *regexp.Regexp) http.Header {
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
			filtered.Add(name, scrub.ReplaceAllString(value, redactedKey))
		}
	}
	return filtered
}
