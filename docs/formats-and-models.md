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
| `WithStrictValidation(bool)` | `true` | Validates required CAMT structure (root element, `GrpHdr`, at least one record, required fields, `CRDT`/`DBIT` indicators). |
| `WithoutXSDValidation()` | Strict enabled | Convenience alias for `WithStrictValidation(false)`. Does not disable XML security checks (`DOCTYPE`/`ENTITY` rejection and resource limits remain active). |
| `WithLimits(Limits)` | `DefaultLimits()` | Sets `MaxBytes`, `MaxDepth`, `MaxElements`, `MaxRecords`, `MaxEntries`, `MaxTransactionDetails`, and `MaxTextBytes`. |
| `WithDateLayout(layout)` | ISO 20022 date/datetime | Decodes date and datetime elements with a custom Go `time.Parse` layout in UTC. |

## Exact decimal money

`camt.Money` replaces PHP `moneyphp/money` with signed `int64` minor units and an embedded ISO 4217 subunit table (`0`, `2`, `3`, or `4` decimal places). No floating-point arithmetic is used anywhere.

- `Amount() int64` returns signed minor units (`-2750` for a `27.50` EUR debit, `-27` for a `27` JPY debit).
- `AmountString() string` returns the signed integer string (`"-2750"`).
- `DecimalString() string` formats the exact decimal value (`"-27.50"`).
- `Currency() string` returns the 3-letter ISO 4217 code (`"EUR"`).
- `Subunits() int` returns the currency's minor-unit exponent (`2` for EUR, `0` for JPY, `3` for KWD).
- `IsZero()`, `IsNegative()`, `IsPositive()`, and `Equals(other)` compare exact values.

Fractional digits beyond the currency's subunit precision (such as `18.150` or `12.345` EUR) are rounded half away from zero in exact base-10 arithmetic, matching PHP `moneyphp/money`. Unknown currency codes, scientific notation, and `int64` overflows return `ErrInvalidAmount`.

## IBAN validation

`camt.ParseIBAN(raw)` replaces PHP `jschaedl/iban-validation`. It normalizes whitespace and an optional leading `IBAN` prefix, verifies the ISO 13616 country code and exact country length, checks ASCII alphanumeric BBAN characters, and validates the ISO 7064 mod-97-10 checksum. Invalid values return `ErrInvalidIBAN`.

Call `iban.String()` for the normalized machine-format IBAN, or `iban.Equals(other)` to compare against human-formatted input.

## Message hierarchy

A parsed `*camt.Message` holds:

- `MessageFormat`: the matched `Format` value (replaces stateful PHP `$reader->getMessageFormat()`).
- `GroupHeader`: `MessageID`, `CreatedOn`, optional `AdditionalInformation`, `MessageRecipient` (with `Address`, `ContactDetails`, `Identification`), `Pagination`, and `OriginalBusinessQuery` (`camt.054` v04/v08).
- `Records`: one `Record` per `<Rpt>`, `<Stmt>`, or `<Ntfctn>`, containing `Kind`, `ID`, `CreatedOn` (optional on `camt.054`), `Account` (`IBAN`, `BBAN`, `UPIC`, `Proprietary`, or `Other`), `Pagination`, sequence numbers, `FromDate`/`ToDate`, `Balances` (`camt.052` and `camt.053`), `Entries`, and `AdditionalInformation`.
- `Entries() iter.Seq[Entry]` and `AllEntries() []Entry`: iterate or collect every `Entry` across all records in document order.
- Each `Entry` carries signed `Amount`, `BookingDate`, `ValueDate`, `ReversalIndicator`, `Reference`, `AccountServicerReference`, `BatchPaymentID`, `AdditionalInfo`, `BankTransactionCode`, `Charges`, `Status`, `CreditDebitIndicator`, and `TransactionDetails`.
- Each `EntryTransactionDetail` carries `Reference` (including `EndToEndID`, `UUIDEndToEndReference`/`UETR`, `MandateID`, and `Proprietaries`), `RelatedParties` (in PHP order: `Creditor`, `UltimateCreditor`, `Debtor`, `UltimateDebtor`), `RelatedAgents` (`CreditorAgent`, `DebtorAgent`), `RemittanceInformation` (unstructured and structured blocks plus legacy convenience fields), `RelatedDates`, `ReturnInformation`, `AdditionalTransactionInformation`, `BankTransactionCode`, `Charges`, `AmountDetails`, and `Amount`.
