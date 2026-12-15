package camt_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-camt"
)

func ExampleParseString() {
	xmlDoc := `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <GrpHdr>
      <MsgId>MSG-053-0001</MsgId>
      <CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
    </GrpHdr>
    <Stmt>
      <Id>STMT-0001</Id>
      <CreDtTm>2026-03-10T10:00:00Z</CreDtTm>
      <Acct>
        <Id>
          <Othr>
            <Id>ACCT-0001</Id>
          </Othr>
        </Id>
      </Acct>
      <Bal>
        <Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp>
        <Amt Ccy="EUR">100.00</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <Dt><Dt>2026-03-09</Dt></Dt>
      </Bal>
      <Ntry>
        <Amt Ccy="EUR">27.50</Amt>
        <CdtDbtInd>DBIT</CdtDbtInd>
        <Sts>BOOK</Sts>
        <BkTxCd/>
      </Ntry>
    </Stmt>
  </BkToCstmrStmt>
</Document>`

	msg, err := camt.ParseString(xmlDoc)
	if err != nil {
		panic(err)
	}
	entry := msg.AllEntries()[0]
	fmt.Printf("%s %s %s\n", msg.MessageFormat.MsgID(), entry.Amount.DecimalString(), entry.Amount.Currency())
	// Output:
	// camt.053.001.02 -27.50 EUR
}
