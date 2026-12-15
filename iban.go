package camt

import (
	"fmt"
	"strings"
)

// IBAN holds a validated, normalized ISO 13616 International Bank Account
// Number, replacing PHP Genkgo\Camt\Iban (backed by jschaedl/iban-validation).
//
// Direct fmt formatting and JSON marshaling emit redacted placeholders to avoid
// leaking account numbers into logs. Call String() for the normalized electronic
// IBAN value.
type IBAN struct {
	normalized string
}

// ParseIBAN normalizes and validates an IBAN string. It accepts both electronic
// format and human-readable format with spaces or an optional leading "IBAN"
// prefix, checks the ISO 13616 country code and length, validates ASCII
// alphanumeric BBAN characters, and verifies the ISO 7064 mod-97-10 checksum.
//
// Mirrors PHP Genkgo\Camt\Iban::__construct().
func ParseIBAN(raw string) (IBAN, error) {
	norm, ok := normalizeIBAN(raw)
	if !ok {
		return IBAN{}, newParseError(ErrInvalidIBAN, "IBAN", "format")
	}
	if !validateIBAN(norm) {
		return IBAN{}, newParseError(ErrInvalidIBAN, "IBAN", "checksum")
	}
	return IBAN{normalized: norm}, nil
}

// String returns the normalized electronic-format IBAN (uppercase, no spaces).
// Mirrors PHP Genkgo\Camt\Iban::getIban() and __toString().
func (i IBAN) String() string { return i.normalized }

// CountryCode returns the 2-letter ISO 3166-1 alpha-2 country code.
func (i IBAN) CountryCode() string {
	if len(i.normalized) < 2 {
		return ""
	}
	return i.normalized[:2]
}

// CheckDigits returns the 2-digit ISO 7064 check digits.
func (i IBAN) CheckDigits() string {
	if len(i.normalized) < 4 {
		return ""
	}
	return i.normalized[2:4]
}

// BBAN returns the Basic Bank Account Number portion after the country code and
// check digits.
func (i IBAN) BBAN() string {
	if len(i.normalized) < 4 {
		return ""
	}
	return i.normalized[4:]
}

// Equals normalizes other and reports whether it matches this IBAN.
// Mirrors PHP Genkgo\Camt\Iban::equals().
func (i IBAN) Equals(other string) bool {
	norm, ok := normalizeIBAN(other)
	if !ok {
		return false
	}
	return norm == i.normalized
}

// IsZero reports whether the IBAN is empty.
func (i IBAN) IsZero() bool { return i.normalized == "" }

// Format writes a redacted IBAN for fmt logging.
func (IBAN) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.IBAN{…}"))
}

// MarshalJSON encodes a redacted IBAN placeholder.
func (IBAN) MarshalJSON() ([]byte, error) {
	return redactedJSON()
}

func normalizeIBAN(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 64 {
		return "", false
	}
	upper := strings.ToUpper(trimmed)
	// Strip optional leading "IBAN" prefix followed by whitespace (or colon/space),
	// matching jschaedl/iban-validation human-readable format support.
	if strings.HasPrefix(upper, "IBAN") && len(upper) > 4 {
		rest := upper[4:]
		if rest[0] == ' ' || rest[0] == '\t' || rest[0] == ':' || rest[0] == '-' {
			upper = strings.TrimLeft(rest, " \t:-")
		}
	}

	var b strings.Builder
	b.Grow(len(upper))
	for i := 0; i < len(upper); i++ {
		c := upper[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '-' {
			continue
		}
		if (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') {
			b.WriteByte(c)
			continue
		}
		return "", false
	}
	out := b.String()
	if len(out) < 15 || len(out) > 34 {
		return "", false
	}
	return out, true
}

func validateIBAN(norm string) bool {
	if len(norm) < 15 || len(norm) > 34 {
		return false
	}
	// First two characters: ASCII letters (country code).
	if norm[0] < 'A' || norm[0] > 'Z' || norm[1] < 'A' || norm[1] > 'Z' {
		return false
	}
	// Next two characters: ASCII digits (check digits).
	if norm[2] < '0' || norm[2] > '9' || norm[3] < '0' || norm[3] > '9' {
		return false
	}
	// ISO 13616 country registry length check.
	expectedLen, ok := ibanCountryLengths[norm[:2]]
	if !ok || len(norm) != int(expectedLen) {
		return false
	}
	// ISO 7064 mod-97-10: move first 4 chars to end, replace A=10..Z=35, mod 97 == 1.
	return ibanMod97(norm) == 1
}

// ibanMod97 computes the ISO 7064 mod-97-10 remainder for a normalized ASCII
// uppercase alphanumeric IBAN string.
func ibanMod97(norm string) int {
	rem := 0
	feed := func(s string) {
		for i := 0; i < len(s); i++ {
			c := s[i]
			if c >= '0' && c <= '9' {
				rem = (rem*10 + int(c-'0')) % 97
			} else {
				val := int(c-'A') + 10
				rem = (rem*100 + val) % 97
			}
		}
	}
	feed(norm[4:])
	feed(norm[:4])
	return rem
}

// ISO 13616 IBAN Registry country lengths (official SWIFT IBAN Registry plus
// countries supported by jschaedl/iban-validation).
var ibanCountryLengths = map[string]uint8{
	"AD": 24, "AE": 23, "AL": 28, "AT": 20, "AZ": 28, "BA": 20, "BE": 16, "BG": 22,
	"BH": 22, "BI": 27, "BR": 29, "BY": 28, "CH": 21, "CR": 22, "CY": 28, "CZ": 24,
	"DE": 22, "DJ": 27, "DK": 18, "DO": 28, "EE": 20, "EG": 29, "ES": 24, "FI": 18,
	"FK": 18, "FO": 18, "FR": 27, "GB": 22, "GE": 22, "GI": 23, "GL": 18, "GR": 27,
	"GT": 28, "HN": 28, "HR": 21, "HU": 28, "IE": 22, "IL": 23, "IQ": 23, "IS": 26,
	"IT": 27, "JO": 30, "KW": 30, "KZ": 20, "LB": 28, "LC": 32, "LI": 21, "LT": 20,
	"LU": 20, "LV": 21, "LY": 25, "MC": 27, "MD": 24, "ME": 22, "MK": 19, "MN": 20,
	"MR": 27, "MT": 31, "MU": 30, "NI": 28, "NL": 18, "NO": 15, "OM": 23, "PK": 24,
	"PL": 28, "PS": 29, "PT": 25, "QA": 29, "RO": 24, "RS": 22, "RU": 33, "SA": 24,
	"SC": 31, "SD": 18, "SE": 24, "SI": 19, "SK": 24, "SM": 27, "SO": 23, "ST": 25,
	"SV": 28, "TL": 23, "TN": 24, "TR": 26, "UA": 29, "VA": 22, "VG": 24, "XK": 20,
	"YE": 30,
}
