package camt

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

// syntheticTestIBAN constructs a runtime-only IBAN using an unassignable zeroed
// BBAN so no checksum-valid IBAN literal ever appears in repository files.
func syntheticTestIBAN(country, bban string) string {
	rem := ibanMod97(country + "00" + bban)
	check := 98 - rem
	return fmt.Sprintf("%s%02d%s", country, check, bban)
}

func TestParseIBANValidAndHumanFormat(t *testing.T) {
	nlMachine := syntheticTestIBAN("NL", "TEST0000000000")
	nlHuman := fmt.Sprintf("IBAN %s %s %s %s %s", nlMachine[0:4], nlMachine[4:8], nlMachine[8:12], nlMachine[12:16], nlMachine[16:18])

	iban, err := ParseIBAN(nlMachine)
	if err != nil {
		t.Fatalf("ParseIBAN machine format failed: %v", err)
	}
	if iban.String() != nlMachine {
		t.Errorf("String() = %q, want %q", iban.String(), nlMachine)
	}
	if iban.CountryCode() != "NL" || iban.BBAN() != "TEST0000000000" {
		t.Errorf("unexpected components: country=%q bban=%q", iban.CountryCode(), iban.BBAN())
	}

	ibanHuman, err := ParseIBAN(nlHuman)
	if err != nil {
		t.Fatalf("ParseIBAN human format failed: %v", err)
	}
	if ibanHuman.String() != nlMachine {
		t.Errorf("human normalized = %q, want %q", ibanHuman.String(), nlMachine)
	}
	if !iban.Equals(nlHuman) {
		t.Errorf("Equals(human) = false, want true")
	}

	beMachine := syntheticTestIBAN("BE", "000000000000")
	if _, err := ParseIBAN(beMachine); err != nil {
		t.Fatalf("ParseIBAN BE synthetic failed: %v", err)
	}
}

func TestParseIBANInvalid(t *testing.T) {
	invalid := []string{
		"",
		"BE00000000000000",   // check digits 00 (always invalid)
		"NL00TEST0000000000", // check digits 00 (always invalid)
		"DE00000000000000000000",
		"XX00000000000000", // unknown country
		"NL00TEST0000",     // wrong length
		"1234567890123456", // digits in country
		"BE0000000000000!", // illegal punctuation
	}

	for _, raw := range invalid {
		_, err := ParseIBAN(raw)
		if !errors.Is(err, ErrInvalidIBAN) {
			t.Errorf("ParseIBAN(%q) error = %v, want ErrInvalidIBAN", raw, err)
		}
	}
}

func TestIBANRedaction(t *testing.T) {
	iban, err := ParseIBAN(syntheticTestIBAN("NL", "TEST0000000000"))
	if err != nil {
		t.Fatalf("ParseIBAN: %v", err)
	}
	if got := fmt.Sprintf("%v|%#v", iban, iban); got != "camt.IBAN{…}|camt.IBAN{…}" {
		t.Errorf("IBAN fmt redaction failed: %q", got)
	}
	rawJSON, err := json.Marshal(iban)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if string(rawJSON) != `"[CAMT data redacted]"` {
		t.Errorf("IBAN JSON redaction failed: %s", rawJSON)
	}
}
