package camt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefaultFormatsCountAndLookup(t *testing.T) {
	formats := DefaultFormats()
	if len(formats) != 12 {
		t.Fatalf("DefaultFormats() len = %d, want 12", len(formats))
	}
	for _, f := range formats {
		byNS, ok := FormatByXMLNS(f.XMLNS())
		if !ok || byNS != f {
			t.Errorf("FormatByXMLNS(%q) = (%v, %v), want %v", f.XMLNS(), byNS, ok, f)
		}
		byID, ok := FormatByMsgID(f.MsgID())
		if !ok || byID != f {
			t.Errorf("FormatByMsgID(%q) = (%v, %v), want %v", f.MsgID(), byID, ok, f)
		}
	}
}

func TestParseCamt053V02FullFeatures(t *testing.T) {
	acctIBAN := syntheticTestIBAN("NL", "TEST0000000001")
	credIBAN := syntheticTestIBAN("NL", "TEST0000000002")
	debtIBAN := syntheticTestIBAN("BE", "000000000001")

	xmlDoc := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr>
      <MsgId>MSG-053-SYNTH-0001</MsgId>
      <CreDtTm>2026-03-10T18:43:50+01:00</CreDtTm>
      <MsgRcpt>
        <Nm>Example Holdings Ltd</Nm>
        <PstlAdr>
          <Dept>Treasury</Dept>
          <SubDept>Reconciliation</SubDept>
          <StrtNm>Placeholder Lane</StrtNm>
          <BldgNb>42</BldgNb>
          <PstCd>9999</PstCd>
          <TwnNm>Exampletown</TwnNm>
          <CtrySubDvsn>Example Province</CtrySubDvsn>
          <Ctry>ZZ</Ctry>
          <AdrLine>Line One</AdrLine>
          <AdrLine>Line Two</AdrLine>
        </PstlAdr>
        <Id>
          <OrgId>
            <BICOrBEI>TESTZZXX</BICOrBEI>
            <Othr>
              <Id>ORG-0000000000</Id>
              <Issr>SYNTH-REG</Issr>
            </Othr>
          </OrgId>
        </Id>
        <CtryOfRes>ZZ</CtryOfRes>
        <CtctDtls>
          <NmPrfx>Ms</NmPrfx>
          <Nm>Jane Van Placeholder</Nm>
          <PhneNb>+00-000-0000</PhneNb>
          <MobNb>+00-000-0001</MobNb>
          <FaxNb>+00-000-0002</FaxNb>
          <EmailAdr>treasury@example.test</EmailAdr>
          <Othr>EXT-000</Othr>
        </CtctDtls>
      </MsgRcpt>
      <MsgPgntn>
        <PgNb>1</PgNb>
        <LastPgInd>true</LastPgInd>
      </MsgPgntn>
      <AddtlInf>Synthetic test group header</AddtlInf>
    </GrpHdr>
    <Stmt>
      <Id>STMT-SYNTH-001</Id>
      <StmtPgntn>
        <PgNb>1</PgNb>
        <LastPgInd>false</LastPgInd>
      </StmtPgntn>
      <ElctrncSeqNb>101</ElctrncSeqNb>
      <LglSeqNb>202</LglSeqNb>
      <CreDtTm>2026-03-10T18:43:50Z</CreDtTm>
      <FrToDt>
        <FrDtTm>2026-03-09T00:00:00Z</FrDtTm>
        <ToDtTm>2026-03-10T23:59:59Z</ToDtTm>
      </FrToDt>
      <CpyDplctInd>CODU</CpyDplctInd>
      <Acct>
        <Id>
          <IBAN>%s</IBAN>
        </Id>
        <Nm>Operating Account</Nm>
      </Acct>
      <Bal>
        <Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">100.000</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-09</Dt></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>OPAV</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">95.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-09</Dt></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>CLBD</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">72.50</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><DtTm>2026-03-10T23:59:59.000000</DtTm></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>CLAV</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">72.50</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-10</Dt></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>FWAV</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">72.50</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-11</Dt></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>INFO</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">10.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-10</Dt></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>ITBD</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">80.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-10</Dt></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>ITAV</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">79.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-10</Dt></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>XPCD</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">50.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-12</Dt></Dt>
      </Bal>
      <Bal>
        <Tp><CdOrPrtry><Cd>UNKN</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">1.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-10</Dt></Dt>
      </Bal>
      <Ntry>
        <NtryRef>NTRY-REF-1</NtryRef>
        <Amt Ccy="EUR">27.50</Amt>
        <CdtDbtInd>DBIT</CdtDbtInd>
        <RvslInd>true</RvslInd>
        <Sts>BOOK</Sts>
        <BookgDt><Dt>2026-03-10</Dt></BookgDt>
        <ValDt><Dt>2026-03-10</Dt></ValDt>
        <AcctSvcrRef>ACSR-0001</AcctSvcrRef>
        <BkTxCd>
          <Domn>
            <Cd>PMNT</Cd>
            <Fmly>
              <Cd>ICDT</Cd>
              <SubFmlyCd>ESCT</SubFmlyCd>
            </Fmly>
          </Domn>
          <Prtry>
            <Cd>544</Cd>
            <Issr>SYNTH</Issr>
          </Prtry>
        </BkTxCd>
        <Chrgs>
          <TtlChrgsAndTaxAmt Ccy="EUR">1.25</TtlChrgsAndTaxAmt>
          <Rcrd>
            <Amt Ccy="EUR">1.25</Amt>
            <CdtDbtInd>DBIT</CdtDbtInd>
            <Tp><Prtry><Id>FEE-01</Id></Prtry></Tp>
          </Rcrd>
        </Chrgs>
        <NtryDtls>
          <Btch>
            <PmtInfId>BATCH-001</PmtInfId>
          </Btch>
          <TxDtls>
            <Refs>
              <MsgId>TX-MSG-1</MsgId>
              <AcctSvcrRef>TX-ACSR-1</AcctSvcrRef>
              <PmtInfId>PMT-001</PmtInfId>
              <InstrId>INSTR-001</InstrId>
              <EndToEndId>E2E-001</EndToEndId>
              <UETR>00000000-0000-4000-8000-000000000001</UETR>
              <TxId>TXID-001</TxId>
              <MndtId>MNDT-001</MndtId>
              <ChqNb>CHQ-001</ChqNb>
              <ClrSysRef>CLR-001</ClrSysRef>
              <AcctOwnrTxId>OWNR-001</AcctOwnrTxId>
              <AcctSvcrTxId>SVCR-001</AcctSvcrTxId>
              <MktInfrstrctrTxId>MKT-001</MktInfrstrctrTxId>
              <PrcgId>PRCG-001</PrcgId>
              <Prtry>
                <Tp>Seq</Tp>
                <Ref>42</Ref>
              </Prtry>
            </Refs>
            <Amt Ccy="EUR">27.50</Amt>
            <AmtDtls>
              <TxAmt>
                <Amt Ccy="EUR">27.50</Amt>
              </TxAmt>
            </AmtDtls>
            <RltdPties>
              <Dbtr>
                <Nm>Jane Van Placeholder</Nm>
                <Id>
                  <PrvtId>
                    <DtAndPlcOfBirth>
                      <BirthDt>1980-01-02</BirthDt>
                      <PrvcOfBirth>Example Region</PrvcOfBirth>
                      <CityOfBirth>Exampletown</CityOfBirth>
                      <CtryOfBirth>ZZ</CtryOfBirth>
                    </DtAndPlcOfBirth>
                    <Othr>
                      <Id>PRVT-0000</Id>
                      <SchmeNm><Cd>NIDN</Cd></SchmeNm>
                      <Issr>SYNTH-AUTH</Issr>
                    </Othr>
                  </PrvtId>
                </Id>
              </Dbtr>
              <DbtrAcct>
                <Id><IBAN>%s</IBAN></Id>
              </DbtrAcct>
              <UltmtDbtr>
                <Nm>Ultimate Debtor Placeholder</Nm>
              </UltmtDbtr>
              <Cdtr>
                <Nm>Example Supplier Co</Nm>
                <PstlAdr><Ctry>ZZ</Ctry></PstlAdr>
              </Cdtr>
              <CdtrAcct>
                <Id><IBAN>%s</IBAN></Id>
              </CdtrAcct>
              <UltmtCdtr>
                <Nm>Ultimate Creditor Placeholder</Nm>
              </UltmtCdtr>
            </RltdPties>
            <RltdAgts>
              <DbtrAgt>
                <FinInstnId>
                  <BIC>TESTBE00</BIC>
                  <Nm>Debtor Example Bank</Nm>
                </FinInstnId>
              </DbtrAgt>
              <CdtrAgt>
                <FinInstnId>
                  <BICFI>TESTNL00</BICFI>
                  <Nm>Creditor Example Bank</Nm>
                </FinInstnId>
              </CdtrAgt>
            </RltdAgts>
            <RmtInf>
              <Ustrd>Invoice 000-0000-00000</Ustrd>
              <Ustrd>Second line</Ustrd>
              <Strd>
                <CdtrRefInf>
                  <Tp><CdOrPrtry><Cd>SCOR</Cd><Prtry>SYNTH</Prtry></CdOrPrtry></Tp>
                  <Ref>RF000000000000</Ref>
                </CdtrRefInf>
                <AddtlRmtInf>Structured note</AddtlRmtInf>
              </Strd>
            </RmtInf>
            <RltdDts>
              <AccptncDtTm>2026-03-10T10:00:00Z</AccptncDtTm>
            </RltdDts>
            <RtrInf>
              <Rsn><Cd>AC01</Cd></Rsn>
              <AddtlInf>Synthetic return note</AddtlInf>
            </RtrInf>
            <AddtlTxInf>Extra tx info</AddtlTxInf>
          </TxDtls>
        </NtryDtls>
        <AddtlNtryInf>Entry extra info</AddtlNtryInf>
      </Ntry>
      <AddtlStmtInf>Statement extra info</AddtlStmtInf>
    </Stmt>
  </BkToCstmrStmt>
</Document>`, acctIBAN, debtIBAN, credIBAN)

	msg, err := ParseString(xmlDoc)
	if err != nil {
		t.Fatalf("ParseString failed: %v", err)
	}
	if msg.MessageFormat != FormatCamt053V02 {
		t.Fatalf("MessageFormat = %v, want %v", msg.MessageFormat, FormatCamt053V02)
	}
	if msg.GroupHeader.MessageID != "MSG-053-SYNTH-0001" {
		t.Errorf("MessageID = %q", msg.GroupHeader.MessageID)
	}
	if msg.GroupHeader.MessageRecipient == nil || *msg.GroupHeader.MessageRecipient.Name != "Example Holdings Ltd" {
		t.Fatalf("missing MessageRecipient")
	}
	if msg.GroupHeader.MessageRecipient.ContactDetails == nil || *msg.GroupHeader.MessageRecipient.ContactDetails.EmailAddress != "treasury@example.test" {
		t.Errorf("ContactDetails email mismatch")
	}
	if msg.GroupHeader.Pagination == nil || msg.GroupHeader.Pagination.PageNumber != "1" || !msg.GroupHeader.Pagination.LastPage {
		t.Errorf("GroupHeader pagination mismatch")
	}
	if len(msg.Records) != 1 {
		t.Fatalf("Records len = %d, want 1", len(msg.Records))
	}
	stmt := msg.Records[0]
	if stmt.Kind != RecordKindStatement {
		t.Errorf("Record.Kind = %q, want statement", stmt.Kind)
	}
	if stmt.Account.Kind != AccountKindIBAN || stmt.Account.Identification != acctIBAN {
		t.Errorf("Account mismatch: %+v", stmt.Account.Identification)
	}
	if stmt.Account.Name == nil || *stmt.Account.Name != "Operating Account" {
		t.Errorf("Account name mismatch")
	}
	// 9 known balance types decoded; UNKN skipped.
	if len(stmt.Balances) != 9 {
		t.Fatalf("Balances len = %d, want 9", len(stmt.Balances))
	}
	if stmt.Balances[0].Type != BalanceOpening || stmt.Balances[0].Amount.Amount().Int64() != 10000 {
		t.Errorf("Opening balance mismatch")
	}
	if stmt.Balances[8].Type != BalanceExpectedCredit || stmt.Balances[8].Amount.Amount().Int64() != 5000 {
		t.Errorf("Expected credit balance mismatch")
	}

	entries := msg.AllEntries()
	if len(entries) != 1 {
		t.Fatalf("AllEntries len = %d, want 1", len(entries))
	}
	// Verify iterator yields the same entry.
	iterCount := 0
	for e := range msg.Entries() {
		iterCount++
		if e.Amount.Amount().Int64() != -2750 || e.Amount.Currency() != "EUR" {
			t.Errorf("entry amount mismatch: %d %s", e.Amount.Amount().Int64(), e.Amount.Currency())
		}
		if !e.ReversalIndicator {
			t.Errorf("ReversalIndicator = false, want true")
		}
		if e.BatchPaymentID == nil || *e.BatchPaymentID != "PMT-001" {
			t.Errorf("BatchPaymentID = %v, want PMT-001", e.BatchPaymentID)
		}
		if e.Status == nil || *e.Status != "BOOK" {
			t.Errorf("Status mismatch")
		}
		if e.Charges == nil || e.Charges.TotalChargesAndTaxAmount == nil || e.Charges.TotalChargesAndTaxAmount.Amount().Int64() != 125 {
			t.Errorf("Charges total mismatch")
		}
		if e.Charges.FirstRecord() == nil || e.Charges.FirstRecord().Amount.Amount().Int64() != -125 {
			t.Errorf("Charges record mismatch")
		}
		det := e.FirstTransactionDetail()
		if det == nil {
			t.Fatalf("FirstTransactionDetail nil")
		}
		if det.Reference == nil || det.Reference.UUIDEndToEndReference == nil || *det.Reference.UUIDEndToEndReference != "00000000-0000-4000-8000-000000000001" {
			t.Errorf("Reference UETR mismatch")
		}
		// PHP order: Creditor, UltimateCreditor, Debtor, UltimateDebtor
		if len(det.RelatedParties) != 4 {
			t.Fatalf("RelatedParties len = %d, want 4", len(det.RelatedParties))
		}
		wantRoles := []PartyRole{PartyRoleCreditor, PartyRoleUltimateCreditor, PartyRoleDebtor, PartyRoleUltimateDebtor}
		for idx, wantRole := range wantRoles {
			if det.RelatedParties[idx].Role != wantRole {
				t.Errorf("RelatedParties[%d].Role = %q, want %q", idx, det.RelatedParties[idx].Role, wantRole)
			}
		}
		// PHP order: CreditorAgent, DebtorAgent
		if len(det.RelatedAgents) != 2 {
			t.Fatalf("RelatedAgents len = %d, want 2", len(det.RelatedAgents))
		}
		if det.RelatedAgents[0].Role != AgentRoleCreditor || det.RelatedAgents[0].BIC != "TESTNL00" {
			t.Errorf("RelatedAgents[0] mismatch: %q %q", det.RelatedAgents[0].Role, det.RelatedAgents[0].BIC)
		}
		if det.RelatedAgents[1].Role != AgentRoleDebtor || det.RelatedAgents[1].BIC != "TESTBE00" {
			t.Errorf("RelatedAgents[1] mismatch: %q %q", det.RelatedAgents[1].Role, det.RelatedAgents[1].BIC)
		}
		if det.RemittanceInformation == nil || det.RemittanceInformation.Message == nil || *det.RemittanceInformation.Message != "Invoice 000-0000-00000" {
			t.Errorf("RemittanceInformation legacy message mismatch")
		}
		if len(det.RemittanceInformation.UnstructuredBlocks) != 2 || len(det.RemittanceInformation.StructuredBlocks) != 1 {
			t.Errorf("Remittance blocks count mismatch")
		}
		if det.RelatedDates == nil || det.RelatedDates.AcceptanceDateTime.UTC() != time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC) {
			t.Errorf("RelatedDates mismatch")
		}
		if det.ReturnInformation == nil || det.ReturnInformation.Code != "AC01" {
			t.Errorf("ReturnInformation mismatch")
		}
		if det.Amount == nil || det.Amount.Amount().Int64() != -2750 {
			t.Errorf("Detail Amount mismatch")
		}
		if det.AmountDetails == nil || det.AmountDetails.Amount().Int64() != -2750 {
			t.Errorf("Detail AmountDetails mismatch")
		}
	}
	if iterCount != 1 {
		t.Errorf("Entries() yielded %d items, want 1", iterCount)
	}

	// Verify privacy redaction on Message.
	if got := fmt.Sprintf("%v", *msg); got != "camt.Message{…}" {
		t.Errorf("Message fmt redaction failed: %q", got)
	}
	rawJSON, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("json.Marshal(msg): %v", err)
	}
	if string(rawJSON) != `"[CAMT data redacted]"` {
		t.Errorf("Message JSON redaction failed: %s", rawJSON)
	}
}

func TestParseAll12Formats(t *testing.T) {
	for _, f := range DefaultFormats() {
		t.Run(f.MsgID(), func(t *testing.T) {
			statusXML := `<Sts>BOOK</Sts>`
			partyXML := `<Cdtr><Nm>Example Counterparty</Nm></Cdtr>`
			if f.Version() == "08" {
				statusXML = `<Sts><Cd>BOOK</Cd></Sts>`
				partyXML = `<Cdtr><Pty><Nm>Example Counterparty</Nm></Pty></Cdtr>`
			}
			origBizQry := ""
			if f.hasOriginalBusinessQuery() {
				origBizQry = `<OrgnlBizQry><MsgId>ORIG-001</MsgId><MsgNmId>camt.060</MsgNmId><CreDtTm>2026-03-10T09:00:00Z</CreDtTm></OrgnlBizQry>`
			}
			// camt.052.001.01 has no CdOrPrtry: its balance type is Cd or Prtry.
			balXML := ""
			if f.Family() != FamilyNotification {
				balanceType := `<Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp>`
				if f == FormatCamt052V01 {
					balanceType = `<Tp><Cd>OPBD</Cd></Tp>`
				}
				balXML = `<Bal>` + balanceType + `<Amt Ccy="EUR">10.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-03-10</Dt></Dt></Bal>`
			}
			acctXML := `<Othr><Id>ACCT-0001</Id><SchmeNm><Cd>BBAN</Cd></SchmeNm><Issr>EXAMPLE</Issr></Othr>`
			if f == FormatCamt052V01 {
				acctXML = `<BBAN>000000000001</BBAN>`
			}
			// PHP's camt.054 decoder may omit CreDtTm; every other record must have it.
			creDtTm := `<CreDtTm>2026-03-10T10:00:00Z</CreDtTm>`
			if f.Version() == "08" && f.Family() == FamilyNotification {
				creDtTm = ""
			}
			// camt.052.001.01 has its TxDtls directly under Ntry (the PHP decoder does not read
			// them there); every other format wraps them in NtryDtls. camt.052.001.04 and .06,
			// camt.053.001.03 and .04 and camt.054.001.04 require Amt in a TxDtls.
			txAmount := ""
			switch f {
			case FormatCamt052V04, FormatCamt052V06, FormatCamt053V03, FormatCamt053V04, FormatCamt054V04:
				txAmount = `<Amt Ccy="EUR">5.00</Amt>`
			}
			details := fmt.Sprintf(`<TxDtls>%s<RltdPties>%s</RltdPties></TxDtls>`, txAmount, partyXML)
			if f != FormatCamt052V01 {
				details = "<NtryDtls>" + details + "</NtryDtls>"
			}

			doc := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="%s">
  <%s>
    <GrpHdr>
      <MsgId>MSG-%s</MsgId>
      <CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
      %s
    </GrpHdr>
    <%s>
      <Id>REC-1</Id>
      %s
      <Acct><Id>%s</Id></Acct>
      %s
      <Ntry>
        <Amt Ccy="EUR">5.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        %s
        <BkTxCd/>
        %s
      </Ntry>
    </%s>
  </%s>
</Document>`, f.XMLNS(), f.rootElement, f.MsgID(), origBizQry, f.recordTag, creDtTm, acctXML, balXML, statusXML, details, f.recordTag, f.rootElement)

			msg, err := ParseString(doc)
			if err != nil {
				t.Fatalf("ParseString(%s) failed: %v", f.MsgID(), err)
			}
			if msg.MessageFormat != f {
				t.Errorf("MessageFormat = %v, want %v", msg.MessageFormat, f)
			}
			if len(msg.Records) != 1 {
				t.Fatalf("Records len = %d, want 1", len(msg.Records))
			}
			if creDtTm == "" && msg.Records[0].CreatedOn != nil {
				t.Errorf("expected nil CreatedOn on %s record without CreDtTm", f.MsgID())
			}
			if f.hasOriginalBusinessQuery() {
				if msg.GroupHeader.OriginalBusinessQuery == nil || msg.GroupHeader.OriginalBusinessQuery.MessageID != "ORIG-001" {
					t.Errorf("missing OriginalBusinessQuery on %s", f.MsgID())
				}
			}
		})
	}
}

func TestSecurityLimitsAndUnsafeXML(t *testing.T) {
	t.Run("rejects_doctype_xxe", func(t *testing.T) {
		xmlDoc := `<?xml version="1.0"?>
<!DOCTYPE foo [<!ENTITY xxe SYSTEM "file:///etc/passwd">]>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt><GrpHdr><MsgId>&xxe;</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr></BkToCstmrStmt>
</Document>`
		_, err := ParseString(xmlDoc)
		if !errors.Is(err, ErrUnsafeXML) {
			t.Fatalf("err = %v, want ErrUnsafeXML", err)
		}
		// Must also reject when strict validation is disabled.
		_, err = NewReader(WithoutXSDValidation()).ReadString(xmlDoc)
		if !errors.Is(err, ErrUnsafeXML) {
			t.Fatalf("non-strict err = %v, want ErrUnsafeXML", err)
		}
	})

	t.Run("rejects_oversized_input", func(t *testing.T) {
		r := NewReader(WithLimits(Limits{MaxBytes: 64, MaxDepth: 64, MaxElements: 100}))
		_, err := r.ReadBytes(bytes.Repeat([]byte("a"), 65))
		if !errors.Is(err, ErrInputTooLarge) {
			t.Fatalf("ReadBytes err = %v, want ErrInputTooLarge", err)
		}
		_, err = r.ReadReader(bytes.NewReader(bytes.Repeat([]byte("a"), 65)))
		if !errors.Is(err, ErrInputTooLarge) {
			t.Fatalf("ReadReader err = %v, want ErrInputTooLarge", err)
		}
	})

	t.Run("rejects_deep_nesting", func(t *testing.T) {
		var b strings.Builder
		b.WriteString(`<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02"><BkToCstmrStmt><GrpHdr><MsgId>1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr><SplmtryData>`)
		for i := 0; i < 80; i++ {
			b.WriteString("<a>")
		}
		for i := 0; i < 80; i++ {
			b.WriteString("</a>")
		}
		b.WriteString(`</SplmtryData></BkToCstmrStmt></Document>`)
		_, err := ParseString(b.String())
		if !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("deep nesting err = %v, want ErrLimitExceeded", err)
		}
	})

	t.Run("rejects_too_many_entries", func(t *testing.T) {
		lim := DefaultLimits()
		lim.MaxEntries = 1
		r := NewReader(WithLimits(lim))
		doc := `<?xml version="1.0"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr><MsgId>M1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr>
    <Stmt>
      <Id>S1</Id><CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
      <Acct><Id><Othr><Id>ACCT-1</Id></Othr></Id></Acct>
      <Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">0.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-03-10</Dt></Dt></Bal>
      <Ntry><Amt Ccy="EUR">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BkTxCd/></Ntry>
      <Ntry><Amt Ccy="EUR">2.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BkTxCd/></Ntry>
    </Stmt>
  </BkToCstmrStmt>
</Document>`
		_, err := r.ReadString(doc)
		if !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("max entries err = %v, want ErrLimitExceeded", err)
		}
	})

	t.Run("rejects_invalid_utf8", func(t *testing.T) {
		_, err := ParseBytes([]byte{0xff, 0xfe, 0xfd})
		if !errors.Is(err, ErrInvalidEncoding) {
			t.Fatalf("invalid UTF-8 err = %v, want ErrInvalidEncoding", err)
		}
	})

	t.Run("rejects_empty_and_unknown_format", func(t *testing.T) {
		if _, err := ParseString(""); !errors.Is(err, ErrEmptyDocument) {
			t.Errorf("empty err = %v, want ErrEmptyDocument", err)
		}
		if _, err := ParseString(`<Document xmlns="urn:example:unknown"/>`); !errors.Is(err, ErrUnsupportedFormat) {
			t.Errorf("unknown format err = %v, want ErrUnsupportedFormat", err)
		}
	})

	t.Run("strict_vs_non_strict_missing_stmt", func(t *testing.T) {
		doc := `<?xml version="1.0"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr><MsgId>M1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr>
  </BkToCstmrStmt>
</Document>`
		if _, err := ParseString(doc); !errors.Is(err, ErrInvalidMessage) {
			t.Errorf("strict missing Stmt err = %v, want ErrInvalidMessage", err)
		}
		msg, err := NewReader(WithoutXSDValidation()).ReadString(doc)
		if err != nil {
			t.Fatalf("non-strict missing Stmt failed: %v", err)
		}
		if len(msg.Records) != 0 {
			t.Errorf("Records len = %d, want 0", len(msg.Records))
		}
	})

	t.Run("rejects_checksum_invalid_iban_in_xml", func(t *testing.T) {
		doc := `<?xml version="1.0"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr><MsgId>M1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr>
    <Stmt>
      <Id>S1</Id><CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
      <Acct><Id><IBAN>BE00000000000000</IBAN></Id></Acct>
    </Stmt>
  </BkToCstmrStmt>
</Document>`
		_, err := ParseString(doc)
		if !errors.Is(err, ErrInvalidIBAN) {
			t.Fatalf("invalid IBAN err = %v, want ErrInvalidIBAN", err)
		}
		// Ensure error text never leaks the raw IBAN value.
		if strings.Contains(err.Error(), "BE00000000000000") {
			t.Errorf("error leaked raw IBAN: %q", err.Error())
		}
	})

	t.Run("read_file_and_no_path_leak", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "secret-bank-export.xml")
		_, err := ParseFile(missing)
		if !errors.Is(err, ErrIO) {
			t.Fatalf("missing file err = %v, want ErrIO", err)
		}
		if strings.Contains(err.Error(), "secret-bank-export.xml") {
			t.Errorf("ReadFile error leaked path: %q", err.Error())
		}

		validPath := filepath.Join(dir, "ok.xml")
		doc := `<?xml version="1.0"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr><MsgId>M1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr>
    <Stmt>
      <Id>S1</Id><CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
      <Acct><Id><Othr><Id>ACCT-0001</Id></Othr></Id></Acct>
      <Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">0.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-03-10</Dt></Dt></Bal>
    </Stmt>
  </BkToCstmrStmt>
</Document>`
		if err := os.WriteFile(validPath, []byte(doc), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		msg, err := ParseFile(validPath)
		if err != nil {
			t.Fatalf("ParseFile failed: %v", err)
		}
		if len(msg.Records) != 1 || msg.Records[0].ID != "S1" {
			t.Errorf("unexpected parsed record from file")
		}
	})
}

func TestCustomDateLayoutAndFormatFilter(t *testing.T) {
	r := NewReader(
		WithFormats(FormatCamt053V02),
		WithDateLayout("2006/01/02"),
	)
	doc := `<?xml version="1.0"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr><MsgId>M1</MsgId><CreDtTm>2026/03/10</CreDtTm></GrpHdr>
    <Stmt>
      <Id>S1</Id><CreDtTm>2026/03/10</CreDtTm>
      <Acct><Id><Othr><Id>ACCT-0001</Id></Othr></Id></Acct>
      <Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">0.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026/03/09</Dt></Dt></Bal>
    </Stmt>
  </BkToCstmrStmt>
</Document>`
	msg, err := r.ReadString(doc)
	if err != nil {
		t.Fatalf("ReadString custom date layout failed: %v", err)
	}
	if msg.GroupHeader.CreatedOn.UTC() != time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC) {
		t.Errorf("CreatedOn = %v", msg.GroupHeader.CreatedOn)
	}

	// Unregistered format must fail.
	doc054 := `<?xml version="1.0"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.054.001.08">
  <BkToCstmrDbtCdtNtfctn><GrpHdr><MsgId>M1</MsgId><CreDtTm>2026/03/10</CreDtTm></GrpHdr></BkToCstmrDbtCdtNtfctn>
</Document>`
	if _, err := r.ReadString(doc054); !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("unregistered format err = %v, want ErrUnsupportedFormat", err)
	}
}

// TestPartialLimitsKeepTheOtherDefaults pins that a Limits literal may name one cap: every other
// field takes its value from DefaultLimits. A zero field used to mean no cap at all, and MaxBytes 0
// made every file too large.
func TestPartialLimitsKeepTheOtherDefaults(t *testing.T) {
	for name, set := range map[string]func(*Limits){
		"MaxBytes":              func(l *Limits) { l.MaxBytes = 4 << 20 },
		"MaxDepth":              func(l *Limits) { l.MaxDepth = 8 },
		"MaxElements":           func(l *Limits) { l.MaxElements = 50 },
		"MaxRecords":            func(l *Limits) { l.MaxRecords = 2 },
		"MaxEntries":            func(l *Limits) { l.MaxEntries = 2 },
		"MaxTransactionDetails": func(l *Limits) { l.MaxTransactionDetails = 2 },
		"MaxTextBytes":          func(l *Limits) { l.MaxTextBytes = 32 },
	} {
		given, want := Limits{}, DefaultLimits()
		set(&given)
		set(&want)
		if got := NewReader(WithLimits(given)).Limits(); got != want {
			t.Errorf("only %s set: Limits() = %+v, want %+v", name, got, want)
		}
	}
	if got, want := NewReader(WithLimits(Limits{MaxDepth: -1, MaxEntries: -5})).Limits(), DefaultLimits(); got != want {
		t.Errorf("negative fields: Limits() = %+v, want %+v", got, want)
	}

	// With only MaxBytes set the other caps hold: a document 5,000 elements deep is refused by
	// MaxDepth. With only MaxDepth set a file is read, from a string and from a reader.
	deep := `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02"><BkToCstmrStmt><GrpHdr><MsgId>1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr><SplmtryData>` +
		strings.Repeat("<a>", 5000) + strings.Repeat("</a>", 5000) + `</SplmtryData></BkToCstmrStmt></Document>`
	for name, limits := range map[string]Limits{"MaxBytes": {MaxBytes: 4 << 20}, "MaxDepth": {MaxDepth: 64}} {
		if _, err := NewReader(WithLimits(limits)).ReadString(deep); !errors.Is(err, ErrLimitExceeded) {
			t.Errorf("5,000 elements deep with only %s set: %v, want ErrLimitExceeded", name, err)
		}
	}
	shallow := `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02"><BkToCstmrStmt><GrpHdr><MsgId>1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr></BkToCstmrStmt></Document>`
	r := NewReader(WithLimits(Limits{MaxDepth: 64}), WithoutXSDValidation())
	if _, err := r.ReadString(shallow); err != nil {
		t.Errorf("a document with only MaxDepth set: %v", err)
	}
	if _, err := r.ReadReader(strings.NewReader(shallow)); err != nil {
		t.Errorf("a reader with only MaxDepth set: %v", err)
	}
}
