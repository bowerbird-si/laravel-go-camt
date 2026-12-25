package camt

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestExtendedAccountsAndCamt054FinancialInstitution(t *testing.T) {
	doc := `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.054.001.08">
  <BkToCstmrDbtCdtNtfctn>
    <GrpHdr>
      <MsgId>MSG-054-08</MsgId>
      <CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
    </GrpHdr>
    <Ntfctn>
      <Id>NTF-1</Id>
      <NtfctnPgntn><PgNb>1</PgNb><LastPgInd>true</LastPgInd></NtfctnPgntn>
      <Acct><Id><UPIC>UPIC-0001</UPIC></Id></Acct>
      <Ntry>
        <Amt Ccy="EUR">15.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Sts><Prtry>CUSTOM</Prtry></Sts>
        <BkTxCd/>
        <NtryDtls>
          <TxDtls>
            <RltdPties>
              <Cdtr>
                <Agt>
                  <FinInstnId>
                    <Nm>Example Financial Institution</Nm>
                    <PstlAdr><StrtNm>Placeholder Ave</StrtNm><Ctry>ZZ</Ctry></PstlAdr>
                  </FinInstnId>
                </Agt>
              </Cdtr>
              <CdtrAcct><Id><PrtryAcct><Id>PRTRY-0001</Id></PrtryAcct></Id></CdtrAcct>
              <Dbtr><Pty><Nm>Example Payer</Nm></Pty></Dbtr>
              <DbtrAcct><Id><BBAN>000000000002</BBAN></Id></DbtrAcct>
            </RltdPties>
            <RmtInf>
              <Strd>
                <CdtrRefInf>
                  <Tp><CdOrPrtry><Cd>SCOR</Cd></CdOrPrtry></Tp>
                  <Ref>RF0000000001</Ref>
                </CdtrRefInf>
                <AddtlRmtInf>Structured only</AddtlRmtInf>
              </Strd>
            </RmtInf>
          </TxDtls>
        </NtryDtls>
      </Ntry>
      <AddtlNtfctnInf>Extra notification info</AddtlNtfctnInf>
    </Ntfctn>
  </BkToCstmrDbtCdtNtfctn>
</Document>`

	// A UPIC account is not in the camt.054.001.08 XSD, which offers IBAN and Othr only, so the
	// document is read with validation off, as PHP reads it with disableXsdValidation().
	msg, err := NewReader(WithoutXSDValidation()).ReadString(doc)
	if err != nil {
		t.Fatalf("ParseString camt.054 v08 failed: %v", err)
	}
	rec := msg.Records[0]
	if rec.Kind != RecordKindNotification {
		t.Errorf("Kind = %q, want notification", rec.Kind)
	}
	if rec.Account.Kind != AccountKindUPIC || rec.Account.Identification != "UPIC-0001" {
		t.Errorf("Account = %q %q, want UPIC UPIC-0001", rec.Account.Kind, rec.Account.Identification)
	}
	if rec.AdditionalInformation == nil || *rec.AdditionalInformation != "Extra notification info" {
		t.Errorf("AdditionalInformation mismatch")
	}
	entry := rec.Entries[0]
	if entry.Status == nil || *entry.Status != "CUSTOM" {
		t.Errorf("Status = %v, want CUSTOM", entry.Status)
	}
	det := entry.FirstTransactionDetail()
	if len(det.RelatedParties) != 2 {
		t.Fatalf("RelatedParties len = %d, want 2", len(det.RelatedParties))
	}
	if det.RelatedParties[0].Name == nil || *det.RelatedParties[0].Name != "Example Financial Institution" {
		t.Errorf("Agt FinInstnId name mismatch")
	}
	if det.RelatedParties[0].Account == nil || det.RelatedParties[0].Account.Kind != AccountKindProprietary {
		t.Errorf("Creditor PrtryAcct mismatch")
	}
	if det.RelatedParties[1].Account == nil || det.RelatedParties[1].Account.Kind != AccountKindBBAN {
		t.Errorf("Debtor BBANAccount mismatch")
	}
	// Structured-only remittance sets legacy Message and CreditorReferenceInformation.
	if det.RemittanceInformation == nil || det.RemittanceInformation.Message == nil || *det.RemittanceInformation.Message != "RF0000000001" {
		t.Errorf("Structured-only legacy Message mismatch")
	}
	if det.RemittanceInformation.CreditorReferenceInformation == nil || *det.RemittanceInformation.CreditorReferenceInformation.Ref != "RF0000000001" {
		t.Errorf("Structured-only CreditorReferenceInformation mismatch")
	}
}

func TestAdditionalLimitsBOMAndConcurrency(t *testing.T) {
	baseDoc := `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.052.001.02">
  <BkToCstmrAcctRpt>
    <GrpHdr><MsgId>M1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr>
    <Rpt>
      <Id>R1</Id><CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
      <Acct><Id><Othr><Id>ACCT-1</Id></Othr></Id></Acct>
      <Ntry>
        <Amt Ccy="EUR">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BkTxCd/>
        <NtryDtls><TxDtls><AddtlTxInf>Note</AddtlTxInf></TxDtls></NtryDtls>
      </Ntry>
    </Rpt>
  </BkToCstmrAcctRpt>
</Document>`

	// UTF-8 BOM must be accepted.
	bomBytes := append([]byte{0xEF, 0xBB, 0xBF}, []byte(baseDoc)...)
	if _, err := ParseBytes(bomBytes); err != nil {
		t.Fatalf("UTF-8 BOM rejected: %v", err)
	}

	// MaxElements
	lim := DefaultLimits()
	lim.MaxElements = 5
	if _, err := NewReader(WithLimits(lim)).ReadString(baseDoc); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("MaxElements err = %v, want ErrLimitExceeded", err)
	}

	// MaxRecords
	lim = DefaultLimits()
	twoRecDoc := strings.Replace(baseDoc, "</Rpt>", "</Rpt><Rpt><Id>R2</Id><CreDtTm>2026-03-10T10:00:00Z</CreDtTm><Acct><Id><Othr><Id>ACCT-2</Id></Othr></Id></Acct></Rpt>", 1)
	lim.MaxRecords = 1
	if _, err := NewReader(WithLimits(lim)).ReadString(twoRecDoc); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("MaxRecords err = %v, want ErrLimitExceeded", err)
	}

	// MaxTransactionDetails
	lim = DefaultLimits()
	lim.MaxTransactionDetails = 1
	twoTxDoc := strings.Replace(baseDoc, "</TxDtls>", "</TxDtls><TxDtls><AddtlTxInf>Two</AddtlTxInf></TxDtls>", 1)
	if _, err := NewReader(WithLimits(lim)).ReadString(twoTxDoc); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("MaxTransactionDetails err = %v, want ErrLimitExceeded", err)
	}

	// MaxTextBytes
	lim = DefaultLimits()
	lim.MaxTextBytes = 3
	if _, err := NewReader(WithLimits(lim)).ReadString(baseDoc); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("MaxTextBytes err = %v, want ErrLimitExceeded", err)
	}

	// Invalid calendar date (Feb 30).
	badDateDoc := strings.Replace(baseDoc, "2026-03-10T10:00:00Z", "2026-02-30", 1)
	_, err := ParseString(badDateDoc)
	if !errors.Is(err, ErrInvalidDate) {
		t.Errorf("invalid calendar date err = %v, want ErrInvalidDate", err)
	}
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Element() != "CreDtTm" {
		t.Errorf("ParseError metadata mismatch: %v", err)
	}

	// Concurrent Reader reuse.
	reader := NewReader()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			msg, parseErr := reader.ReadString(baseDoc)
			if parseErr != nil {
				t.Errorf("goroutine %d failed: %v", id, parseErr)
				return
			}
			if len(msg.Records) != 1 || msg.Records[0].ID != "R1" {
				t.Errorf("goroutine %d unexpected result", id)
			}
		}(i)
	}
	wg.Wait()
}

func TestParseErrorFormattingOmitsSecrets(t *testing.T) {
	pe := newRecordParseError(ErrInvalidAmount, "Ntry", "Amt", 2, 5)
	if pe.Element() != "Ntry" || pe.Field() != "Amt" || pe.RecordIndex() != 2 || pe.EntryIndex() != 5 {
		t.Fatalf("unexpected ParseError fields")
	}
	got := pe.Error()
	want := fmt.Sprintf("%s (Ntry.Amt) at record 2 entry 5", ErrInvalidAmount.Error())
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

// A name the document chose can be as long as the document, and encoding/xml
// lets every non-ASCII character into a name. An error message stays short and
// printable, so it can carry neither statement data nor a fake log line.
func TestErrorMessagesCutNamesFromTheDocument(t *testing.T) {
	longName := strings.Repeat("A", 5_000)
	cut := strings.Repeat("A", echoLimit) + "..."
	statement := func(recordBody string) string {
		return parityDocument(t, "camt.053.001.02", recordBody)
	}
	accountWithoutId := strings.Replace(parityDocument(t, "camt.053.001.02", parityBalance), parityAccount,
		`<Acct><Id><`+longName+`/></Id></Acct>`, 1)
	for name, doc := range map[string]string{
		"element": statement(parityBalance + parityEntry("02", "") + `<` + longName + `/>`),
		"group":   strings.Replace(statement(parityBalance), "</GrpHdr>", `<`+longName+`/></GrpHdr>`, 1),
		"field":   accountWithoutId,
		"depth":   strings.Repeat(`<`+longName+`>`, 70),
	} {
		t.Run(name, func(t *testing.T) {
			err := mustRefuse(t, NewReader(), doc)
			msg := err.Error()
			if !strings.Contains(msg, cut) || len(msg) > len(cut)+80 {
				t.Errorf("message is %d bytes long and does not stop the name: %.160q", len(msg), msg)
			}
		})
	}

	// A value is never repeated, whatever its length.
	err := mustRefuse(t, NewReader(), `<Document xmlns="`+longName+`"/>`)
	if msg := err.Error(); strings.Contains(msg, "AAAA") || len(msg) > 80 {
		t.Errorf("message = %.80q, want no part of the namespace", msg)
	}

	// A name may hold any Unicode letter and a combining mark: each becomes one `?`.
	err = mustRefuse(t, NewReader(), statement(parityBalance+parityEntry("02", "")+"<XéY\u0301Z/>"))
	if msg := err.Error(); !strings.Contains(msg, "X?Y?Z") || strings.ContainsAny(msg, "é\u0301") {
		t.Errorf("message = %q, want the name as X?Y?Z", msg)
	}

	// U+202E makes the rest of a line read right to left and U+0085 ends a line in some
	// terminals; encoding/xml lets neither into a name, so the syntax error carries nothing.
	err = mustRefuse(t, NewReader(), statement(parityBalance+parityEntry("02", "")+"<X\u202eY\u0085Z/>"))
	if msg := err.Error(); strings.ContainsAny(msg, "\u202e\u0085") || len(msg) > 80 {
		t.Errorf("message = %q, want the plain syntax error", msg)
	}
}
