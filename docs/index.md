# laravel-go-camt

Go port of [`genkgo/camt`](https://github.com/genkgo/camt): parse ISO 20022 CAMT (`camt.052`, `camt.053`, `camt.054`) XML bank messages into reports, statements, notifications, entries, and transaction details.

The root `camt` package depends only on the Go standard library. It enforces bounded XML parsing limits, represents money as exact ISO 4217 minor units without floats, validates IBANs natively, and redacts financial values in `fmt` and JSON output. The `laravelcamt` subpackage integrates the reader with Laravel for Go file uploads.

| If you want to… | Read |
| --- | --- |
| Install the package and parse your first CAMT XML file or Laravel upload | [Getting started](getting-started.md) |
| Inspect supported CAMT versions, reader options, money, IBAN, and models | [Formats and models](formats-and-models.md) |
| Follow end-to-end reconciliation, upload, and remittance recipes | [Cookbook](cookbook.md) |
| Map `genkgo/camt` PHP calls and review deliberate differences | [Migrating from PHP](migrating-from-php.md) |
| Diagnose parse errors, limits, and redacted output | [Troubleshooting](troubleshooting.md) |
| Review XML threat boundaries, parser limits, and privacy controls | [Security](security.md) |

The [parity matrix](../parity.toml) tracks every upstream ability against PHP-generated conformance fixtures.

Community package, not affiliated with Laravel.
