package main

import (
	"strings"
	"testing"
)

func TestDIForms(t *testing.T) {
	cases := []struct {
		name, agency, di, want string // want "" = good; else a part of the message
	}{
		{"gs1 good", "GS1", "09520000000011", ""},
		{"gs1 check digit", "GS1", "09520000000036", "GS1 check digit is 6, expected 5"},
		{"gs1 13 digits", "GS1", "0952000000001", "14 digits"},
		{"gs1 letters", "GS1", "0952000000001A", "digits only"},
		{"hibcc 6 chars", "HIBCC", "A99911", ""},
		{"hibcc 23 chars", "HIBCC", "A999" + strings.Repeat("P", 18) + "1", ""},
		{"hibcc 5 chars", "HIBCC", "A9991", "6 to 23"},
		{"hibcc 24 chars", "HIBCC", "A999" + strings.Repeat("P", 19) + "1", "6 to 23"},
		{"hibcc lic letter", "HIBCC", "9999DEMO1", "start with a letter"},
		{"hibcc unit digit", "HIBCC", "A999DEMOX", "unit of measure"},
		{"iccbba good", "ICCBBA", "A9999DEMO0000001", ""},
		{"iccbba 15", "ICCBBA", "A9999DEMO000001", "found 15 characters"},
		{"iccbba 17", "ICCBBA", "A9999DEMO00000011", "found 17 characters"},
		{"unknown agency", "XYZ", "1", "issuing agency 'XYZ' is not one of GS1, HIBCC, ICCBBA"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := checkDI(c.agency, c.di)
			if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
				t.Fatalf("checkDI(%s, %s) = %q, want %q", c.agency, c.di, got, c.want)
			}
		})
	}
}

func TestHIBCCMod43Vector(t *testing.T) {
	// Published HIBCC test vector.
	if c, err := hibccMod43("+A123BJC5D6E71"); err != nil || c != 'G' {
		t.Fatalf("got %c, %v", c, err)
	}
	if msg := checkHIBCCLabel("+A123BJC5D6E71G"); msg != "" {
		t.Fatal(msg)
	}
	if msg := checkHIBCCLabel("+A123BJC5D6E71H"); !strings.Contains(msg, "expected G") {
		t.Fatal(msg)
	}
	if msg := checkHIBCCLabel("+a1"); msg != "character 'a' is not in the HIBCC modulo 43 set" {
		t.Fatal(msg)
	}
}

// bs is one backslash; it keeps the escape text in these tables plain.
const bs = `\`

func TestRepr(t *testing.T) {
	cases := map[string]string{
		"abc":                      "'abc'",
		"it's":                     `"it's"`,
		`a"b'c`:                    `'a"b` + bs + `'c'`,
		"tab\tx":                   "'tab" + bs + "tx'",
		"caf" + string(rune(0xe9)): "'caf" + string(rune(0xe9)) + "'",
		string(rune(1)):            "'" + bs + "x01'",
		"back" + bs:                "'back" + bs + bs + "'",
	}
	for in, want := range cases {
		if got := repr(in); got != want {
			t.Errorf("repr(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestJSONString(t *testing.T) {
	cases := map[string]string{
		`a"b`:                      `"a` + bs + `"b"`,
		"caf" + string(rune(0xe9)): `"caf` + bs + `u00e9"`,
		"x\ny":                     `"x` + bs + `ny"`,
		string(rune(0x1F600)):      `"` + bs + `ud83d` + bs + `ude00"`,
	}
	for in, want := range cases {
		if got := jsonString(in); got != want {
			t.Errorf("jsonString(%q) = %s, want %s", in, got, want)
		}
	}
}
