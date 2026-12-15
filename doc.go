// Package camt is a Go port of genkgo/camt: parse ISO 20022 CAMT (camt.052,
// camt.053, camt.054) bank messages into statements, entries, and transaction
// details.
//
// The core package uses only the Go standard library, enforces bounded XML
// parsing limits, parses monetary amounts with exact decimal arithmetic (no
// floating-point math), validates ISO 13616 IBANs natively, and redacts
// financial models in fmt and JSON output.
//
// For Laravel for Go upload integration, import subpackage
// github.com/bowerbird-si/laravel-go-camt/laravelcamt.
//
// Community package, not affiliated with Laravel.
package camt
