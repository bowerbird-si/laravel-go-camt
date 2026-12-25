# Formats and models

Reference for all 12 supported ISO 20022 CAMT message versions, `Reader` options, exact decimal `Money`, native `IBAN` validation, and the decoded message hierarchy.

## Supported message formats

`camt.NewReader()` registers all 12 message formats provided by `genkgo/camt` `2.11.0`:

| Family | Format constant | Message ID | Record kind |
| --- | --- | --- | --- |
| Account report | `FormatCamt052V01` | `camt.052.001.01` | `RecordKindReport` |
| Account report | `FormatCamt052V02` | `camt.052.001.02` | `RecordKindReport` |
| Account report | `FormatCamt052V04` | `camt.052.001.04` | `RecordKindReport` |
| Account report | `FormatCamt052V06` | `camt.052.001.06` | `RecordKindReport` |
| Account report | `FormatCamt052V08` | `camt.052.001.08` | `RecordKindReport` |
| Statement | `FormatCamt053V02` | `camt.053.001.02` | `RecordKindStatement` |
| Statement | `FormatCamt053V03` | `camt.053.001.03` | `RecordKindStatement` |
| Statement | `FormatCamt053V04` | `camt.053.001.04` | `RecordKindStatement` |
| Statement | `FormatCamt053V08` | `camt.053.001.08` | `RecordKindStatement` |
| Notification | `FormatCamt054V02` | `camt.054.001.02` | `RecordKindNotification` |
| Notification | `FormatCamt054V04` | `camt.054.001.04` | `RecordKindNotification` |
| Notification | `FormatCamt054V08` | `camt.054.001.08` | `RecordKindNotification` |

Use `camt.DefaultFormats()`, `camt.FormatByXMLNS(xmlns)`, or `camt.FormatByMsgID(id)` to inspect supported formats.

## Reader configuration

`camt.Reader` is immutable after construction and safe for concurrent reuse across goroutines. Configure it with functional options:

| Option | Default | Behaviour |
| --- | --- | --- |
| `WithFormats(formats...)` | All 12 formats | Restricts parsing to the supplied formats; other namespaces return `ErrUnsupportedFormat`. |
| `WithStrictValidation(bool)` | `true` | Checks the rules of the ISO 20022 schemas: the root element, a `GrpHdr` with `MsgId` and `CreDtTm`, at least one record with `Id`, `CreDtTm` and `Acct`, at least one `Bal` in `camt.053`, `Sts` and `BkTxCd` on every `Ntry`, `CRDT`/`DBIT` indicators, ISO 4217 currencies, ISO 8601 dates and the pagination fields. It never refuses a document the schemas accept, except a `camt.052` or `camt.053` record of the `.001.08` formats without `<CreDtTm>`, which PHP's own decoders cannot read, and a `LastPgInd` with whitespace around its value, which the XSD reads but strict mode refuses ([#6](https://github.com/bowerbird-si/laravel-go-camt/issues/6)); it does not check the order of elements or maximum text lengths. |
| `WithoutXSDValidation()` | Strict enabled | Convenience alias for `WithStrictValidation(false)`, as PHP's `Config::disableXsdValidation()`. Does not disable XML security checks (`DOCTYPE`/`ENTITY` rejection and resource limits remain active). |
| `WithLimits(Limits)` | `DefaultLimits()` | Sets `MaxBytes`, `MaxDepth`, `MaxElements`, `MaxRecords`, `MaxEntries`, `MaxTransactionDetails`, and `MaxTextBytes`. A field that is zero, or negative, keeps its default, so a literal may name one field; to allow more than a default, set a large number. |
| `WithDateLayout(layout)` | ISO 8601 | Decodes date and datetime elements with a Go `time.Parse` layout in UTC. PHP's format letters map as `Y` is `2006`, `m` is `01`, `d` is `02`, `H` is `15`, `i` is `04` and `s` is `05`; a field the layout leaves out is 1970-01-01T00:00:00Z. |

## Exact decimal money

`camt.Money` replaces PHP `moneyphp/money` with signed `int64` minor units and an embedded ISO 4217 subunit table (`0`, `2`, `3`, or `4` decimal places). No floating-point arithmetic is used anywhere.

- `Amount() int64` returns signed minor units (`-2750` for a `27.50` EUR debit, `-27` for a `27` JPY debit).
- `AmountString() string` returns the signed integer string (`"-2750"`).
- `DecimalString() string` formats the exact decimal value (`"-27.50"`).
- `Currency() string` returns the 3-letter ISO 4217 code (`"EUR"`).
- `Subunits() int` returns the currency's minor-unit exponent (`2` for EUR, `0` for JPY, `3` for KWD).
- `IsZero()`, `IsNegative()`, `IsPositive()`, and `Equals(other)` compare exact values.

`camt.ParseMoney` accepts the syntax of PHP's `DecimalMoneyParser`: an optional minus sign, digits before the decimal point, the point, and digits after it, where the point and either group of digits may be missing. So `1.`, `.5` and `-.05` are amounts; `+1.00`, `1,00`, `1e5` and an empty text are refused. The currency code is upper-cased before it is looked up. Fractional digits beyond the currency's subunit precision (such as `18.150` or `12.345` EUR) are rounded half away from zero in exact base-10 arithmetic, as PHP does. An amount that does not fit `int64` is `ErrInvalidAmount`. The table holds the 179 codes of `moneyphp/money` v4.10.0.

## IBAN validation

`camt.ParseIBAN(raw)` replaces PHP `jschaedl/iban-validation`, with the same normalisation: a leading `IBAN` or `IIBAN` is dropped, every character that is not a letter or a digit (spaces, dashes, dots) is removed, and letters are upper-cased. What is left must start with a country of the ISO 13616 registry (89 countries, release 202609r103), have that country's length, follow its BBAN structure (`n` digits, `a` letters, `c` either), and pass the ISO 7064 mod-97-10 checksum. Anything else returns `ErrInvalidIBAN`.

Call `iban.String()` for the normalised electronic-format IBAN, or `iban.Equals(other)` to compare against a printed form.

## Dates

`camt.ParseDate` reads ISO 8601 dates (`YYYY-MM-DD`), dates with an offset, and date-times `YYYY-MM-DDTHH:MM:SS` with optional fractional seconds and a `Z`, `±HH:MM` or `±HHMM` offset (within ±23:59), in the forms PHP's `DateTimeImmutable` reads too (a space or a lower-case `t` for `T`). A time without an offset is UTC. Impossible dates such as `2026-02-30` and month 13 are `ErrInvalidDate`; the leap second `:60` and `24:00:00`, which XML Schema allows, are placed on the moment they name, as PHP places them.

## Text

Element text is read as it is written, without trimming, so `<Nm> Jane </Nm>` gives `" Jane "` as in PHP; only the batch payment identifier is trimmed, as PHP trims it. Only XML's five predefined entities and character references are decoded, and `CRLF` and `CR` line ends become `LF` as XML 1.0 requires. Text is bounded by `MaxTextBytes` per element and per attribute value.

## Message hierarchy

A parsed `*camt.Message` holds:

- `MessageFormat`: the matched `Format` value (replaces stateful PHP `$reader->getMessageFormat()`).
- `GroupHeader`: `MessageID`, `CreatedOn`, optional `AdditionalInformation`, `MessageRecipient` (with `Address`, `ContactDetails`, `Identification`), `Pagination`, and `OriginalBusinessQuery` (`camt.054` v04/v08).
- `Records`: one `Record` per `<Rpt>`, `<Stmt>`, or `<Ntfctn>`, containing `Kind`, `ID`, `CreatedOn` (`*time.Time`; `nil` only on a notification, which may leave `<CreDtTm>` out with validation off, as PHP's `camt.054` decoder treats it in every version; a report or a statement needs it in every version), `Account` (`IBAN`, `BBAN`, `UPIC`, `Proprietary`, or `Other`), `Pagination`, sequence numbers, `FromDate`/`ToDate`, `Balances` (`camt.052` and `camt.053`), `Entries`, and `AdditionalInformation`.
- `Entries() iter.Seq[Entry]` and `AllEntries() []Entry`: iterate or collect every `Entry` across all records in document order.
- Each `Entry` carries signed `Amount`, `BookingDate`, `ValueDate`, `ReversalIndicator`, `Reference`, `AccountServicerReference`, `BatchPaymentID`, `AdditionalInfo`, `BankTransactionCode`, `Charges`, `Status`, `CreditDebitIndicator`, and `TransactionDetails`.
- Each `EntryTransactionDetail` carries `Reference` (including `EndToEndID`, `UUIDEndToEndReference`/`UETR`, `MandateID`, and `Proprietaries`), `RelatedParties` (in PHP order: `Creditor`, `UltimateCreditor`, `Debtor`, `UltimateDebtor`), `RelatedAgents` (`CreditorAgent`, `DebtorAgent`), `RemittanceInformation` (unstructured and structured blocks plus legacy convenience fields), `RelatedDates`, `ReturnInformation`, `AdditionalTransactionInformation`, `BankTransactionCode`, `Charges`, `AmountDetails`, and `Amount`.
