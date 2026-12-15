# laravel-go-camt

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-camt/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-camt/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://github.com/bowerbird-si/laravel-go-camt/blob/main/docs/index.md) [![PHP parity: partial](https://img.shields.io/badge/parity-partial%20%C2%B7%200%20fixtures-yellow?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`genkgo/camt`](https://github.com/genkgo/camt): parse ISO 20022 CAMT (camt.052, camt.053, camt.054) bank messages into statements, entries, and transaction details.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-camt
```

```go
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
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [genkgo/camt](https://github.com/genkgo/camt) 2.11.0 (commit `96ffa7613d0d`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| partial | 1 | 0 | 0 | 1 | 0 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-camt/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Exact decimal money (no floats):** `camt.Money` parses amounts purely with exact base-10 integer arithmetic into signed `int64` ISO 4217 minor units instead of PHP's `(float) $amount * -1` debit negation.
- **Pure-Go structural validation:** Strict mode validates the ISO 20022 CAMT message contract directly in pure Go rather than invoking `libxml2` XSD files, avoiding C dependencies and external schema lookups.
- **Bounded XML limits and XXE rejection:** Every parse enforces `Limits` (bytes, depth, elements, records, entries, transaction details, text size) and unconditionally rejects `<!DOCTYPE>` and `<!ENTITY>` directives with `ErrUnsafeXML`.
- **Stateless concurrent `Reader`:** The matched format is returned on `Message.MessageFormat` so a single `Reader` can be shared safely across goroutines.
- **Privacy redaction:** Financial domain structs implement `fmt.Formatter` and `json.Marshaler` to emit redacted placeholders, and `ParseError` omits raw XML text, identifiers, and file paths.

See [Migrating from PHP](docs/migrating-from-php.md) for the complete API mapping table.

## Installation and configuration

Install the module with `go get github.com/bowerbird-si/laravel-go-camt`. Import `github.com/bowerbird-si/laravel-go-camt` for the zero-dependency core parser, or `github.com/bowerbird-si/laravel-go-camt/laravelcamt` to register the upload importer in Laravel for Go.

See the [guide](docs/index.md) for configuration options, cookbook recipes, and security guidance.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-camt` | `go.laravel.com` v0.3.0 | v0.3.0 | v0.3.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
23 tests · 0 PHP fixtures · 3 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-camt`](https://github.com/bowerbird-si/laravel-rust-camt): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [genkgo/camt](https://github.com/genkgo/camt). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
