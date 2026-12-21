package relay

import "testing"

func TestKeyScrubberWithEmptySecret(t *testing.T) {
	const body = "provider response"
	if got := keyScrubber(nil).ReplaceAllString(body, redactedKey); got != body {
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
			if got := scrub.ReplaceAllString(tc.input, redactedKey); got != tc.want {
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
		if got := scrub.ReplaceAllString(input, redactedKey); got != redactedKey {
			t.Errorf("scrubbed %q = %q, want %q", input, got, redactedKey)
		}
	}
}
