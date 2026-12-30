# Threat model: `laravel-go-camt`

## 1. Assets and trust boundary

`laravel-go-camt` (and its Rust twin `laravel-rust-camt`) parses ISO 20022 CAMT XML bank messages (`camt.052`, `camt.053`, `camt.054`) supplied by external banks, treasury feeds, or user uploads. Every XML file, byte slice, string, or stream crosses an untrusted boundary into the parser.

Assets to protect:

- **Process availability** — No panics, unbounded memory growth, CPU exhaustion, or stack overflow on malformed, deeply nested, entity-expanding, or oversized XML inputs.
- **Financial data integrity** — Exact decimal money parsing with zero floating-point conversion, strict ISO 4217 currency subunit checks, overflow detection, strict calendar date/datetime validation, and ISO 13616 IBAN validation.
- **Privacy of financial data** — Parser errors omit raw XML text, account numbers, IBANs, balances, party names, and file paths. Financial domain models redact themselves in direct `fmt` formatting (`%v`, `%+v`, `%#v`) and `encoding/json` marshaling (including slices and JSON `slog` entries). Callers that need explicit output read the model fields or explicit string getters directly.

## 2. Testable input contract and limits

All parser entry points (`ReadBytes`, `ReadString`, `ReadReader`, `ReadFile`, and package-level `Parse*` helpers) enforce bounded resource limits, configurable via `WithLimits(Limits)`. A field left out of a `Limits` literal, or zero or negative, takes its value from `DefaultLimits()` when the reader is made, so every cap is in place for every document:

- **Default maximum input size (`MaxBytes`):** `16 MiB` (`16 * 1024 * 1024` bytes). Inputs exceeding the limit fail immediately with `ErrInputTooLarge` before buffering the rest of the stream.
- **Default maximum XML nesting depth (`MaxDepth`):** `64` open elements. Deeper nesting fails immediately with `ErrLimitExceeded` so recursive or pathological XML cannot exhaust stack or memory.
- **Default maximum XML elements (`MaxElements`):** `250,000` start elements per document. Prevents CPU and allocation denial-of-service from empty or repeated tags.
- **Default maximum records (`MaxRecords`):** `10,000` `<Rpt>`, `<Stmt>`, or `<Ntfctn>` records per message.
- **Default maximum entries (`MaxEntries`):** `100,000` `<Ntry>` entries across the message.
- **Default maximum transaction details (`MaxTransactionDetails`):** `200,000` `<TxDtls>` items across the message.
- **Default maximum text node length (`MaxTextBytes`):** `64 KiB` (`65,536` bytes) accumulated per text element, and the same for each attribute value (the limit is applied after references are resolved, so a reference cannot grow a value past it).
- **Linear time complexity:** Single streaming token pass over XML (`encoding/xml.Decoder` in strict mode with `Entity = map[string]string{}`); no backtracking regular expressions or quadratic scans. Each lookup of a child element scans that element's own children once; `proportion_test.go` parses entries, records, transaction details, unread elements and namespace declarations at n and 4n and fails when the larger takes more than ten times the smaller.

## 3. Threats and mitigations

### 3.1 XXE, DTD, and entity expansion ("billion laughs")

- **Threat:** Untrusted bank XML includes `<!DOCTYPE ...>`, `<!ENTITY ...>`, external DTD references, or nested entity expansions to read local files, trigger SSRF, or exhaust memory.
- **Mitigation:**
  - Reject any XML directive (`xml.Directive`, such as `<!DOCTYPE ...>` or `<!ENTITY ...>`) immediately with `ErrUnsafeXML`, regardless of whether strict schema validation is enabled or disabled.
  - Configure `encoding/xml.Decoder` with `Strict = true` and an empty `Entity` map (only the five predefined XML entities `&lt;`, `&gt;`, `&amp;`, `&apos;`, `&quot;` and numeric character references are permitted).
  - Never resolve external schemas, DTDs, or network resources; the pure-Go parser makes zero network calls and has no C/libxml2 bindings.
  - `encoding/xml` refuses the characters XML 1.0 keeps out of a document, raw or written as a reference, in element text, in CDATA sections and in attribute values; the reader checks the comments and the processing instructions, which it leaves open.
  - The root element must be the document's first element and the last: text before it (other than whitespace, a comment or a processing instruction), text after it and a second root element are `ErrInvalidXML`.
  - What XML 1.0 keeps out of a well-formed document is refused, as libxml2 refuses it: an XML declaration that is not first and once, `xml` as a target in another spelling, a processing instruction whose target is not followed by whitespace, `]]>` in character data, and an attribute named twice.

### 3.2 Resource exhaustion via deep nesting or high element counts

- **Threat:** Deeply nested XML elements or millions of repeated tags cause stack exhaustion, OOM, or CPU starvation.
- **Mitigation:**
  - Parse iteratively using a bounded token loop (`xml.Decoder.Token()`), tracking open depth against `Limits.MaxDepth`, total element count against `Limits.MaxElements`, record/entry/detail counts against their respective caps, and text accumulation against `Limits.MaxTextBytes`.
  - Wrap every `io.Reader` with an `io.LimitReader(r, MaxBytes+1)` so oversized streams fail fast with `ErrInputTooLarge`.

### 3.3 Character encoding confusion and NUL bytes

- **Threat:** Non-UTF-8 byte sequences, invalid XML control characters, or embedded NUL bytes cause silent data corruption or downstream injection.
- **Mitigation:**
  - The reader accepts UTF-8 by default and declared US-ASCII or ISO-8859-1. The input and the converted UTF-8 document must each fit the byte limit.
  - Use `xml.Decoder` in strict XML 1.0 mode, rejecting disallowed control characters and malformed markup with `ErrInvalidXML`.

### 3.4 Floating-point rounding and integer overflow in money parsing

- **Threat:** Converting decimal amounts through `float64` loses precision on large values or produces scientific notation (e.g. `1e-5`), corrupting financial amounts or signs.
- **Mitigation:**
  - Parse `<Amt Ccy="...">` strings purely as exact base-10 integers and fractional digits; zero `float64` operations exist in money parsing or representation.
  - Read the amount with the syntax of PHP's `DecimalMoneyParser` (`^(-)?(\d+)?\.?(\d+)?$`, a digit in it), upper-case the currency code as `Money\Currency` does, look it up in the 179-code table of `moneyphp/money` v4.10.0, round excess fractional digits half away from zero in exact base-10 arithmetic (matching `moneyphp/money`), and check for signed 128-bit overflow after rounding and sign handling. Nothing of the amount reaches an error message.
  - Apply `DBIT` negation directly to the exact integer amount, normalizing `-0` to `0`. PHP negates a debit through a float, which rounds amounts with more than 14 significant digits.

### 3.5 Invalid dates, datetimes, and IBANs

- **Threat:** Impossible calendar dates (`2026-02-30`), malformed timestamps, or syntactically invalid/mis-typed IBANs pass silently into accounting workflows.
- **Mitigation:**
  - Parse ISO 20022 date (`YYYY-MM-DD`) and datetime (`YYYY-MM-DDTHH:MM:SS[.fff][Z|±HH:MM]`) values by position on bytes, never with a regular expression or a recursive descent, validating calendar bounds and rejecting empty or impossible dates with `ErrInvalidDate`. The year is four digits, so every field is bounded; the leap second and `24:00:00` are placed on the moment they name.
  - Normalize an IBAN as `jschaedl/iban-validation` does for PHP, then validate it against the ISO 13616 country registry (country code, exact length, BBAN structure `n`/`a`/`c`) and the ISO 7064 mod-97-10 checksum (`== 1`), rejecting invalid values with `ErrInvalidIBAN`. The raw IBAN never reaches an error message.

### 3.6 Privacy leaks in errors and logs

- **Threat:** Parse failures or structured log statements record raw XML snippets, account IBANs, amounts, counterparty names, or local file paths in logs or error trackers.
- **Mitigation:**
  - Every `ParseError` exposes only the sentinel error, element/field name, and zero-based record/entry indices—never raw XML text, field values, or OS file paths. An element name the document chose is cut to 120 printable ASCII characters in `Error()`, and every other character becomes `?`: `encoding/xml` lets any non-ASCII character into a name, and a name can be as long as the document.
  - All financial domain types implement `fmt.Formatter` and `json.Marshaler` to emit redacted placeholders (`camt.<Type>{…}` and `"[CAMT data redacted]"`).

### 3.7 Path traversal in `ReadFile` / `ParseFile`

- **Threat:** Passing an unsanitized user-controlled path to `ReadFile` reads arbitrary local files.
- **Mitigation:**
  - Document that `ReadFile` and `ParseFile` are only for trusted local paths, and direct web applications to `ReadBytes` / `ReadReader` or `laravelcamt.Importer.ParseUpload`.
  - `ReadFile` omits the file path and OS error details from returned `ErrIO` errors.

### 3.8 Fuzzing

- **Requirement:** Provide Go native fuzz targets (`FuzzParseBytes`, `FuzzParseIBAN`, `FuzzParseMoney`, `FuzzParseDate`) with a committed seed corpus covering all three CAMT families (`camt.052`, `camt.053`, `camt.054`), malformed XML, DTD/XXE payloads, deep nesting, boundary amounts, IBAN strings, and ISO 8601 date texts, asserting no panics and bounded execution.

## Reader configuration

The reader accepts UTF-8 by default and declared US-ASCII or ISO-8859-1. The input and the converted UTF-8 document must each fit the byte limit. Additional currencies and BBAN patterns belong to one reader. They cannot replace built-in codes. Account checks still include the checksum.
