package main

import (
	"fmt"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The original is in Python. These helpers give the same text results as the
// Python string functions that the rules and messages use.

// isPySpace reports the characters that Python str.strip and str.isspace treat as space.
func isPySpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

// strip removes outer white space like Python str.strip().
func strip(s string) string {
	return strings.TrimFunc(s, isPySpace)
}

// runeLen counts characters (code points), like Python len() on a str.
func runeLen(s string) int {
	return utf8.RuneCountInString(s)
}

// isASCIIDigits reports a non-empty string of 0-9 only.
func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isDecimal reports a non-empty string of Unicode decimal digits (category Nd).
func isDecimal(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.Is(unicode.Nd, r) {
			return false
		}
	}
	return true
}

// bigInt reads a string of ASCII digits of any length. ok is false for other text.
func bigInt(s string) (*big.Int, bool) {
	if !isASCIIDigits(s) {
		return nil, false
	}
	n, ok := new(big.Int).SetString(s, 10)
	return n, ok
}

// intAtLeast reports an ASCII digit string with a value >= low.
func intAtLeast(s string, low int64) bool {
	n, ok := bigInt(s)
	return ok && n.Cmp(big.NewInt(low)) >= 0
}

// repr quotes a string like Python repr(): single quotes unless the text has a
// single quote and no double quote, with backslash escapes for control characters.
func repr(s string) string {
	quote := byte('\'')
	if strings.Contains(s, "'") && !strings.Contains(s, "\"") {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case r == rune(quote):
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case unicode.IsPrint(r):
			b.WriteRune(r)
		case r < 0x100:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x10000:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			fmt.Fprintf(&b, `\U%08x`, r)
		}
	}
	b.WriteByte(quote)
	return b.String()
}
