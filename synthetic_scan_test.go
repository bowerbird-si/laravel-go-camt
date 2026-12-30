package camt

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// validIBANsIn lists the IBANs of a line that ParseIBAN would accept, in any of
// the forms it reads: compact, with spaces, dashes or dots, in lower case, and
// behind a leading IBAN or IIBAN.
func validIBANsIn(line string) []string {
	upper := strings.ToUpper(line)
	var found []string
	for i := 0; i+4 <= len(upper); i++ {
		if i > 0 && isASCIIAlphanumeric(upper[i-1]) {
			continue
		}
		body := -1
		switch {
		case strings.HasPrefix(upper[i:], "IIBAN"):
			body = i + 5
		case strings.HasPrefix(upper[i:], "IBAN"):
			body = i + 4
		case isUpperLetter(upper[i]) && isUpperLetter(upper[i+1]) && isDigit(upper[i+2]) && isDigit(upper[i+3]):
			body = i
		default:
			continue
		}
		// What follows, up to the first character that is neither part of an IBAN nor a separator.
		end := body
		for end < len(line) && (isASCIIAlphanumeric(line[end]) || strings.ContainsRune(" \t.-", rune(line[end]))) {
			end++
		}
		candidate := normalizeIBAN(line[body:end])
		if defaultReader.hasIBANStructure(candidate) && ibanMod97(candidate) == 1 {
			found = append(found, candidate)
		}
		i = end - 1
	}
	return found
}

func isASCIIAlphanumeric(c byte) bool {
	return isDigit(c) || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

var (
	// Matches formatted Belgian enterprise numbers (BE0xxx.xxx.xxx, 0xxx.xxx.xxx, 1xxx.xxx.xxx)
	// or standalone 10-digit numbers starting with 0 or 1.
	belgianEnterpriseFormattedRe = regexp.MustCompile(`(?i)\b(?:BE\s*)?[01][0-9]{3}[.\s-][0-9]{3}[.\s-][0-9]{3}\b`)
	belgianEnterpriseCompactRe   = regexp.MustCompile(`(?i)\b(?:BE)?([01][0-9]{9})\b`)
)

// TestSyntheticDataContainsNoValidIBANOrBelgianEnterpriseNumber walks the
// repository and fails if any source, test, fixture, or documentation file
// contains a checksum-valid IBAN or a checksum-valid Belgian enterprise number.
func TestSyntheticDataContainsNoValidIBANOrBelgianEnterpriseNumber(t *testing.T) {
	skipDirs := map[string]bool{
		".git":    true,
		".agents": true,
		".claude": true,
		"scripts": true,
	}
	skipFiles := map[string]bool{
		"go.sum":             true,
		"LICENSE":            true,
		"NOTICE":             true,
		"CODE_OF_CONDUCT.md": true,
		"CONTRIBUTING.md":    true,
		"SECURITY.md":        true,
	}

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if skipFiles[d.Name()] {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := string(data)
		lines := strings.Split(content, "\n")

		for lineIdx, line := range lines {
			lineNum := lineIdx + 1

			for range validIBANsIn(line) {
				t.Errorf("%s:%d: found checksum-valid IBAN (synthetic test data must use check digits 00 or unassignable IDs)", path, lineNum)
			}

			for _, match := range belgianEnterpriseFormattedRe.FindAllString(line, -1) {
				digits := extractDigits(match)
				if isValidBelgianEnterpriseNumber(digits) {
					t.Errorf("%s:%d: found checksum-valid Belgian enterprise number", path, lineNum)
				}
			}

			for _, sub := range belgianEnterpriseCompactRe.FindAllStringSubmatch(line, -1) {
				if len(sub) < 2 {
					continue
				}
				// Skip 40-char git commit SHAs or UUID segments containing hex letters.
				if isValidBelgianEnterpriseNumber(sub[1]) {
					t.Errorf("%s:%d: found checksum-valid 10-digit Belgian enterprise number", path, lineNum)
				}
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir failed: %v", err)
	}
}

func extractDigits(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func isValidBelgianEnterpriseNumber(digits string) bool {
	if len(digits) != 10 {
		return false
	}
	if digits[0] != '0' && digits[0] != '1' {
		return false
	}
	prefix, err1 := strconv.ParseInt(digits[:8], 10, 64)
	check, err2 := strconv.ParseInt(digits[8:], 10, 64)
	if err1 != nil || err2 != nil {
		return false
	}
	return 97-(prefix%97) == check
}

func TestSyntheticScannerDetectsValidIdentifiers(t *testing.T) {
	// Construct a valid IBAN and valid Belgian enterprise number at runtime only
	// to prove the scanner predicates actually catch valid checksums.
	validIBAN := syntheticTestIBAN("BE", "000000000000")
	if _, err := ParseIBAN(validIBAN); err != nil {
		t.Fatalf("expected runtime synthetic IBAN to validate: %v", err)
	}
	if _, err := ParseIBAN("BE00000000000000"); !errors.Is(err, ErrInvalidIBAN) {
		t.Fatalf("check digits 00 must never validate")
	}
	// The scanner sees every printed form of it, and nothing in plain words.
	spaced := validIBAN[0:4] + " " + validIBAN[4:8] + " " + validIBAN[8:12] + " " + validIBAN[12:]
	for _, line := range []string{
		validIBAN,
		"IBAN " + validIBAN,
		"Iban " + strings.ToLower(spaced),
		validIBAN[0:4] + "-" + validIBAN[4:8] + "." + validIBAN[8:],
		"account " + strings.ToLower(validIBAN),
	} {
		if got := validIBANsIn(line); len(got) != 1 || got[0] != validIBAN {
			t.Errorf("validIBANsIn(%q) = %q, want [%q]", line, got, validIBAN)
		}
	}
	for _, line := range []string{
		"IBAN BE00 0000 0000 0000",
		"IBAN validation and the IbanAccount type",
		"BE00 0000 0000 0000",
		"the identifier " + validIBAN[2:] + " has no country",
	} {
		if got := validIBANsIn(line); len(got) != 0 {
			t.Errorf("validIBANsIn(%q) = %q, want none", line, got)
		}
	}

	// Build a valid Belgian enterprise number at runtime: prefix 00000001 -> 97 - 1 = 96.
	prefix := int64(1)
	check := 97 - (prefix % 97)
	validEnterprise := "00000001" + strconv.FormatInt(check, 10)
	if !isValidBelgianEnterpriseNumber(validEnterprise) {
		t.Fatalf("expected runtime Belgian enterprise number to validate")
	}
	if isValidBelgianEnterpriseNumber("0000000000") {
		t.Fatalf("0000000000 must not validate as Belgian enterprise number")
	}
}
