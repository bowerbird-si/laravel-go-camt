package camt

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
		"IBAN BE00 0000 0000 0000",
		// A separator or a prefix changes nothing: the IBAN itself has to be right.
		syntheticTestIBAN("BE", "00000000000"),                  // too short for the country
		syntheticTestIBAN("BE", "00000000A000"),                 // a letter where the country wants a digit
		"XX" + syntheticTestIBAN("BE", "000000000000")[2:],      // unknown country
		"IBAN BR" + syntheticTestIBAN("BE", "000000000000")[4:], // another country's length
	}

	for _, raw := range invalid {
		_, err := ParseIBAN(raw)
		if !errors.Is(err, ErrInvalidIBAN) {
			t.Errorf("ParseIBAN(%q) error = %v, want ErrInvalidIBAN", raw, err)
		}
	}
}

// TestParseIBANNormalisesLikePHP pins the normalisation of
// Iban\Validation\Iban::getNormalizedIban(): a leading IBAN or IIBAN and every
// character that is not a letter or a digit go, letters become upper case.
func TestParseIBANNormalisesLikePHP(t *testing.T) {
	electronic := syntheticTestIBAN("BE", "000000000000")
	printed := electronic[0:4] + " " + electronic[4:8] + " " + electronic[8:12] + " " + electronic[12:]
	forms := []string{
		electronic,
		"IBAN " + electronic,
		"IIBAN" + electronic,
		"iban" + electronic,
		strings.ToLower(electronic),
		"  " + electronic + "\t",
		printed,
		strings.ToLower(printed),
		electronic[0:4] + "-" + electronic[4:8] + "-" + electronic[8:],
		electronic[0:4] + "." + electronic[4:],
		"IBAN\t" + strings.ToLower(electronic),
	}
	for _, form := range forms {
		iban, err := ParseIBAN(form)
		if err != nil {
			t.Errorf("ParseIBAN(%q): %v", form, err)
			continue
		}
		if iban.String() != electronic {
			t.Errorf("ParseIBAN(%q).String() = %q, want %q", form, iban.String(), electronic)
		}
		if !iban.Equals(printed) {
			t.Errorf("ParseIBAN(%q).Equals(printed) = false", form)
		}
	}

	// The registry decides the length and the BBAN structure, as jschaedl/iban-validation's does.
	if n := len(ibanRegistry); n != 89 {
		t.Errorf("the registry holds %d countries, want 89", n)
	}
	for country, want := range map[string][2]any{"BE": {16, "3!n7!n2!n"}, "MU": {30, "4!a2!n2!n12!n3!n3!a"}, "NO": {15, "4!n6!n1!n"}} {
		if got := ibanRegistry[country]; int(got.length) != want[0] || got.bban != want[1] {
			t.Errorf("ibanRegistry[%s] = %v, want %v", country, got, want)
		}
	}
}

func TestIBANRefusesTheWrongBBANStructure(t *testing.T) {
	// A checksum that is right is not enough: BE wants digits, GB wants letters then digits.
	if _, err := ParseIBAN(syntheticTestIBAN("BE", "A0000000A000")); !errors.Is(err, ErrInvalidIBAN) {
		t.Errorf("letters in a Belgian BBAN were accepted")
	}
	if _, err := ParseIBAN(syntheticTestIBAN("BE", "00000000A000")); !errors.Is(err, ErrInvalidIBAN) {
		t.Errorf("a letter where a digit belongs was accepted")
	}
	// The British BBAN is 4!a6!n8!n: 18 characters, four letters then fourteen digits.
	if _, err := ParseIBAN(syntheticTestIBAN("GB", "000000000000000000")); !errors.Is(err, ErrInvalidIBAN) {
		t.Errorf("a British IBAN without its four letters was accepted")
	}
	iban, err := ParseIBAN(syntheticTestIBAN("GB", "TEST00000000000000"))
	if err != nil || iban.CountryCode() != "GB" {
		t.Errorf("ParseIBAN(GB with letters) = %v, %v", iban, err)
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
