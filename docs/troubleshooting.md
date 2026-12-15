# Troubleshooting

Diagnose common `laravel-go-camt` errors, sentinel checks, XML limit rejections, and redacted log output.

## `ErrUnsupportedFormat`: unsupported CAMT message format

- **Symptom:** `errors.Is(err, camt.ErrUnsupportedFormat)` is true on a CAMT file from a bank.
- **Cause:** The `<Document xmlns="...">` namespace is not one of the 12 registered formats (or was excluded by `camt.WithFormats(...)`).
- **Fix:** Check the `xmlns` attribute on `<Document>` against the table in [Formats and models](formats-and-models.md#supported-message-formats). If you passed `WithFormats`, include the required format constant.

## `ErrUnsafeXML`: disallowed XML directive

- **Symptom:** `errors.Is(err, camt.ErrUnsafeXML)` is true even when `WithoutXSDValidation()` is set.
- **Cause:** The XML contains a `<!DOCTYPE ...>` or `<!ENTITY ...>` directive.
- **Fix:** Reject the untrusted file. CAMT ISO 20022 bank messages do not require DTD declarations, and the parser blocks all directives to prevent XXE and entity expansion attacks.

## `ErrInputTooLarge` or `ErrLimitExceeded`

- **Symptom:** Valid large bank statements fail with `ErrInputTooLarge` or `ErrLimitExceeded`.
- **Cause:** The file exceeds one of `DefaultLimits()` (`MaxBytes` 16 MiB, `MaxDepth` 64, `MaxElements` 250,000, `MaxRecords` 10,000, `MaxEntries` 100,000, `MaxTransactionDetails` 200,000, `MaxTextBytes` 64 KiB).
- **Fix:** Inspect `*camt.ParseError` with `errors.As(err, &pe)` to read `pe.Field()` (for example `"max_entries"` or `"max_depth"`), then raise only the specific cap via `camt.WithLimits(...)` after confirming the file is legitimate.

## `ErrInvalidMessage` on missing records or indicators

- **Symptom:** Strict parsing fails with `ErrInvalidMessage`, naming `Stmt`, `Rpt`, `Ntfctn`, or `CdtDbtInd` in `ParseError.Element()` / `ParseError.Field()`.
- **Cause:** The XML omits a required ISO 20022 element (such as a `<BkToCstmrStmt>` with zero `<Stmt>` elements) or has an invalid `CdtDbtInd` value.
- **Fix:** Verify the bank export is complete. If you intentionally process header-only test envelopes without records, construct the reader with `camt.WithoutXSDValidation()`.

## `ErrInvalidAmount` on valid-looking numbers

- **Symptom:** `errors.Is(err, camt.ErrInvalidAmount)` is true on an `<Amt>` element.
- **Cause:** Either the `Ccy` attribute is missing or not a known uppercase ISO 4217 code, the amount contains non-zero fractional digits beyond the currency's subunit precision (such as `10.125` EUR or `10.5` JPY), the text uses scientific notation, or the scaled value overflows `int64`.
- **Fix:** Inspect `pe.Element()` and `pe.Field()` (`"Ccy"`, `"precision"`, `"overflow"`, or `"value"`). Trailing zeros beyond subunit precision (such as `18.150` EUR) are accepted automatically.

## `ErrInvalidIBAN` on account numbers

- **Symptom:** `errors.Is(err, camt.ErrInvalidIBAN)` is true when decoding `<Acct><Id><IBAN>` or a related party `<CdtrAcct>`/`<DbtrAcct>`.
- **Cause:** The IBAN fails ISO 13616 country length checks or the ISO 7064 mod-97-10 checksum (for example synthetic check digits `00`).
- **Fix:** Confirm the source file contains a valid IBAN. For non-IBAN account identifiers, ISO 20022 uses `<Othr><Id>`, `<BBAN>`, `<UPIC>`, or `<PrtryAcct>`.

## `ErrInvalidDate` on bank timestamps

- **Symptom:** `errors.Is(err, camt.ErrInvalidDate)` is true.
- **Cause:** A date element is empty, represents an impossible calendar date (such as `2026-02-30`), or uses a non-ISO format.
- **Fix:** For standard ISO 20022 dates (`YYYY-MM-DD`) and datetimes (`YYYY-MM-DDTHH:MM:SS[.fff][Z|±HH:MM]`), verify the input value. For non-standard feeds, pass `camt.WithDateLayout(...)`.

## `fmt.Printf` or `json.Marshal` prints redacted placeholders

- **Symptom:** Logging a `*camt.Message`, `camt.Entry`, `camt.Money`, or `camt.IBAN` outputs `camt.Message{…}` or `"[CAMT data redacted]"`.
- **Cause:** Financial models intentionally redact themselves in `fmt.Formatter` and `json.Marshaler` to prevent accidental disclosure of bank data in logs.
- **Fix:** Read explicit fields and string methods (`entry.Amount.DecimalString()`, `entry.Amount.Currency()`, `iban.String()`, `msg.MessageFormat.MsgID()`) when serializing to your own DTO or output format.
