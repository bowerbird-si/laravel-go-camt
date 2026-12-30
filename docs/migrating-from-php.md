# Migrating from PHP

Side-by-side guide for moving from PHP `genkgo/camt` `2.11.0` to `laravel-go-camt`, including API mappings and deliberate differences.

## Side-by-side comparison

PHP (`genkgo/camt`):

```php
$config = Genkgo\Camt\Config::getDefault();
$reader = new Genkgo\Camt\Reader($config);
$message = $reader->readString($xml);

$format = $reader->getMessageFormat()->getMsgId();
foreach ($message->getEntries() as $entry) {
    echo $entry->getAmount()->getAmount() . ' ' . $entry->getAmount()->getCurrency()->getCode();
}
```

Go (`laravel-go-camt`):

```go
reader := camt.NewReader()
msg, err := reader.ReadString(xmlDoc)
if err != nil {
    return err
}

format := msg.MessageFormat.MsgID()
for entry := range msg.Entries() {
    fmt.Printf("%s %s %s\n", format, entry.Amount.AmountString(), entry.Amount.Currency())
}
```

## API mapping table

| PHP (`genkgo/camt` 2.11.0) | Go (`laravel-go-camt`) | Notes |
| --- | --- | --- |
| `Config::getDefault()` | `camt.NewReader()` | Registers all 12 formats with strict validation enabled |
| `$config->addMessageFormat(...)` | `camt.WithFormats(...)` | Pass one or more `FormatCamt052*`, `FormatCamt053*`, `FormatCamt054*` values |
| `$config->disableXsdValidation()` | `camt.WithoutXSDValidation()` | Skips the structural checks; XML security limits and DOCTYPE blocking stay on |
| `$reader->readString($xml)` | `reader.ReadString(xml)` / `camt.ParseString(xml)` | Returns `(*camt.Message, error)` |
| `$reader->readFile($path)` | `reader.ReadFile(path)` / `camt.ParseFile(path)` | Trusted local paths only; use `laravelcamt.Importer.ParseUpload` for HTTP uploads |
| `$reader->getMessageFormat()` | `msg.MessageFormat` | Stored on the returned `Message` so `Reader` is concurrency-safe |
| `$message->getGroupHeader()` | `msg.GroupHeader` | Includes `OriginalBusinessQuery` for `camt.054` v04/v08 |
| `$message->getRecords()` | `msg.Records` | `Record.Kind` distinguishes `Report`, `Statement`, and `Notification` |
| `$message->getEntries()` | `msg.Entries()` / `msg.AllEntries()` | Go 1.23+ `iter.Seq[Entry]` iterator or flat slice |
| `Money\Money` | `camt.Money` | Exact signed 128-bit minor units with embedded ISO 4217 subunits; zero floats |
| `Genkgo\Camt\Iban` | `camt.IBAN` / `camt.ParseIBAN` | Same normalisation, ISO 13616 registry, BBAN structure and mod-97-10 |
| `Decoder\Date::fromFormat(...)` | `camt.WithDateLayout(layout)` / `camt.ParseDateWithLayout(value, layout)` | Uses Go time layout syntax; missing fields are 1970-01-01T00:00:00Z |
| `ReaderException` | `ErrEmptyDocument`, `ErrUnsupportedFormat`, `ErrIO` | Inspect via `errors.Is` |
| `InvalidMessageException` | `ErrInvalidMessage`, `ErrInvalidXML`, `ErrInvalidDate`, `ErrInvalidAmount`, `ErrInvalidIBAN` | Inspect via `errors.Is` and `errors.As(&pe)` |

## Deliberate differences from PHP

1. Strict mode checks required fields, group header order and counts, header text lengths, copy codes and the date syntax of creation times, periods, balances and entry dates. It does not validate every nested sequence, length or code list. PHP uses the full ISO 20022 schemas. The .001.08 schemas allow a missing record CreDtTm even for reports and statements, where PHP requires it. The reader follows the schemas. To read a nonstandard feed, use `WithoutXSDValidation()`.
2. **Exact decimal money (`Money`):** Replaces `moneyphp/money` with signed 128-bit minor units and the same amount syntax. PHP's `MoneyFactory::create()` negates a debit through a float (`(string) ((float) $amount * -1)`), which rounds amounts with more than 14 significant digits and fails for very large ones; the port flips the sign exactly. The float also makes PHP accept `1e5` for a debit, which the port refuses. Two differences stay: an empty `<Amt>` is an error where PHP, with validation off, returns a zero `Money`, and an amount is bounded by signed 128-bit where PHP keeps longer ones as strings.
3. **Built-in IBAN validation (`IBAN`):** Replaces `jschaedl/iban-validation` with the same 89 registry countries (registry release 202609r103), the same normalisation (a leading `IBAN` or `IIBAN` and any separator are dropped), the BBAN structure check and mod-97 verification.
4. **Dates are ISO 8601 only:** PHP decodes with `new DateTimeImmutable()`, which accepts many formats and moves an impossible date such as `2026-02-30` to a later valid day. The standalone decoder accepts `YYYY-MM-DD` and `YYYY-MM-DDTHH:MM:SS` with an optional fraction and offset, in the forms PHP reads too (a space or a lower-case `t` for `T`, `±HHMM` for `±HH:MM`), refuses impossible dates such as `2026-02-30` and month 13 and an offset past ±23:59, and takes a time without an offset as UTC where PHP uses the application's default timezone. `WithDateLayout` fills the fields a layout leaves out with 1970-01-01T00:00:00Z and skips nothing around the value; PHP's `createFromFormat()` with `!` does the first, and without `!` it fills the missing fields from the current time. Strict mode adds the checks described below.
5. **Hardened XML parsing and limits:** `<!DOCTYPE ...>` and `<!ENTITY ...>` directives and references other than XML's five predefined entities and character references are always rejected; characters XML 1.0 keeps out of a document and content outside the root element are refused; and `Limits` caps bytes, depth, element counts, text size, records, entries and transaction details by default. The reader accepts UTF-8 by default and declared US-ASCII or ISO-8859-1. The input and the converted UTF-8 document must each fit the byte limit.
6. **Errors repeat no statement values:** PHP's exceptions carry the value that failed in their message (`Unknown IBAN ...`, `Cannot parse "..." to Money`). A `ParseError` names the rule and the element only; see [Security](security.md).
7. **Stateless concurrent `Reader`:** The matched format is returned on `Message.MessageFormat` instead of mutating `Reader`, allowing one `Reader` instance to be shared across goroutines.
8. **Privacy redaction:** Financial domain structs implement `fmt.Formatter` and `json.Marshaler` to emit redacted placeholders, and `ParseError` never embeds raw XML text, account identifiers, or file paths.
9. **Laravel for Go adapter:** Subpackage `laravelcamt` provides framework service registration (`laravelcamt.New`, `laravelcamt.From`) and size-checked `*web.Upload` parsing (`Importer.ParseUpload`).

## Notes

- In .001.08, a missing record creation time gives `nil`. Earlier notifications can omit it with validation off. A group header always needs it.
- **A statement without an account:** With validation off, PHP's `camt.053` decoder returns an empty `Other` account when `<Acct>` is missing or has no identification it reads; the port does the same. With validation on the document is refused.
- **The namespace comes from the `xmlns` attribute:** As in PHP, the format is chosen by the literal `xmlns` attribute of the root element. A root that declares the namespace through a prefix (`<c:Document xmlns:c="...">`) is `ErrUnsupportedFormat`.

## Dates in strict mode

Creation and period timestamps need an uppercase `T`. Use uppercase `Z` or an offset with a colon, up to ±14:00, when you include a zone.
Balance and entry date choices distinguish `Dt` from `DtTm`. Second 60 is invalid and hour 24 must be midnight.
The standalone ISO decoder and readers with validation disabled still accept the wider syntax.
An explicit `WithDateLayout` overrides these ISO checks.
