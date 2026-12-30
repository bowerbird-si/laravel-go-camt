package camt

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

// Each test parses the same shape at n and at 4n and fails when the larger
// document takes more than ten times the smaller one. A loop that scans a
// whole list once per item would take about sixteen times longer.

const (
	proportionHead = `<?xml version="1.0" encoding="UTF-8"?><Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02"><BkToCstmrStmt><GrpHdr><MsgId>EXAMPLE-MESSAGE</MsgId><CreDtTm>2026-06-15T10:00:00Z</CreDtTm></GrpHdr>`
	proportionTail = `</BkToCstmrStmt></Document>`
	proportionAcct = `<Acct><Id><Othr><Id>EXAMPLE-ACCOUNT</Id></Othr></Id></Acct>`
	proportionBal  = `<Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-06-15</Dt></Dt></Bal>`
	proportionNtry = `<Ntry><Amt Ccy="EUR">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BkTxCd><Prtry><Cd>T</Cd></Prtry></BkTxCd></Ntry>`
	proportionTx   = `<TxDtls><Refs><EndToEndId>EXAMPLE-REFERENCE</EndToEndId></Refs><RltdPties><Cdtr><Nm>Jane Van Placeholder</Nm></Cdtr></RltdPties><RmtInf><Ustrd>Invoice EXAMPLE-1</Ustrd></RmtInf></TxDtls>`
)

func proportionStatement(body string) string {
	return `<Stmt><Id>EXAMPLE-STATEMENT</Id><CreDtTm>2026-06-15T10:00:00Z</CreDtTm>` + proportionAcct + proportionBal + body + `</Stmt>`
}

func entriesDocument(entries int) string {
	return proportionHead + proportionStatement(strings.Repeat(proportionNtry, entries)) + proportionTail
}

func recordsDocument(records int) string {
	return proportionHead + strings.Repeat(proportionStatement(strings.Repeat(proportionNtry, 2)), records) + proportionTail
}

func detailsDocument(details int) string {
	entry := strings.Replace(proportionNtry, "</Ntry>", "<NtryDtls>"+strings.Repeat(proportionTx, details)+"</NtryDtls></Ntry>", 1)
	return proportionHead + proportionStatement(entry) + proportionTail
}

// extrasDocument has one entry that holds `extras` elements the reader never asks for.
func extrasDocument(extras int) string {
	entry := strings.Replace(proportionNtry, "<Amt ", strings.Repeat("<X><Y>1</Y></X>", extras)+"<Amt ", 1)
	return proportionHead + proportionStatement(entry) + proportionTail
}

// attributesDocument has `attributes` namespace declarations on the root element.
func attributesDocument(attributes int) string {
	var declarations strings.Builder
	for i := range attributes {
		fmt.Fprintf(&declarations, ` xmlns:p%d="urn:example:%d"`, i, i)
	}
	head := strings.Replace(proportionHead, " xmlns=", " "+declarations.String()+" xmlns=", 1)
	return head + proportionStatement(strings.Repeat(proportionNtry, 50)) + proportionTail
}

func fastestOfThree(t *testing.T, reader *Reader, doc string, check func(*Message)) time.Duration {
	t.Helper()
	best := time.Duration(math.MaxInt64)
	for range 3 {
		start := time.Now()
		msg, err := reader.ReadString(doc)
		best = min(best, time.Since(start))
		if err != nil {
			t.Fatalf("ReadString: %v", err)
		}
		check(msg)
	}
	return best
}

func growsInProportion(t *testing.T, name string, reader *Reader, small, large string, check func(*Message)) {
	t.Helper()
	smallTime := fastestOfThree(t, reader, small, check)
	largeTime := fastestOfThree(t, reader, large, check)
	ratio := float64(largeTime) / math.Max(float64(smallTime), float64(time.Millisecond))
	if ratio >= 10 {
		t.Errorf("%s: 4n took %v against %v for n, %.1f times more", name, largeTime, smallTime, ratio)
	}
}

func entriesOf(msg *Message) []*Entry {
	var entries []*Entry
	for _, record := range msg.Records {
		for i := range record.Entries {
			entries = append(entries, &record.Entries[i])
		}
	}
	return entries
}

func TestWorkGrowsWithTheDocument(t *testing.T) {
	t.Run("entries", func(t *testing.T) {
		growsInProportion(t, "entries", NewReader(), entriesDocument(2_000), entriesDocument(8_000), func(msg *Message) {
			if len(entriesOf(msg))%2_000 != 0 {
				t.Fatalf("entries = %d", len(entriesOf(msg)))
			}
		})
	})
	t.Run("records", func(t *testing.T) {
		growsInProportion(t, "records", NewReader(), recordsDocument(500), recordsDocument(2_000), func(msg *Message) {
			if len(msg.Records)%500 != 0 {
				t.Fatalf("records = %d", len(msg.Records))
			}
		})
	})
	t.Run("transaction_details", func(t *testing.T) {
		growsInProportion(t, "details", NewReader(), detailsDocument(2_000), detailsDocument(8_000), func(msg *Message) {
			details := msg.Records[0].Entries[0].TransactionDetails
			if len(details)%2_000 != 0 || details[len(details)-1].RemittanceInformation == nil {
				t.Fatalf("details = %d", len(details))
			}
		})
	})
	t.Run("elements_nobody_reads", func(t *testing.T) {
		// Structural validation refuses an element it does not know, so this runs without it.
		growsInProportion(t, "extras", NewReader(WithoutXSDValidation()), extrasDocument(2_000), extrasDocument(8_000), func(msg *Message) {
			entry := msg.Records[0].Entries[0]
			if len(msg.Records[0].Entries) != 1 || entry.Amount.Amount().Int64() != 100 {
				t.Fatalf("entries = %d, amount = %d", len(msg.Records[0].Entries), entry.Amount.Amount().Int64())
			}
		})
	})
	t.Run("namespace_declarations", func(t *testing.T) {
		growsInProportion(t, "attributes", NewReader(), attributesDocument(500), attributesDocument(2_000), func(msg *Message) {
			if len(msg.Records[0].Entries) != 50 {
				t.Fatalf("entries = %d", len(msg.Records[0].Entries))
			}
		})
	})
}
