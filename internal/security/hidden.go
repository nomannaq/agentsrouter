package security

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const ruleHidden = "hidden-text"

// Tag characters are invisible copies of ASCII. Nothing uses them except the
// three flags below, but a model can read a message written in them.
const (
	tagFirst = 0xE0000
	tagLast  = 0xE007F
)

// tagFlags are England, Scotland and Wales: a black flag, then a region in tags.
var tagFlags = []string{tagFlag("gbeng"), tagFlag("gbsct"), tagFlag("gbwls")}

func tagFlag(region string) string {
	var flag strings.Builder
	flag.WriteRune(0x1F3F4)
	for _, char := range region {
		flag.WriteRune(tagFirst + char)
	}
	flag.WriteRune(tagLast)
	return flag.String()
}

// visible returns what a rule should read for a character: itself, the letter
// a tag character spells, or nothing for one that people can't see.
func visible(char rune) (rune, bool) {
	switch {
	case char > tagFirst+0x1F && char < tagLast:
		return char - tagFirst, true
	case char < 0x20 && char != '\t' && char != '\n' && char != '\r' && char != '\f',
		char == 0x7F,
		char == 0x115F, char == 0x1160, char == 0x3164, char == 0xFFA0, // Hangul fillers
		char == 0x00AD,                   // soft hyphen
		char == 0x034F,                   // combining grapheme joiner
		char == 0x061C,                   // Arabic letter mark
		char == 0x180E,                   // Mongolian vowel separator
		char >= 0x200B && char <= 0x200F, // zero width, direction marks
		char >= 0x202A && char <= 0x202E, // direction overrides
		char >= 0x2060 && char <= 0x206F, // word joiner, direction isolates
		char >= 0xFE00 && char <= 0xFE0F, // variation selectors
		char == 0xFEFF,                   // byte order mark
		char >= tagFirst && char <= 0xE0FFF:
		return 0, false
	default:
		return char, true
	}
}

// unseen are the characters that visible lets through though people can't see
// them. The detector takes them for blanks.
func unseen(char rune) bool {
	return char >= utf8.RuneSelf && unicode.In(char, unicode.Cc, unicode.Cf, unicode.Variation_Selector, unicode.Other_Default_Ignorable_Code_Point)
}

// readChar returns the first character of a text and how many bytes it takes.
// One written as an escape in JSON, source code, HTML or an address counts as
// the character it stands for, so that a rule reads "\u0067hp_" and
// "token%3Dghp_" as an agent would.
func readChar(text string) (char rune, size int, escaped bool) {
	switch {
	case text[0] == '\\' && len(text) > 1:
		if at := strings.IndexByte(`nrt"'/`, text[1]); at >= 0 {
			return rune("\n\r\t\"'/"[at]), 2, true
		}
		if text[1] == 'u' && len(text) >= 6 {
			char, escaped = parseChar(text[2:6], 16)
			size = 6
		}
	case text[0] == '%' && len(text) >= 3:
		char, escaped = parseChar(text[1:3], 16)
		escaped = escaped && char < utf8.RuneSelf // else a byte of a longer character
		size = 3
	case strings.HasPrefix(text, "&#"):
		number, _, ended := strings.Cut(text[2:min(len(text), 12)], ";")
		size = len("&#;") + len(number)
		base := 10
		if strings.HasPrefix(number, "x") || strings.HasPrefix(number, "X") {
			number, base = number[1:], 16
		}
		char, escaped = parseChar(number, base)
		escaped = escaped && ended
	}
	if escaped {
		return char, size, true
	}
	char, size = utf8.DecodeRuneInString(text)
	return char, size, false
}

func parseChar(digits string, base int) (rune, bool) {
	n, err := strconv.ParseUint(digits, base, 31)
	return rune(n), err == nil && utf8.ValidRune(rune(n)) //nolint:gosec // at most 31 bits
}

// withoutHidden removes what nobody should send: null characters, tag characters
// outside a flag, and all but the first of several variation selectors, which
// can spell a message too. The other invisible characters stay, because emoji
// and languages such as Persian need them.
func withoutHidden(text string) string {
	if !strings.ContainsFunc(text, func(char rune) bool { return char == 0 || isTag(char) || isSelector(char) }) {
		return text
	}
	var out strings.Builder
	afterSelector := false
	for at := 0; at < len(text); {
		if flag := flagAt(text[at:]); flag != "" {
			out.WriteString(flag)
			at += len(flag)
			afterSelector = false
			continue
		}
		char, size := utf8.DecodeRuneInString(text[at:])
		switch {
		case char != 0 && !isTag(char) && (!isSelector(char) || !afterSelector):
			out.WriteString(text[at : at+size])
			afterSelector = isSelector(char)
		case endsInvalid(text[:at]):
			// The bytes of one character can stand around a null. Without a mark
			// in between they would join, and what they spell would be back.
			out.WriteRune(utf8.RuneError)
			afterSelector = false
		}
		at += size
	}
	return out.String()
}

func isTag(char rune) bool { return char >= tagFirst && char <= tagLast }

func isSelector(char rune) bool {
	return char >= 0xFE00 && char <= 0xFE0F || char >= 0xE0100 && char <= 0xE01EF
}

func endsInvalid(text string) bool {
	char, size := utf8.DecodeLastRuneInString(text)
	return char == utf8.RuneError && size == 1
}

func flagAt(text string) string {
	for _, flag := range tagFlags {
		if strings.HasPrefix(text, flag) {
			return flag
		}
	}
	return ""
}
