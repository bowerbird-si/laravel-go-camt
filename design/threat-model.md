# Threat model: `laravel-go-camt`

## 1. Assets and trust boundary

`laravel-go-camt` (and its Rust twin `laravel-rust-camt`) parses ISO 20022 CAMT XML bank messages (`camt.052`, `camt.053`, `camt.054`) supplied by external banks, treasury feeds, or user uploads. Every XML file, byte slice, string, or stream crosses an untrusted boundary into the parser.

Assets to protect:

- **Process availability** — No panics, unbounded memory growth, CPU exhaustion, or stack overflow on malformed, deeply nested, entity-expanding, or oversized XML inputs.
- **Financial data integrity** — Exact decimal money parsing with zero floating-point conversion, strict ISO 4217 currency subunit checks, overflow detection, strict calendar date/datetime validation, and ISO 13616 IBAN validation.
- **Privacy of financial data** — Parser errors omit raw XML text, account numbers, IBANs, balances, party names, and file paths. Financial domain models redact themselves in direct `fmt` formatting (`%v`, `%+v`, `%#v`) and `encoding/json` marshaling (including slices and JSON `slog` entries). Callers that need explicit output read the model fields or explicit string getters directly.

## 2. Testable input contract and limits

All parser entry points (`ReadBytes`, `ReadString`, `ReadReader`, `ReadFile`, and package-level `Parse*` helpers) enforce bounded resource limits, configurable via `WithLimits(Limits)`:

- **Default maximum input size (`MaxBytes`):** `16 MiB` (`16 * 1024 * 1024` bytes). Inputs exceeding the limit fail immediately with `ErrInputTooLarge` before buffering the rest of the stream.
- **Default maximum XML nesting depth (`MaxDepth`):** `64` open elements. Deeper nesting fails immediately with `ErrLimitExceeded` so recursive or pathological XML cannot exhaust stack or memory.
- **Default maximum XML elements (`MaxElements`):** `250,000` start elements per document. Prevents CPU and allocation denial-of-service from empty or repeated tags.
- **Default maximum records (`MaxRecords`):** `10,000` `<Rpt>`, `<Stmt>`, or `<Ntfctn>` records per message.
- **Default maximum entries (`MaxEntries`):** `100,000` `<Ntry>` entries across the message.
- **Default maximum transaction details (`MaxTransactionDetails`):** `200,000` `<TxDtls>` items across the message.
- **Default maximum text node length (`MaxTextBytes`):** `64 KiB` (`65,536` bytes) accumulated per text element.
- **Linear time complexity:** Single streaming token pass over XML (`encoding/xml.Decoder` in strict mode with `Entity = map[string]string{}`); no backtracking regular expressions or quadratic scans.

## 3. Threats and mitigations

### 3.1 XXE, DTD, and entity expansion ("billion laughs")

- **Threat:** Untrusted bank XML includes `<!DOCTYPE ...>`, `<!ENTITY ...>`, external DTD references, or nested entity expansions to read local files, trigger SSRF, or exhaust memory.
- **Mitigation:**
  - Reject any XML directive (`xml.Directive`, such as `<!DOCTYPE ...>` or `<!ENTITY ...>`) immediately with `ErrUnsafeXML`, regardless of whether strict schema validation is enabled or disabled.
  - Configure `encoding/xml.Decoder` with `Strict = true` and an empty `Entity` map (only the five predefined XML entities `&lt;`, `&gt;`, `&amp;`, `&apos;`, `&quot;` and numeric character references are permitted).
  - Never resolve external schemas, DTDs, or network resources; the pure-Go parser makes zero network calls and has no C/libxml2 bindings.

### 3.2 Resource exhaustion via deep nesting or high element counts

- **Threat:** Deeply nested XML elements or millions of repeated tags cause stack exhaustion, OOM, or CPU starvation.
- **Mitigation:**
  - Parse iteratively using a bounded token loop (`xml.Decoder.Token()`), tracking open depth against `Limits.MaxDepth`, total element count against `Limits.MaxElements`, record/entry/detail counts against their respective caps, and text accumulation against `Limits.MaxTextBytes`.
  - Wrap every `io.Reader` with an `io.LimitReader(r, MaxBytes+1)` so oversized streams fail fast with `ErrInputTooLarge`.

### 3.3 Character encoding confusion and NUL bytes

- **Threat:** Non-UTF-8 byte sequences, invalid XML control characters, or embedded NUL bytes cause silent data corruption or downstream injection.
- **Mitigation:**
  - Validate UTF-8 encoding (`utf8.Valid`) on input bytes and strings before or during decoding (allowing a UTF-8 BOM at offset 0); reject invalid UTF-8 with `ErrInvalidEncoding`.
  - Use `xml.Decoder` in strict XML 1.0 mode, rejecting disallowed control characters and malformed markup with `ErrInvalidXML`.

### 3.4 Floating-point rounding and integer overflow in money parsing

- **Threat:** Converting decimal amounts through `float64` loses precision on large values or produces scientific notation (e.g. `1e-5`), corrupting financial amounts or signs.
- **Mitigation:**
  - Parse `<Amt Ccy="...">` strings purely as exact base-10 integers and fractional digits; zero `float64` operations exist in money parsing or representation.
  - Validate the 3-letter ISO 4217 currency code against the embedded ISO 4217 subunit table, trim only trailing fractional zeros beyond the currency's subunit precision, reject non-zero excess precision, and check for signed `int64` overflow on every digit step.
  - Apply `DBIT` negation directly to the exact integer amount, normalizing `-0` to `0`.

### 3.5 Invalid dates, datetimes, and IBANs

- **Threat:** Impossible calendar dates (`2026-02-30`), malformed timestamps, or syntactically invalid/mis-typed IBANs pass silently into accounting workflows.
- **Mitigation:**
  - Parse ISO 20022 date (`YYYY-MM-DD`) and datetime (`YYYY-MM-DDTHH:MM:SS[.fff][Z|±HH:MM]`) values strictly, validating calendar bounds and rejecting empty or impossible dates with `ErrInvalidDate`.
  - Validate IBANs against the ISO 13616 country registry (country code, exact length, ASCII alphanumeric structure) and ISO 7064 mod-97-10 checksum (`== 1`), rejecting invalid values with `ErrInvalidIBAN`.

### 3.6 Privacy leaks in errors and logs

- **Threat:** Parse failures or structured log statements record raw XML snippets, account IBANs, amounts, counterparty names, or local file paths in logs or error trackers.
- **Mitigation:**
  - Every `ParseError` exposes only the sentinel error, element/field name, and zero-based record/entry indices—never raw XML text, field values, or OS file paths.
  - All financial domain types implement `fmt.Formatter` and `json.Marshaler` to emit redacted placeholders (`camt.<Type>{…}` and `"[CAMT data redacted]"`).

### 3.7 Path traversal in `ReadFile` / `ParseFile`

- **Threat:** Passing an unsanitized user-controlled path to `ReadFile` reads arbitrary local files.
- **Mitigation:**
  - Document that `ReadFile` and `ParseFile` are only for trusted local paths, and direct web applications to `ReadBytes` / `ReadReader` or `laravelcamt.Importer.ParseUpload`.
  - `ReadFile` omits the file path and OS error details from returned `ErrIO` errors.

### 3.8 Fuzzing

- **Requirement:** Provide Go native fuzz targets (`FuzzParseBytes`, `FuzzParseIBAN`, `FuzzParseMoney`) with a committed seed corpus covering all three CAMT families (`camt.052`, `camt.053`, `camt.054`), malformed XML, DTD/XXE payloads, deep nesting, boundary amounts, and IBAN strings, asserting no panics and bounded execution.
