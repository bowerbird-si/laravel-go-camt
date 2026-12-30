package camt

import "strings"

// WithCurrency adds a three-letter currency and its decimal places (0–38).
// For example, opt, err := WithCurrency("ZZZ", 3). Built-in codes cannot be replaced.
func WithCurrency(code string, places int) (Option, error) {
	code = asciiUpper(code)
	_, known := CurrencySubunits(code)
	if known || !letters(code, 3) || places < 0 || places > 38 {
		return nil, ErrInvalidAmount
	}
	return func(c *readerConfig) { c.currencies[code] = places }, nil
}

// WithIBANCountry adds a two-letter country with one character per BBAN position.
// Use n for digits, a for letters and c for either, for example
// opt, err := WithIBANCountry("ZZ", "aaaannnnnnnn"). Built-in codes cannot be replaced.
func WithIBANCountry(code, pattern string) (Option, error) {
	code = asciiUpper(code)
	_, known := ibanRegistry[code]
	if known || !letters(code, 2) || len(pattern) < 11 || len(pattern) > 30 {
		return nil, ErrInvalidIBAN
	}
	var spec strings.Builder
	for i := range len(pattern) {
		if !strings.ContainsRune("nac", rune(pattern[i])) {
			return nil, ErrInvalidIBAN
		}
		spec.WriteString("1!")
		spec.WriteByte(pattern[i])
	}
	country := ibanCountry{length: uint8(len(pattern) + 4), bban: spec.String()}
	return func(c *readerConfig) { c.countries[code] = country }, nil
}

func letters(code string, n int) bool {
	if len(code) != n {
		return false
	}
	for i := range len(code) {
		if !isUpperLetter(code[i]) {
			return false
		}
	}
	return true
}
