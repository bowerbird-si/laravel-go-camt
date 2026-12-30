# Security

Trust boundaries, XML resource limits, exact decimal guarantees, privacy redaction, and safe upload handling for untrusted ISO 20022 CAMT XML files.

## Trust boundary

Bank statements, account reports, and credit/debit notifications cross an untrusted boundary into your application whether they arrive via HTTP upload, SFTP drop, or message queue. Every entry point in `camt` and `laravelcamt` treats the XML input as hostile.

For the full engineering threat analysis, see the [Threat model](../design/threat-model.md). To report a vulnerability privately, see the [Security policy](../SECURITY.md).

## What the package enforces

### XXE and entity expansion protection

- Any XML directive (`<!DOCTYPE ...>` or `<!ENTITY ...>`) is rejected immediately with `ErrUnsafeXML`, even when `WithoutXSDValidation()` is enabled.
- The XML decoder runs in strict XML 1.0 mode with an empty custom entity map: only the five predefined XML entities and numeric character references are decoded.
- A character XML 1.0 keeps out of a document, given raw or through a reference such as `&#1;`, is refused in element text, in CDATA sections, in attribute values, in comments and in processing instructions.
- A document is read from its root element to its end: content before the root other than whitespace, a comment or a processing instruction, and content after it, is refused. The XML declaration comes first and once, `xml` in another spelling is no target, a processing instruction has whitespace after its target, an attribute is named once per element, and a comment holds no `--`, as libxml2 enforces for PHP.
- Like PHP with libxml2 2.9.14, the reader accepts an XML 1.1 declaration under XML 1.0 rules. NEL (U+0085) and LS (U+2028) remain ordinary characters. Libxml2 also emits a version warning.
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
| `MaxTextBytes` | `64 KiB` (`64 << 10`) per element text and per attribute value | `ErrLimitExceeded` |

Every cap is in place for every document. A field left out of a `camt.Limits` literal, or set to zero or to a negative number, keeps its value from `DefaultLimits()`, so `camt.WithLimits(camt.Limits{MaxEntries: 200_000})` raises one cap and leaves the others as they are. There is no unlimited mode: to allow more than a default, set a large number.

Streams passed to `ReadReader` or `Importer.ParseUpload` are wrapped with `io.LimitReader(r, MaxBytes+1)` so oversized uploads fail before full buffering. The parser works on one token at a time and never recurses into the document, so nesting is bounded by `MaxDepth` alone and the work grows with the number of elements: `proportion_test.go` parses entries, records, transaction details, unread elements and namespace declarations at n and 4n and fails when the larger takes more than ten times the smaller.

### Financial integrity

- Monetary amounts are parsed with exact base-10 integer arithmetic into signed 128-bit ISO 4217 minor units (`Money`). No floating-point math is used.
- Overflow, unknown currencies, and malformed decimal strings return `ErrInvalidAmount`. The currency table is the 179-code list of `moneyphp/money` v4.10.0.
- Dates are ISO 8601 only, and an impossible date such as `2026-02-30` is `ErrInvalidDate` where PHP moves it to a later day.
- IBANs are checked against the 89 countries of the ISO 13616 registry (length and BBAN structure) and the ISO 7064 mod-97-10 checksum (`ErrInvalidIBAN`).

### Privacy redaction

- `ParseError.Error()` reports only the sentinel cause, an element and field name, and zero-based record/entry indices. It never repeats a value from the statement: not an amount, an IBAN, a date, a name or the text of the XML, and not a local file path.
- An element name the document chose is all a message can repeat of the document. It is cut to 120 printable ASCII characters and every other character becomes `?`, so a crafted document can put neither statement data nor a fake log line into an error.
- Financial domain types implement `fmt.Formatter` and `json.Marshaler` to emit redacted placeholders (`camt.<Type>{…}` and `"[CAMT data redacted]"`), preventing accidental disclosure in `fmt` or JSON `slog` logs.

## What your application must still do

- **Validate file paths:** Never pass user-controlled paths to `ReadFile` or `ParseFile`. For web uploads, use `laravelcamt.Importer.ParseUpload(*web.Upload)` or pass already-opened readers to `ReadReader`.
- **Authenticate and authorize uploads:** Enforce authentication, authorization, CSRF protection, and HTTP request body size limits on upload routes.
- **Avoid reflection-based debug dumpers on parsed models:** Redaction covers `fmt` formatting and `encoding/json`; reflection-based dumpers that walk exported struct fields directly can still expose financial values.
- **Keep synthetic data in tests:** Never commit real customer bank statements, valid customer IBANs, or live account exports to repositories.
- **Keep validation on by default:** Call `WithoutXSDValidation()` only for a feed whose deviations you have inspected.
- The reader accepts UTF-8 by default and declared US-ASCII or ISO-8859-1. The input and the converted UTF-8 document must each fit the byte limit. Pass the original bytes. If you transcode first, update or remove the encoding declaration. Unsupported encodings and malformed XML display `malformed CAMT XML`.

## Fuzzing

The repository ships native Go fuzz targets (`FuzzParseBytes`, `FuzzParseIBAN`, `FuzzParseMoney`, `FuzzParseDate`) with committed seed corpora under `testdata/fuzz/`. Run them locally with:

```shellscript
go test -fuzz=FuzzParseBytes -fuzztime=30s .
```
