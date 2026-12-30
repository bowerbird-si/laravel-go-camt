# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-30

Requires `go.laravel.com` v0.7.0.

### Added

- Register extra currencies and IBAN countries per reader.
- Read a leading plus on XML amounts and allow a missing record creation time in .001.08.

### Changed

- **Breaking:** the reader honors declared ISO-8859-1 and US-ASCII and refuses unsupported encodings. XML syntax failures display `malformed CAMT XML`.
- **Breaking:** strict mode checks group header order, counts and text lengths, copy codes and ISO date syntax on creation times, periods, balances and entries.
- **Breaking:** `Money.Amount()` returns a fresh `*big.Int`. Amounts now fit the same signed 128-bit range as the Rust reader.

### Migration from 0.2

Replace `total += m.Amount()` with `total.Add(total, m.Amount())` using `total := new(big.Int)` from `math/big`.
Use `errors.Is(err, camt.ErrInvalidXML)` for syntax failures and `camt.WithoutXSDValidation()` for nonstandard feeds.

## [0.2.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.5.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.5.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-camt v0.1.0
    go.laravel.com v0.5.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-camt@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-camt v0.2.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-25

### Added

- `github.com/bowerbird-si/laravel-go-camt`, a framework-free parser for ISO 20022 CAMT
  bank-to-customer messages: `camt.052` account reports, `camt.053` statements and `camt.054`
  notifications, in the 12 versions `genkgo/camt` 2.11.0 reads. `Reader.ReadString`,
  `Reader.ReadBytes`, `Reader.ReadReader` and `Reader.ReadFile` give a `Message` with its group
  header, records, balances, entries and transaction details, as PHP does.
- `Money` in exact `int64` minor units, `IBAN` (ISO 13616 registry, BBAN structure and mod-97),
  `ParseDate` (ISO 8601) and `WithDateLayout` (a Go time layout).
- Structural validation in place of the ISO 20022 XSD files: namespaces, root containers, required
  elements and value formats. `WithoutXSDValidation()` turns it off, as in PHP.
- `Limits` on XML bytes, nesting depth, element count, text size, records, entries and transaction
  details, for untrusted files. A field left out of a `Limits` literal keeps its default.
- `laravelcamt`, the adapter for Laravel for Go 0.5: `laravelcamt.New`, `laravelcamt.From` and
  `Importer.ParseUpload` for uploaded files.
- Errors that name the rule and the element and never repeat a value from the statement.
