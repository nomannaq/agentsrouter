package security

import (
	"strings"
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
	case char == 0,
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

// withoutHidden removes what nobody should send: null characters, and tag
// characters outside a flag. The other invisible characters stay, because emoji
// and languages such as Persian need them.
func withoutHidden(text string) string {
	if !strings.ContainsFunc(text, func(char rune) bool { return char == 0 || isTag(char) }) {
		return text
	}
	var out strings.Builder
	for at := 0; at < len(text); {
		if flag := flagAt(text[at:]); flag != "" {
			out.WriteString(flag)
			at += len(flag)
			continue
		}
		char, size := utf8.DecodeRuneInString(text[at:])
		switch {
		case char != 0 && !isTag(char):
			out.WriteString(text[at : at+size])
		case endsInvalid(text[:at]):
			// The bytes of one character can stand around a null. Without a mark
			// in between they would join, and what they spell would be back.
			out.WriteRune(utf8.RuneError)
		}
		at += size
	}
	return out.String()
}

func isTag(char rune) bool { return char >= tagFirst && char <= tagLast }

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
