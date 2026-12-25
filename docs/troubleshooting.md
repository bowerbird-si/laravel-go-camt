# Troubleshooting

Diagnose common `laravel-go-camt` errors, sentinel checks, XML limit rejections, and redacted log output.

## `ErrUnsupportedFormat`: unsupported CAMT message format

- **Symptom:** `errors.Is(err, camt.ErrUnsupportedFormat)` is true on a CAMT file from a bank.
- **Cause:** The `<Document xmlns="...">` namespace is not one of the 12 registered formats (or was excluded by `camt.WithFormats(...)`).
- **Fix:** Check the `xmlns` attribute on `<Document>` against the table in [Formats and models](formats-and-models.md#supported-message-formats). If you passed `WithFormats`, include the required format constant.

## `ErrUnsafeXML`: disallowed XML directive

- **Symptom:** `errors.Is(err, camt.ErrUnsafeXML)` is true even when `WithoutXSDValidation()` is set.
- **Cause:** The XML contains a `<!DOCTYPE ...>` directive, or a reference to an entity other than XML's five predefined ones (`&amp;` and the like) or a character reference.
- **Fix:** Reject the untrusted file. CAMT ISO 20022 bank messages do not require DTD declarations, and the parser blocks all directives to prevent XXE and entity expansion attacks.

## `ErrInputTooLarge` or `ErrLimitExceeded`

- **Symptom:** Valid large bank statements fail with `ErrInputTooLarge` or `ErrLimitExceeded`.
- **Cause:** The file exceeds one of `DefaultLimits()` (`MaxBytes` 16 MiB, `MaxDepth` 64, `MaxElements` 250,000, `MaxRecords` 10,000, `MaxEntries` 100,000, `MaxTransactionDetails` 200,000, `MaxTextBytes` 64 KiB).
- **Fix:** Inspect `*camt.ParseError` with `errors.As(err, &pe)` to read `pe.Field()` (for example `"max_entries"` or `"max_depth"`), then raise only the specific cap via `camt.WithLimits(...)` after confirming the file is legitimate.

## `ErrInvalidMessage` on a document strict mode refuses

- **Symptom:** Parsing fails with `ErrInvalidMessage`. `ParseError.Element()` names the element (`GrpHdr`, `Stmt`, `Ntry`) and `ParseError.Field()` the element or rule (`MsgId`, `Sts`, `CdtDbtInd`, `unexpected_element`).
- **Cause:** In strict mode a rule of the ISO 20022 schema does not hold: a required element is missing (`MsgId`, `CreDtTm`, `Acct`, `Sts`, `BkTxCd`), a `camt.053` statement has no `Bal`, a `CdtDbtInd` is not `CRDT` or `DBIT`, a `PgNb` is not one to five digits, or the document has an element at a place the schema does not allow. With validation off, the only checks left are that the group header and each record can be read: `MsgId`, an indicator and an account identification for a report or a notification.
- **Fix:** Strict mode never refuses a document the schema accepts, so look at the element the error names. For a feed you have inspected and decided to accept as it is, construct the reader with `camt.WithoutXSDValidation()`.

## `ErrUnsupportedFormat` on a document with a known namespace

- **Symptom:** `errors.Is(err, camt.ErrUnsupportedFormat)` is true although the namespace is one of the 12.
- **Cause:** The root element has no literal `xmlns` attribute. A namespace declared through a prefix (`<c:Document xmlns:c="...">`) is not looked at, as it is not in PHP.
- **Fix:** Ask the feed for the standard form, or rewrite the root element before parsing.

## `ErrInvalidAmount` on valid-looking numbers

- **Symptom:** `errors.Is(err, camt.ErrInvalidAmount)` is true on an `<Amt>` element.
- **Cause:** `pe.Field()` says which: `"value"` when the text is empty or not an amount in PHP's syntax (a leading `+`, a comma, scientific notation such as `1e5`, a second point), `"Ccy"` when the attribute is missing or not one of the 179 ISO 4217 currencies (lower case is fine), `"overflow"` when the amount does not fit `int64`.
- **Fix:** Inspect `pe.Field()`. Fractional digits beyond subunit precision (such as `18.150` or `12.345` EUR) are rounded half away from zero automatically; `.5` and `1.` are amounts. The error never repeats the amount itself.

## `ErrInvalidIBAN` on account numbers

- **Symptom:** `errors.Is(err, camt.ErrInvalidIBAN)` is true when decoding `<Acct><Id><IBAN>` or a related party `<CdtrAcct>`/`<DbtrAcct>`.
- **Cause:** `pe.Field()` is `"format"` when what is left after normalisation is not a country of the ISO 13616 registry, does not have that country's length, or does not follow its BBAN structure; it is `"checksum"` when the ISO 7064 mod-97-10 check fails.
- **Fix:** Confirm the source file contains a valid IBAN. For non-IBAN account identifiers, ISO 20022 uses `<Othr><Id>` (and `<BBAN>`, `<UPIC>` or `<PrtryAcct>` in `camt.052.001.01`).

## `ErrInvalidDate` on bank timestamps

- **Symptom:** `errors.Is(err, camt.ErrInvalidDate)` is true.
- **Cause:** `pe.Field()` is `"empty"` for an empty element, `"format"` for a text that is not an ISO 8601 date or date-time in fixed widths (`2026-1-5`, for example), `"date"` for an impossible one (such as `2026-02-30`, month 13, `25:00`), and `"layout"` when a custom layout does not match.
- **Fix:** For standard ISO 20022 dates (`YYYY-MM-DD`) and datetimes (`YYYY-MM-DDTHH:MM:SS[.fff][Z|±HH:MM]`), verify the input value. For non-standard feeds, pass `camt.WithDateLayout(...)`; it reads the value character by character, so whitespace around it is an error.

## `ErrInvalidXML` on a document that looks fine

- **Symptom:** `errors.Is(err, camt.ErrInvalidXML)` is true with `pe.Field()` `content_before_root`, `trailing_content`, `trailing_element`, `character` or `syntax`.
- **Cause:** There is text before the root element or after it, a second root element, a character or a character reference XML 1.0 forbids, or markup that is not well formed.
- **Fix:** libxml2 refuses the same documents for PHP. Look at the start and the end of the file, for example a banner line an SFTP server added, and at a character reference such as `&#xD800;`, which stands for no character.

## `fmt.Printf` or `json.Marshal` prints redacted placeholders

- **Symptom:** Logging a `*camt.Message`, `camt.Entry`, `camt.Money`, or `camt.IBAN` outputs `camt.Message{…}` or `"[CAMT data redacted]"`.
- **Cause:** Financial models intentionally redact themselves in `fmt.Formatter` and `json.Marshaler` to prevent accidental disclosure of bank data in logs.
- **Fix:** Read explicit fields and string methods (`entry.Amount.DecimalString()`, `entry.Amount.Currency()`, `iban.String()`, `msg.MessageFormat.MsgID()`) when serializing to your own DTO or output format. `ParseError` messages are safe to log as they are.
