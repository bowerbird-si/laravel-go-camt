package camt

import (
	"errors"
	"strings"
	"testing"
)

func TestDeclaredEncodingAndLimit(t *testing.T) {
	doc := parityDocument(t, "camt.053.001.02", parityBalance)
	latin := strings.Replace(strings.Replace(doc, `encoding="UTF-8"`, `encoding = 'iso-8859-1'`, 1), "MSG-PARITY-1", "caf\xe9", 1)
	for _, limit := range []int{len(latin) - 1, len(latin), len(latin) + 1} {
		msg, err := NewReader(WithLimits(Limits{MaxBytes: uint64(limit)})).ReadBytes([]byte(latin))
		if limit <= len(latin) {
			if !errors.Is(err, ErrInputTooLarge) {
				t.Fatalf("limit %d: %v", limit, err)
			}
			continue
		}
		if err != nil || msg.GroupHeader.MessageID != "café" {
			t.Fatalf("Latin-1: %v", err)
		}
	}
	v11 := strings.Replace(strings.Replace(doc, `version="1.0"`, `version = '1.1'`, 1), "MSG-PARITY-1", "A\u0085B\u2028C", 1)
	if mustParse(t, NewReader(), v11).GroupHeader.MessageID != "A\u0085B\u2028C" {
		t.Fatal("XML 1.1 line ends changed")
	}
	for _, bad := range []string{strings.Replace(doc, "UTF-8", "unknown", 1), "<!DOCTYPE x>" + doc, doc + "<"} {
		if _, err := ParseString(bad); err == nil || err.Error() != "malformed CAMT XML" {
			t.Fatalf("XML error: %v", err)
		}
	}
}

func TestReaderRegistrations(t *testing.T) {
	c, err := WithCurrency("zzz", 3)
	if err != nil {
		t.Fatal(err)
	}
	i, err := WithIBANCountry("zz", "aaaannnnnnnn")
	if err != nil {
		t.Fatal(err)
	}
	r := NewReader(c, i)
	raw := syntheticTestIBAN("ZZ", "TEST00000000")
	doc := strings.ReplaceAll(parityDocument(t, "camt.053.001.02", parityBalance), "EUR", "ZZZ")
	doc = strings.Replace(doc, "<Othr><Id>EXAMPLE-ACCOUNT</Id></Othr>", "<IBAN>"+raw+"</IBAN>", 1)
	if got := mustParse(t, r, doc).Records[0].Balances[0].Amount.AmountString(); got != "1000" {
		t.Fatal(got)
	}
	if _, err := ParseIBAN(raw); err == nil {
		t.Fatal("global country changed")
	}
	if _, err := ParseMoney("1", "ZZZ", Credit); err == nil {
		t.Fatal("global currency changed")
	}
	if _, err := WithCurrency("EUR", 3); err == nil {
		t.Fatal("replaced EUR")
	}
	if _, err := WithIBANCountry("ZZ", "aaaannnnnnnx"); err == nil {
		t.Fatal("bad BBAN pattern")
	}
	if _, err := r.ParseIBAN(syntheticTestIBAN("ZZ", "000000000000")); err == nil {
		t.Fatal("ignored BBAN pattern")
	}
}

func TestSigned128(t *testing.T) {
	for _, s := range []string{"170141183460469231731687303715884105727", "-170141183460469231731687303715884105728"} {
		m, err := ParseMoney(s, "JPY", Credit)
		if err != nil || m.Amount().String() != s || m.DecimalString() != s {
			t.Fatalf("boundary: %v", err)
		}
		m.Amount().SetInt64(0)
		if m.AmountString() != s {
			t.Fatal("mutable amount")
		}
	}
	for _, s := range []string{"170141183460469231731687303715884105728", "-170141183460469231731687303715884105729"} {
		if _, err := ParseMoney(s, "JPY", Credit); !errors.Is(err, ErrInvalidAmount) {
			t.Fatal(err)
		}
	}
	m, err := ParseMoney("92233720368547758.085", "EUR", Debit)
	if err != nil || m.DecimalString() != "-92233720368547758.09" {
		t.Fatal(err)
	}
}

func TestHeaderSchema(t *testing.T) {
	doc := parityDocument(t, "camt.053.001.02", parityBalance)
	for _, bad := range []string{
		strings.Replace(doc, "MSG-PARITY-1", strings.Repeat("é", 36), 1),
		strings.Replace(doc, "</GrpHdr>", "<MsgId>extra</MsgId></GrpHdr>", 1),
		strings.Replace(doc, "<MsgId>", "<MsgRcpt/><MsgId>", 1),
		strings.Replace(doc, "<Bal>", "<CpyDplctInd>OTHER</CpyDplctInd><Bal>", 1),
	} {
		mustRefuse(t, NewReader(), bad)
		mustParse(t, NewReader(WithoutXSDValidation()), bad)
	}
	mustParse(t, NewReader(), strings.Replace(doc, "MSG-PARITY-1", strings.Repeat("é", 35), 1))
	for _, v := range []string{"2026-06-15", "2026-06-15t10:00:00Z", "2026-06-15T10:00:00z", "2026-06-15T10:00:00+1400", "2026-06-15T10:00:00+14:01", "2026-06-15T23:59:60Z", "2026-06-15T24:00:00.01Z"} {
		bad := strings.Replace(doc, "2026-06-15T10:00:00Z", v, 1)
		mustRefuse(t, NewReader(), bad)
		mustParse(t, NewReader(WithoutXSDValidation()), bad)
	}
	mustParse(t, NewReader(), strings.Replace(doc, "2026-06-15T10:00:00Z", " 2026-06-15T24:00:00.000-14:00 ", 1))
}

func TestXMLDecimalSign(t *testing.T) {
	doc := parityDocument(t, "camt.053.001.02", parityBalance)
	msg := mustParse(t, NewReader(), strings.Replace(doc, ">1.00<", ">+1.00<", 1))
	if msg.Records[0].Balances[0].Amount.AmountString() != "100" {
		t.Fatal("wrong amount")
	}
	mustRefuse(t, NewReader(), strings.Replace(doc, ">1.00<", ">+-1.00<", 1))
}
