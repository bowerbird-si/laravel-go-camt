package camt

import (
	"bytes"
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

// ParseIBAN normalizes and validates an IBAN string.
//
// It normalizes as jschaedl/iban-validation does for PHP: surrounding whitespace
// goes, ASCII letters become upper case, a leading "IBAN" or "IIBAN" is dropped,
// and so is every character that is not a letter or a digit, so the printed
// forms with spaces, dashes or dots read the same as the electronic form.
// What is left must start with a country code of the ISO 13616 registry, have
// that country's length and BBAN structure, and pass the ISO 7064 mod-97-10
// checksum.
//
// Mirrors PHP Genkgo\Camt\Iban::__construct().
func ParseIBAN(raw string) (IBAN, error) {
	return defaultReader.ParseIBAN(raw)
}

// ParseIBAN checks an account against this reader's country table, as in r.ParseIBAN(raw).
func (r *Reader) ParseIBAN(raw string) (IBAN, error) {
	normalized := normalizeIBAN(raw)
	if !r.hasIBANStructure(normalized) {
		return IBAN{}, newParseError(ErrInvalidIBAN, "IBAN", "format")
	}
	if ibanMod97(normalized) != 1 {
		return IBAN{}, newParseError(ErrInvalidIBAN, "IBAN", "checksum")
	}
	return IBAN{normalized: normalized}, nil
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
	return normalizeIBAN(other) == i.normalized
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

// phpTrim removes the characters PHP's trim() removes by default.
func phpTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0B")
}

// normalizeIBAN is Iban\Validation\Iban::getNormalizedIban(): trim, upper case
// ASCII letters, drop a leading "IIBAN" or "IBAN", then keep only ASCII letters
// and digits. It never fails; the result is checked by hasIBANStructure.
func normalizeIBAN(raw string) string {
	body := []byte(asciiUpper(phpTrim(raw)))
	body = bytes.TrimPrefix(body, []byte("IIBAN"))
	body = bytes.TrimPrefix(body, []byte("IBAN"))
	kept := body[:0]
	for _, c := range body {
		if isDigit(c) || isUpperLetter(c) {
			kept = append(kept, c)
		}
	}
	return string(kept)
}

// hasIBANStructure reports whether normalized IBAN has two upper-case letters,
// two digits, a country of the registry, that country's length, and a BBAN that
// follows its structure. The checksum is not looked at.
func (r *Reader) hasIBANStructure(norm string) bool {
	if len(norm) < 15 || len(norm) > 34 {
		return false
	}
	if !isUpperLetter(norm[0]) || !isUpperLetter(norm[1]) || !isDigit(norm[2]) || !isDigit(norm[3]) {
		return false
	}
	country, ok := ibanRegistry[norm[:2]]
	if !ok {
		country, ok = r.countries[norm[:2]]
	}
	if !ok || len(norm) != int(country.length) {
		return false
	}
	return matchesBBANStructure(norm[4:], country.bban)
}

func isUpperLetter(c byte) bool { return c >= 'A' && c <= 'Z' }

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// matchesBBANStructure checks the BBAN against an ISO 13616 structure such as
// "4!a10!n": `n` digits, `a` upper-case letters, `c` either.
func matchesBBANStructure(bban, spec string) bool {
	pos := 0
	for i := 0; i < len(spec); {
		count := 0
		for i < len(spec) && isDigit(spec[i]) {
			count = count*10 + int(spec[i]-'0')
			i++
		}
		if i+1 >= len(spec) || spec[i] != '!' {
			return false
		}
		kind := spec[i+1]
		i += 2
		if pos+count > len(bban) {
			return false
		}
		for j := range count {
			c := bban[pos+j]
			switch kind {
			case 'n':
				if !isDigit(c) {
					return false
				}
			case 'a':
				if !isUpperLetter(c) {
					return false
				}
			case 'c':
				if !isDigit(c) && !isUpperLetter(c) {
					return false
				}
			default:
				return false
			}
		}
		pos += count
	}
	return pos == len(bban)
}

// ibanMod97 computes the ISO 7064 mod-97-10 remainder for a normalized ASCII
// uppercase alphanumeric IBAN string: the first four characters move to the
// end, A is 10 up to Z is 35, and the remainder of that number is returned.
func ibanMod97(norm string) int {
	rem := 0
	feed := func(s string) {
		for i := range len(s) {
			c := s[i]
			if c >= '0' && c <= '9' {
				rem = (rem*10 + int(c-'0')) % 97
			} else {
				rem = (rem*100 + int(c-'A') + 10) % 97
			}
		}
	}
	feed(norm[4:])
	feed(norm[:4])
	return rem
}

// one ISO 13616 registry entry: the IBAN's total length and the BBAN structure.
type ibanCountry struct {
	length uint8
	bban   string
}

// ibanRegistry is the SWIFT IBAN Registry as jschaedl/iban-validation v3.1.0 ships it
// (Resource/iban_registry.php, registry release 202609r103), MIT licensed; see NOTICE.
// Structure notation follows ISO 13616: `<len>!n` digits, `<len>!a` upper-case
// letters, `<len>!c` upper-case letters or digits.
var ibanRegistry = map[string]ibanCountry{
	"AD": {24, "4!n4!n12!c"}, "AE": {23, "3!n16!n"}, "AL": {28, "8!n16!c"},
	"AT": {20, "5!n11!n"}, "AZ": {28, "4!a20!c"}, "BA": {20, "3!n3!n8!n2!n"},
	"BE": {16, "3!n7!n2!n"}, "BG": {22, "4!a4!n2!n8!c"}, "BH": {22, "4!a14!c"},
	"BI": {27, "5!n5!n11!n2!n"}, "BR": {29, "8!c5!n10!n1!c1!c"}, "BY": {28, "4!c4!n16!c"},
	"CH": {21, "5!n12!c"}, "CR": {22, "4!n14!n"}, "CY": {28, "3!n5!n16!c"},
	"CZ": {24, "4!n16!n"}, "DE": {22, "8!n10!n"}, "DJ": {27, "5!n5!n11!n2!n"},
	"DK": {18, "4!n9!n1!n"}, "DO": {28, "4!c20!n"}, "EE": {20, "2!n14!n"},
	"EG": {29, "4!n4!n17!n"}, "ES": {24, "4!n4!n1!n1!n10!n"}, "FI": {18, "3!n11!n"},
	"FK": {18, "2!a12!n"}, "FO": {18, "4!n9!n1!n"}, "FR": {27, "5!n5!n11!c2!n"},
	"GB": {22, "4!a6!n8!n"}, "GE": {22, "2!a16!n"}, "GI": {23, "4!a15!c"},
	"GL": {18, "4!n9!n1!n"}, "GR": {27, "3!n4!n16!c"}, "GT": {28, "4!c20!c"},
	"HN": {28, "4!a20!n"}, "HR": {21, "7!n10!n"}, "HU": {28, "3!n4!n1!n15!n1!n"},
	"IE": {22, "4!a6!n8!n"}, "IL": {23, "3!n3!n13!n"}, "IQ": {23, "4!a3!n12!n"},
	"IS": {26, "4!n2!n6!n10!n"}, "IT": {27, "1!a5!n5!n12!c"}, "JO": {30, "4!a4!n18!c"},
	"KW": {30, "4!a22!c"}, "KZ": {20, "3!n13!c"}, "LB": {28, "4!n20!c"},
	"LC": {32, "4!a24!c"}, "LI": {21, "5!n12!c"}, "LT": {20, "5!n11!n"},
	"LU": {20, "3!n13!c"}, "LV": {21, "4!a13!c"}, "LY": {25, "3!n3!n15!n"},
	"MC": {27, "5!n5!n11!c2!n"}, "MD": {24, "2!c18!c"}, "ME": {22, "3!n13!n2!n"},
	"MK": {19, "3!n10!c2!n"}, "MN": {20, "4!n12!n"}, "MR": {27, "5!n5!n11!n2!n"},
	"MT": {31, "4!a5!n18!c"}, "MU": {30, "4!a2!n2!n12!n3!n3!a"}, "NI": {28, "4!a20!n"},
	"NL": {18, "4!a10!n"}, "NO": {15, "4!n6!n1!n"}, "OM": {23, "3!n16!c"},
	"PK": {24, "4!a16!c"}, "PL": {28, "8!n16!n"}, "PS": {29, "4!a21!c"},
	"PT": {25, "4!n4!n11!n2!n"}, "QA": {29, "4!a21!c"}, "RO": {24, "4!a16!c"},
	"RS": {22, "3!n13!n2!n"}, "RU": {33, "9!n5!n15!c"}, "SA": {24, "2!n18!c"},
	"SC": {31, "4!a2!n2!n16!n3!a"}, "SD": {18, "2!n12!n"}, "SE": {24, "3!n16!n1!n"},
	"SI": {19, "5!n8!n2!n"}, "SK": {24, "4!n6!n10!n"}, "SM": {27, "1!a5!n5!n12!c"},
	"SO": {23, "4!n3!n12!n"}, "ST": {25, "4!n4!n11!n2!n"}, "SV": {28, "4!a20!n"},
	"TL": {23, "3!n14!n2!n"}, "TN": {24, "2!n3!n13!n2!n"}, "TR": {26, "5!n1!n16!c"},
	"UA": {29, "6!n19!c"}, "VA": {22, "3!n15!n"}, "VG": {24, "4!a16!n"},
	"XK": {20, "4!n10!n2!n"}, "YE": {30, "4!a4!n18!c"},
}
