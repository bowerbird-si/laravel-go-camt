package camt_test

import (
	"math/big"
	"testing"

	"github.com/bowerbird-si/laravel-go-camt"
)

func reconcileStatement(xmlDoc string) (opening, netEntries, closing *big.Int, balanced bool, err error) {
	msg, err := camt.ParseString(xmlDoc)
	if err != nil {
		return nil, nil, nil, false, err
	}
	if len(msg.Records) == 0 {
		return nil, nil, nil, false, camt.ErrInvalidMessage
	}
	opening, netEntries, closing = new(big.Int), new(big.Int), new(big.Int)
	stmt := msg.Records[0]
	for _, bal := range stmt.Balances {
		switch bal.Type {
		case camt.BalanceOpening:
			opening = bal.Amount.Amount()
		case camt.BalanceClosing:
			closing = bal.Amount.Amount()
		}
	}
	for entry := range msg.Entries() {
		netEntries.Add(netEntries, entry.Amount.Amount())
	}
	return opening, netEntries, closing, new(big.Int).Add(opening, netEntries).Cmp(closing) == 0, nil
}

func collectReferences(xmlDoc string) ([]string, error) {
	msg, err := camt.ParseString(xmlDoc)
	if err != nil {
		return nil, err
	}
	var refs []string
	for entry := range msg.Entries() {
		for _, detail := range entry.TransactionDetails {
			rmt := detail.RemittanceInformation
			if rmt == nil {
				continue
			}
			for _, strd := range rmt.StructuredBlocks {
				if strd.CreditorReferenceInformation != nil && strd.CreditorReferenceInformation.Ref != nil {
					refs = append(refs, *strd.CreditorReferenceInformation.Ref)
				}
			}
			for _, ustrd := range rmt.UnstructuredBlocks {
				refs = append(refs, ustrd.Message)
			}
		}
	}
	return refs, nil
}

func parseStrictV08(xmlDoc string) (*camt.Message, error) {
	limits := camt.DefaultLimits()
	limits.MaxBytes = 2 << 20
	limits.MaxEntries = 5_000

	reader := camt.NewReader(
		camt.WithFormats(camt.FormatCamt053V08),
		camt.WithLimits(limits),
		camt.WithDateLayout("2006/01/02"),
	)
	return reader.ReadString(xmlDoc)
}

func TestCookbookRecipes(t *testing.T) {
	stmtXML := `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr><MsgId>MSG-RECON-1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr>
    <Stmt>
      <Id>STMT-RECON-1</Id>
      <CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
      <Acct><Id><Othr><Id>ACCT-0001</Id></Othr></Id></Acct>
      <Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-03-09</Dt></Dt></Bal>
      <Bal><Tp><CdOrPrtry><Cd>CLBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">72.50</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-03-10</Dt></Dt></Bal>
      <Ntry><Amt Ccy="EUR">27.50</Amt><CdtDbtInd>DBIT</CdtDbtInd><Sts>BOOK</Sts><BkTxCd/></Ntry>
    </Stmt>
  </BkToCstmrStmt>
</Document>`

	op, net, cl, balanced, err := reconcileStatement(stmtXML)
	if err != nil {
		t.Fatalf("reconcileStatement: %v", err)
	}
	if op.Int64() != 10000 || net.Int64() != -2750 || cl.Int64() != 7250 || !balanced {
		t.Fatalf("unexpected reconciliation: op=%d net=%d cl=%d balanced=%v", op, net, cl, balanced)
	}

	ntfXML := `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.054.001.08">
  <BkToCstmrDbtCdtNtfctn>
    <GrpHdr><MsgId>MSG-RMT-1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr>
    <Ntfctn>
      <Id>NTF-RMT-1</Id>
      <Acct><Id><Othr><Id>ACCT-0001</Id></Othr></Id></Acct>
      <Ntry>
        <Amt Ccy="EUR">10.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts><Cd>BOOK</Cd></Sts><BkTxCd/>
        <NtryDtls><TxDtls><RmtInf>
          <Ustrd>Invoice 0001</Ustrd>
          <Strd><CdtrRefInf><Ref>RF0000000001</Ref></CdtrRefInf></Strd>
        </RmtInf></TxDtls></NtryDtls>
      </Ntry>
    </Ntfctn>
  </BkToCstmrDbtCdtNtfctn>
</Document>`

	refs, err := collectReferences(ntfXML)
	if err != nil {
		t.Fatalf("collectReferences: %v", err)
	}
	if len(refs) != 2 || refs[0] != "RF0000000001" || refs[1] != "Invoice 0001" {
		t.Fatalf("unexpected refs: %v", refs)
	}

	v08XML := `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08">
  <BkToCstmrStmt>
    <GrpHdr><MsgId>MSG-V08-1</MsgId><CreDtTm>2026/03/10</CreDtTm></GrpHdr>
    <Stmt>
      <Id>STMT-V08-1</Id>
      <CreDtTm>2026/03/10</CreDtTm>
      <Acct><Id><Othr><Id>ACCT-0001</Id></Othr></Id></Acct>
      <Bal><Tp><CdOrPrtry><Cd>CLBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">0.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026/03/10</Dt></Dt></Bal>
    </Stmt>
  </BkToCstmrStmt>
</Document>`

	msg, err := parseStrictV08(v08XML)
	if err != nil {
		t.Fatalf("parseStrictV08: %v", err)
	}
	if msg.MessageFormat != camt.FormatCamt053V08 {
		t.Fatalf("MessageFormat = %v, want camt.053.001.08", msg.MessageFormat)
	}
}
