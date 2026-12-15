# Getting started

Install `laravel-go-camt` in a Go 1.27 or newer project, parse your first ISO 20022 CAMT XML message with the core package, and register the Laravel for Go upload adapter.

## Prerequisites

- Go 1.27 or newer
- Laravel for Go `v0.3.0` (only when importing `laravelcamt`)

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-camt
```

## Parse a CAMT XML string

The core package requires no framework and uses only the Go standard library. Pass XML bytes, a string, or an `io.Reader` to `camt.ParseString`, `camt.ParseBytes`, or `camt.ParseReader`.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-camt"
)

func main() {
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
}
```

Output:

```text
camt.053.001.02 -27.50 EUR
```

## Register with Laravel for Go

Register `laravelcamt.New` in `laravel.Options.Packages` so request handlers can resolve `*laravelcamt.Importer` via `laravelcamt.From(r)` and parse multipart `*web.Upload` values directly.

```go
limits := camt.DefaultLimits()
limits.MaxBytes = 4 << 20

opts := laravel.Options{
	Packages: []laravel.Package{
		laravelcamt.New(laravelcamt.Config{
			Limits: &limits,
		}),
	},
}
```

Inside a handler, call `laravelcamt.From(r).ParseUpload(form.Statement)` before the request returns. See [Cookbook](cookbook.md#import-camt-uploads-in-a-laravel-route) for a complete route handler with error mapping.

## Next

- Explore all 12 formats, `Money`, `IBAN`, and domain structs in [Formats and models](formats-and-models.md).
- Build reconciliation and notification workflows in [Cookbook](cookbook.md).
- Review XML limits and privacy redaction in [Security](security.md).
