# Troubleshooting

Diagnose common `laravel-go-camt` errors, sentinel checks, XML limit rejections, and redacted log output.

## `ErrUnsupportedFormat`: unsupported CAMT message format

- **Symptom:** `errors.Is(err, camt.ErrUnsupportedFormat)` is true on a CAMT file from a bank.
- **Cause:** The `<Document xmlns="...">` namespace is not one of the 12 registered formats (or was excluded by `camt.WithFormats(...)`).
- **Fix:** Check the `xmlns` attribute on `<Document>` against the table in [Formats and models](formats-and-models.md#supported-message-formats). If you passed `WithFormats`, include the required format constant.

## `ErrUnsafeXML`: disallowed XML directive

- **Symptom:** `errors.Is(err, camt.ErrUnsafeXML)` is true even when `WithoutXSDValidation()` is set.
- **Cause:** The XML contains a `<!DOCTYPE ...>` directive, with or without entity declarations. `pe.Field()` is then `"directive"`. A reference to an entity other than XML's five predefined ones is `ErrInvalidXML` instead.
- **Fix:** Reject the untrusted file. CAMT ISO 20022 bank messages do not require DTD declarations, and the parser blocks all directives to prevent XXE and entity expansion attacks.

## `ErrInputTooLarge` or `ErrLimitExceeded`

- **Symptom:** Valid large bank statements fail with `ErrInputTooLarge` or `ErrLimitExceeded`.
- **Cause:** The file exceeds one of `DefaultLimits()` (`MaxBytes` 16 MiB, `MaxDepth` 64, `MaxElements` 250,000, `MaxRecords` 10,000, `MaxEntries` 100,000, `MaxTransactionDetails` 200,000, `MaxTextBytes` 64 KiB). Every cap is in place for every document: a field left out of a `camt.Limits` literal keeps its default.
- **Fix:** For `ErrLimitExceeded`, `errors.As(err, &pe)` gives a `*camt.ParseError`: `pe.Element()` names the element where the cap was reached and `pe.Field()` the cap (`"max_entries"`, `"max_depth"`, `"max_text_bytes"` and so on). After confirming the file is legitimate, raise that one cap, for example with `camt.WithLimits(camt.Limits{MaxEntries: 200_000})`; the other caps stay as they are. `ErrInputTooLarge` means the document is larger than `MaxBytes`; it carries no `ParseError`, so raise `MaxBytes`.

## `ErrInvalidMessage` on a document strict mode refuses

- **Symptom:** Parsing fails with `ErrInvalidMessage`. `ParseError.Element()` names the element (`GrpHdr`, `Stmt`, `Ntry`) and `ParseError.Field()` the element or rule (`MsgId`, `Sts`, `CdtDbtInd`, `PgNb`, `missing`, `duplicate`, `unexpected_element`).
- **Cause:** In strict mode a rule of the ISO 20022 schema does not hold: a required element is missing or empty (`MsgId`, `Acct`, `Sts`, `BkTxCd`), a `camt.053` statement has no `Bal`, a `CdtDbtInd` is not `CRDT` or `DBIT`, a `PgNb` is not one to five digits, or the document has an element at a place the schema does not allow: `Field()` is then `unexpected_element`, or inside `GrpHdr` or a record the element's own name, cut to 120 printable characters. With validation off, what the decoders need is still checked: a group header with its `CreDtTm`, the `CreDtTm` of a report or a statement, and the `Acct` of a report or a notification.
- **Fix:** Strict mode never refuses a document the schema accepts, except a `LastPgInd` with whitespace around its value such as `<LastPgInd> true </LastPgInd>` ([#6](https://github.com/bowerbird-si/laravel-go-camt/issues/6)), so look at the element the error names. For a feed you have inspected and decided to accept as it is, construct the reader with `camt.WithoutXSDValidation()`.

## `ErrUnsupportedFormat` on a document with a known namespace

- **Symptom:** `errors.Is(err, camt.ErrUnsupportedFormat)` is true although the namespace is one of the 12.
- **Cause:** The root element has no literal `xmlns` attribute. A namespace declared through a prefix (`<c:Document xmlns:c="...">`) is not looked at, as it is not in PHP.
- **Fix:** Ask the feed for the standard form, or rewrite the root element before parsing.

## `ErrInvalidAmount` on valid-looking numbers

- **Symptom:** `errors.Is(err, camt.ErrInvalidAmount)` is true on an `<Amt>` element.
- **Cause:** From a document the error locates the element and does not say why: `pe.Element()` and `pe.Field()` are `Ntry` and `Amt` for an entry's amount, `Bal` and `Amt` for a balance's, `TxDtls` and `Amt` for a transaction's, with the record and entry indices. The reason comes from `camt.ParseMoney` on that element's text and its `Ccy` attribute, for example `camt.ParseMoney(text, ccy, camt.Credit)`: the field of its error is `"value"` when the text is empty or not an amount in PHP's syntax (a leading `+`, a comma, scientific notation such as `1e5`, a second point), `"Ccy"` when the attribute is missing or not one of the 179 ISO 4217 currencies (lower case is fine), and `"overflow"` when the amount does not fit `int64` minor units.
- **Fix:** Fractional digits beyond the subunit precision (such as `18.150` or `12.345` EUR) are rounded half away from zero, and `.5` and `1.` are amounts, so those are not the cause. The error never repeats the amount itself: read it from the element the error locates.

## `ErrInvalidIBAN` on account numbers

- **Symptom:** `errors.Is(err, camt.ErrInvalidIBAN)` is true when decoding `<Acct><Id><IBAN>` or a related party `<CdtrAcct>`/`<DbtrAcct>`.
- **Cause:** From a document the error locates the element: `pe.Element()` and `pe.Field()` are `Acct` and `IBAN` for the record's account and `RltdPties` and `IBAN` for a related party's, with the record and entry indices. The reason comes from `camt.ParseIBAN` on the element's text: the field of its error is `"format"` when what is left after normalisation is not a country of the ISO 13616 registry, does not have that country's length, or does not follow its BBAN structure, and `"checksum"` when the ISO 7064 mod-97-10 check fails.
- **Fix:** Confirm the source file contains a valid IBAN. For non-IBAN account identifiers, ISO 20022 uses `<Othr><Id>` (and `<BBAN>`, `<UPIC>` or `<PrtryAcct>` in `camt.052.001.01`).

## `ErrInvalidDate` on bank timestamps

- **Symptom:** `errors.Is(err, camt.ErrInvalidDate)` is true.
- **Cause:** From a document the error locates the element: `pe.Element()` and `pe.Field()` are `Stmt` and `CreDtTm`, `Ntry` and `BookgDt`, `Bal` and `Dt`, with the record and entry indices; only for the group header's `CreDtTm` the field says why (`"empty"` or `"format"`). The reason otherwise comes from `camt.ParseDate` on the element's text, or `camt.ParseDateWithLayout` with the reader's layout: the field of its error is `"empty"` for an empty element, `"format"` for a text that is not an ISO 8601 date or date-time in fixed widths (`2026-1-5`, for example), `"date"` for an impossible one (such as `2026-02-30`, month 13, `25:00`), and `"layout"` when a custom layout does not match.
- **Fix:** For standard ISO 20022 dates (`YYYY-MM-DD`) and datetimes (`YYYY-MM-DDTHH:MM:SS[.fff][Z|±HH:MM]`), verify the input value. For non-standard feeds, pass `camt.WithDateLayout(...)`; it reads the value character by character, so whitespace around it is an error.

## `ErrInvalidXML` on a document that looks fine

- **Symptom:** `errors.Is(err, camt.ErrInvalidXML)` is true with `pe.Field()` `content_before_root`, `trailing_content`, `trailing_element`, `attribute`, `declaration`, `processing_instruction`, `character`, `syntax` or `eof`.
- **Cause:** There is text before the root element or after it, a second root element, an attribute named twice, an XML declaration that is not the first thing in the file or comes a second time, a processing instruction without whitespace after its target, a reference to an entity other than XML's five predefined ones (`&amp;` and the like), a character or a character reference XML 1.0 forbids, or markup that is not well formed, a file that ends early included.
- **Fix:** libxml2 refuses the same documents for PHP. Look at the start and the end of the file, for example a banner line an SFTP server added, and at a character reference such as `&#xD800;`, which stands for no character.

## `fmt.Printf` or `json.Marshal` prints redacted placeholders

- **Symptom:** Logging a `*camt.Message`, `camt.Entry`, `camt.Money`, or `camt.IBAN` outputs `camt.Message{…}` or `"[CAMT data redacted]"`.
- **Cause:** Financial models intentionally redact themselves in `fmt.Formatter` and `json.Marshaler` to prevent accidental disclosure of bank data in logs.
- **Fix:** Read explicit fields and string methods (`entry.Amount.DecimalString()`, `entry.Amount.Currency()`, `iban.String()`, `msg.MessageFormat.MsgID()`) when serializing to your own DTO or output format. `ParseError` messages are safe to log as they are.
