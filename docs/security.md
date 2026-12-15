# Security

Trust boundaries, XML resource limits, exact decimal guarantees, privacy redaction, and safe upload handling for untrusted ISO 20022 CAMT XML files.

## Trust boundary

Bank statements, account reports, and credit/debit notifications cross an untrusted boundary into your application whether they arrive via HTTP upload, SFTP drop, or message queue. Every entry point in `camt` and `laravelcamt` treats the XML input as hostile.

For the full engineering threat analysis, see the [Threat model](../design/threat-model.md). To report a vulnerability privately, see the [Security policy](../SECURITY.md).

## What the package enforces

### XXE and entity expansion protection

- Any XML directive (`<!DOCTYPE ...>` or `<!ENTITY ...>`) is rejected immediately with `ErrUnsafeXML`, even when `WithoutXSDValidation()` is enabled.
- The XML decoder runs in strict XML 1.0 mode with an empty custom entity map: only the five predefined XML entities and numeric character references are decoded.
- Zero external schema fetches, zero network calls, and zero C/libxml2 bindings exist in the package.

### Bounded resource limits

All entry points enforce `Limits` during a single iterative token pass:

| Limit field | Default | Sentinel on breach |
| --- | --- | --- |
| `MaxBytes` | `16 MiB` (`16 << 20`) | `ErrInputTooLarge` |
| `MaxDepth` | `64` open elements | `ErrLimitExceeded` |
| `MaxElements` | `250,000` start elements | `ErrLimitExceeded` |
| `MaxRecords` | `10,000` records | `ErrLimitExceeded` |
| `MaxEntries` | `100,000` entries | `ErrLimitExceeded` |
| `MaxTransactionDetails` | `200,000` details | `ErrLimitExceeded` |
| `MaxTextBytes` | `64 KiB` (`64 << 10`) per element | `ErrLimitExceeded` |

Streams passed to `ReadReader` or `Importer.ParseUpload` are wrapped with `io.LimitReader(r, MaxBytes+1)` so oversized uploads fail before full buffering.

### Financial integrity

- Monetary amounts are parsed with exact base-10 integer arithmetic into `int64` ISO 4217 minor units (`Money`). No floating-point math is used.
- Overflow, unknown currencies, and non-zero excess fractional digits return `ErrInvalidAmount`.
- Dates validate calendar bounds strictly (`ErrInvalidDate`).
- IBANs verify ISO 13616 country lengths and ISO 7064 mod-97-10 checksums (`ErrInvalidIBAN`).

### Privacy redaction

- `ParseError.Error()` reports only the sentinel cause, XML element/field name, and zero-based record/entry indices—never raw XML text, IBANs, balances, counterparty names, or local file paths.
- Financial domain types implement `fmt.Formatter` and `json.Marshaler` to emit redacted placeholders (`camt.<Type>{…}` and `"[CAMT data redacted]"`), preventing accidental disclosure in `fmt` or JSON `slog` logs.

## What your application must still do

- **Validate file paths:** Never pass user-controlled paths to `ReadFile` or `ParseFile`. For web uploads, use `laravelcamt.Importer.ParseUpload(*web.Upload)` or pass already-opened readers to `ReadReader`.
- **Authenticate and authorize uploads:** Enforce authentication, authorization, CSRF protection, and HTTP request body size limits on upload routes.
- **Avoid reflection-based debug dumpers on parsed models:** Redaction covers `fmt` formatting and `encoding/json`; reflection-based dumpers that walk exported struct fields directly can still expose financial values.
- **Keep synthetic data in tests:** Never commit real customer bank statements, valid customer IBANs, or live account exports to repositories.

## Fuzzing

The repository ships native Go fuzz targets (`FuzzParseBytes`, `FuzzParseIBAN`, `FuzzParseMoney`) with committed seed corpora under `testdata/fuzz/`. Run them locally with:

```shellscript
go test -fuzz=FuzzParseBytes -fuzztime=30s .
```
