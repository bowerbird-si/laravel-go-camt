package camt

import "testing"

func FuzzParseBytes(f *testing.F) {
	seeds := []string{
		`<?xml version="1.0" encoding="UTF-8"?><Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02"><BkToCstmrStmt><GrpHdr><MsgId>M1</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr><Stmt><Id>S1</Id><CreDtTm>2026-03-10T10:00:00Z</CreDtTm><Acct><Id><Othr><Id>ACCT-0001</Id></Othr></Id></Acct><Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">10.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-03-10</Dt></Dt></Bal><Ntry><Amt Ccy="EUR">2.50</Amt><CdtDbtInd>DBIT</CdtDbtInd><Sts>BOOK</Sts><BkTxCd/></Ntry></Stmt></BkToCstmrStmt></Document>`,
		`<?xml version="1.0" encoding="UTF-8"?><Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.052.001.08"><BkToCstmrAcctRpt><GrpHdr><MsgId>M2</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr><Rpt><Id>R1</Id><CreDtTm>2026-03-10T10:00:00Z</CreDtTm><Acct><Id><Othr><Id>ACCT-0002</Id></Othr></Id></Acct></Rpt></BkToCstmrAcctRpt></Document>`,
		`<?xml version="1.0" encoding="UTF-8"?><Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.054.001.08"><BkToCstmrDbtCdtNtfctn><GrpHdr><MsgId>M3</MsgId><CreDtTm>2026-03-10T10:00:00Z</CreDtTm></GrpHdr><Ntfctn><Id>N1</Id><Acct><Id><Othr><Id>ACCT-0003</Id></Othr></Id></Acct></Ntfctn></BkToCstmrDbtCdtNtfctn></Document>`,
		`<!DOCTYPE a [<!ENTITY x "y">]><Document/>`,
		``,
		`<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02"><BkToCstmrStmt><GrpHdr><MsgId>X</MsgId><CreDtTm>bad</CreDtTm></GrpHdr></BkToCstmrStmt></Document>`,
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	r := NewReader(WithLimits(Limits{
		MaxBytes:              64 << 10,
		MaxDepth:              32,
		MaxElements:           5000,
		MaxRecords:            100,
		MaxEntries:            500,
		MaxTransactionDetails: 500,
		MaxTextBytes:          4096,
	}))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = r.ReadBytes(data)
	})
}

func FuzzParseIBAN(f *testing.F) {
	for _, s := range []string{"", "BE00000000000000", "NL00TEST0000000000", "IBAN BE00 0000 0000 0000"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		_, _ = ParseIBAN(raw)
	})
}

func FuzzParseMoney(f *testing.F) {
	f.Add("27.50", "EUR", "CRDT")
	f.Add("0.000", "CHF", "DBIT")
	f.Add("99999999999999999999", "JPY", "DBIT")
	f.Fuzz(func(t *testing.T, dec, ccy, ind string) {
		_, _ = ParseMoney(dec, ccy, CreditDebitIndicator(ind))
	})
}

func FuzzParseDate(f *testing.F) {
	for _, s := range []string{
		"", "2026-03-10", "2026-03-10Z", "2026-03-10T10:00:00Z", "2026-03-10t10:00:00.123456789+0530",
		"2026-03-10 10:00:00", " 2026-03-10\t", "2026-02-30", "2026-06-30T23:59:60Z", "2026-06-30T24:00:00Z",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		_, _ = ParseDate(raw)
	})
}
