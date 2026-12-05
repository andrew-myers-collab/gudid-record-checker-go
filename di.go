package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Agencies lists the three FDA-accredited issuing agencies in report order.
var Agencies = []string{"GS1", "HIBCC", "ICCBBA"}

// mod43Chars gives the HIBCC modulo 43 value of each character by its index.
const mod43Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%"

var (
	hibccDI  = regexp.MustCompile(`^[A-Z][A-Z0-9]{3}[A-Z0-9]{1,18}[0-9]$`)
	iccbbaDI = regexp.MustCompile(`^[A-Z0-9]{16}$`)
)

func isAgency(a string) bool {
	for _, x := range Agencies {
		if a == x {
			return true
		}
	}
	return false
}

// gs1CheckDigit returns the GS1 mod 10 check digit (weights 3,1,3,... from the right).
func gs1CheckDigit(body string) int {
	total := 0
	for i := 0; i < len(body); i++ {
		w := 1
		if (len(body)-1-i)%2 == 0 {
			w = 3
		}
		total += int(body[i]-'0') * w
	}
	return (10 - total%10) % 10
}

// gs1 returns a full GTIN-14 for a 13-digit body (for synthetic data).
func gs1(body13 string) string {
	return fmt.Sprintf("%s%d", body13, gs1CheckDigit(body13))
}

// Each check returns "" for a good DI, else a short message.

func checkGS1(di string) string {
	if !isASCIIDigits(di) {
		return "GS1 DI must contain digits only"
	}
	if len(di) != 14 {
		return fmt.Sprintf("GS1 DI must be 14 digits, found %d", len(di))
	}
	if want := gs1CheckDigit(di[:13]); int(di[13]-'0') != want {
		return fmt.Sprintf("GS1 check digit is %c, expected %d", di[13], want)
	}
	return ""
}

func checkHIBCC(di string) string {
	if n := runeLen(di); n < 6 || n > 23 {
		return fmt.Sprintf("HIBCC DI must be 6 to 23 characters, found %d", n)
	}
	if di[0] < 'A' || di[0] > 'Z' {
		return "HIBCC LIC must start with a letter A-Z"
	}
	if !hibccDI.MatchString(di) {
		return "HIBCC DI must be LIC (4) + PCN (1-18, A-Z/0-9) + unit of measure (1 digit)"
	}
	return ""
}

// hibccMod43 returns the check character for text, or an error for a character outside the set.
func hibccMod43(text string) (byte, error) {
	total := 0
	for _, r := range text {
		v := strings.IndexRune(mod43Chars, r)
		if v < 0 {
			return 0, fmt.Errorf("character %s is not in the HIBCC modulo 43 set", repr(string(r)))
		}
		total += v
	}
	return mod43Chars[total%43], nil
}

// checkHIBCCLabel checks the label form "+...C" where C is the modulo 43 check character.
func checkHIBCCLabel(label string) string {
	r := []rune(label)
	if len(r) < 3 || r[0] != '+' {
		return "HIBCC label form must start with '+' and end with a check character"
	}
	want, err := hibccMod43(string(r[:len(r)-1]))
	if err != nil {
		return err.Error()
	}
	if last := r[len(r)-1]; last != rune(want) {
		return fmt.Sprintf("HIBCC check character is %c, expected %c", last, want)
	}
	return ""
}

func checkICCBBA(di string) string {
	if !iccbbaDI.MatchString(di) {
		return fmt.Sprintf("ICCBBA DI must be exactly 16 characters A-Z/0-9, found %d characters", runeLen(di))
	}
	return ""
}

// checkDI checks a DI against the form of its agency.
func checkDI(agency, di string) string {
	switch agency {
	case "GS1":
		return checkGS1(di)
	case "HIBCC":
		return checkHIBCC(di)
	case "ICCBBA":
		return checkICCBBA(di)
	}
	return fmt.Sprintf("issuing agency %s is not one of %s", repr(agency), strings.Join(Agencies, ", "))
}
