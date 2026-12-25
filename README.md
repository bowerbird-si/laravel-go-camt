# laravel-go-camt

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-camt/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-camt/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-camt) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-camt/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20145%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`genkgo/camt`](https://github.com/genkgo/camt): parse ISO 20022 CAMT (camt.052, camt.053, camt.054) bank messages into statements, entries, and transaction details.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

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
| full | 38 | 33 | 5 | 0 | 145 | 2026-12-25 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-camt/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Exact decimal money (no floats):** `camt.Money` parses amounts with exact base-10 integer arithmetic into signed `int64` ISO 4217 minor units, with the amount syntax and the 179 currency codes of PHP's `moneyphp/money`. Debit (`DBIT`) negation flips the sign exactly where PHP's `MoneyFactory` multiplies through a float, which rounds amounts with more than 14 significant digits. An empty amount is an error where PHP, with validation off, returns zero.
- **Structural validation in pure Go:** PHP validates documents with libxml2 against the bundled ISO 20022 XSD files. Strict mode checks the required elements and value formats for all 12 CAMT versions in pure Go, without the XSD files or a C library. It never refuses a document the XSD accepts, except a `camt.052` or `camt.053` record of the `.001.08` formats without `<CreDtTm>`, which PHP's own decoders cannot read, and a `LastPgInd` with whitespace around its value, which the XSD reads but strict mode refuses ([#6](https://github.com/bowerbird-si/laravel-go-camt/issues/6)). It does not check the order of elements, the number of times an element may repeat, maximum text lengths, every lexical form, or that an amount is not negative, so a document PHP rejects with an XSD error may parse. `WithoutXSDValidation()` turns it off, matching PHP.
- **Built-in IBAN validation:** Replaces `jschaedl/iban-validation` with the same 89 registered countries (length, BBAN structure, and mod-97 checksum) and the same normalisation: a leading `IBAN` and separators such as spaces and dashes are dropped.
- **ISO 8601 dates only:** `camt.ParseDate` accepts ISO dates and date-times and refuses impossible dates such as `2026-02-30`; PHP's `DateTimeImmutable` accepts many formats and moves an impossible date to a later day.
- **Untrusted XML hardening:** Rejects every `<!DOCTYPE ...>` and `<!ENTITY ...>` directive, every entity reference but XML's five predefined ones and character references, characters XML 1.0 forbids, content outside the root element, and markup that is not well-formed (an XML declaration that is not first, a repeated attribute, a processing instruction without whitespace after its target). UTF-8 input only: PHP also reads other declared encodings. `Limits` bound XML bytes, element depth, element count, text and attribute length, records, entries, and transaction details.
- **Errors carry no statement values:** PHP's exception messages quote the IBAN or amount that failed; a `ParseError` names the rule and the element only.
- **Stateless concurrent `Reader`:** The matched format is returned on `Message.MessageFormat` so a single `Reader` can be shared safely across goroutines.
- **Privacy redaction:** Financial domain structs implement `fmt.Formatter` and `json.Marshaler` to emit redacted placeholders, so a `Message` or `Entry` cannot be printed or marshalled into a log by accident.

See [Migrating from PHP](docs/migrating-from-php.md) for the complete API mapping table.

## Installation and configuration

Install the module with `go get github.com/bowerbird-si/laravel-go-camt`. Import `github.com/bowerbird-si/laravel-go-camt` for the zero-dependency core parser, or `github.com/bowerbird-si/laravel-go-camt/laravelcamt` to register the upload importer in Laravel for Go.

See the [guide](docs/index.md) for configuration options, cookbook recipes, and security guidance.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-camt` | `go.laravel.com` v0.5.0 | v0.5.0 | v0.5.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
38 tests · 145 PHP fixtures · 4 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-camt`](https://github.com/bowerbird-si/laravel-rust-camt): the Rust version of this package.
- [`laravel-go-coda`](https://github.com/bowerbird-si/laravel-go-coda): parse Belgian CODA bank statement files.
- [`laravel-go-sepa-xml`](https://github.com/bowerbird-si/laravel-go-sepa-xml): generate ISO 20022 SEPA XML payment initiation files.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [genkgo/camt](https://github.com/genkgo/camt). Its licence notice is in [NOTICE](NOTICE),
with those of [moneyphp/money](https://github.com/moneyphp/money) and
[jschaedl/iban-validation](https://github.com/jschaedl/iban-validation), whose ISO 4217 and IBAN
registry data the built-in tables reproduce.

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
