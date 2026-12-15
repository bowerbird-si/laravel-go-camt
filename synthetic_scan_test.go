package camt

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	// Matches compact or space/hyphen-grouped candidate IBAN tokens.
	ibanCandidateRe = regexp.MustCompile(`\b[A-Z]{2}[0-9]{2}(?:[ -]?[A-Z0-9]{2,4}){3,8}\b`)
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

			for _, match := range ibanCandidateRe.FindAllString(line, -1) {
				norm, ok := normalizeIBAN(match)
				if ok && validateIBAN(norm) {
					t.Errorf("%s:%d: found checksum-valid IBAN (synthetic test data must use check digits 00 or unassignable IDs)", path, lineNum)
				}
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
	norm, ok := normalizeIBAN(validIBAN)
	if !ok || !validateIBAN(norm) {
		t.Fatalf("expected runtime synthetic IBAN to validate")
	}
	if validateIBAN("BE00000000000000") {
		t.Fatalf("check digits 00 must never validate")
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
