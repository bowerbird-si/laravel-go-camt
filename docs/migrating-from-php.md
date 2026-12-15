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
| `$config->disableXsdValidation()` | `camt.WithoutXSDValidation()` | Disables structural validation; XML security limits and DOCTYPE blocking stay on |
| `$reader->readString($xml)` | `reader.ReadString(xml)` / `camt.ParseString(xml)` | Returns `(*camt.Message, error)` |
| `$reader->readFile($path)` | `reader.ReadFile(path)` / `camt.ParseFile(path)` | Trusted local paths only; use `laravelcamt.Importer.ParseUpload` for HTTP uploads |
| `$reader->getMessageFormat()` | `msg.MessageFormat` | Stored on the returned `Message` so `Reader` is concurrency-safe |
| `$message->getGroupHeader()` | `msg.GroupHeader` | Includes `OriginalBusinessQuery` for `camt.054` v04/v08 |
| `$message->getRecords()` | `msg.Records` | `Record.Kind` distinguishes `Report`, `Statement`, and `Notification` |
| `$message->getEntries()` | `msg.Entries()` / `msg.AllEntries()` | Go 1.23+ `iter.Seq[Entry]` iterator or flat slice |
| `Money\Money` | `camt.Money` | Exact `int64` minor units with embedded ISO 4217 subunits; zero floats |
| `Genkgo\Camt\Iban` | `camt.IBAN` / `camt.ParseIBAN` | Built-in ISO 13616 / ISO 7064 mod-97-10 validation |
| `Decoder\Date::fromFormat(...)` | `camt.WithDateLayout(layout)` | Uses Go time layout syntax |
| `ReaderException` | `ErrEmptyDocument`, `ErrUnsupportedFormat`, `ErrIO` | Inspect via `errors.Is` |
| `InvalidMessageException` | `ErrInvalidMessage`, `ErrInvalidXML`, `ErrInvalidDate` | Inspect via `errors.Is` and `errors.As(&pe)` |

## Deliberate differences from PHP

1. **Exact decimal money (no floats):** PHP's `MoneyFactory` multiplies debit amounts through `(float) $amount * -1`. `laravel-go-camt` parses decimal strings purely with exact base-10 integer arithmetic into `int64` minor units and rejects overflow or non-zero precision loss with `ErrInvalidAmount`.
2. **Pure-Go structural validation instead of `libxml2` XSD:** Rather than bundling C/libxml2 bindings or external XSD files, strict mode validates the ISO 20022 CAMT message contract directly in pure Go, rejecting missing required sections and malformed indicators without external schema resolution.
3. **Bounded XML parsing and DOCTYPE rejection:** Every parse enforces `MaxBytes`, `MaxDepth`, `MaxElements`, `MaxRecords`, `MaxEntries`, `MaxTransactionDetails`, and `MaxTextBytes`, and unconditionally rejects `<!DOCTYPE>` and `<!ENTITY>` directives with `ErrUnsafeXML`.
4. **Stateless concurrent `Reader`:** The matched format is returned on `Message.MessageFormat` instead of mutating `Reader`, allowing one `Reader` instance to be shared across goroutines.
5. **Privacy redaction:** Financial domain structs implement `fmt.Formatter` and `json.Marshaler` to emit redacted placeholders, and `ParseError` never embeds raw XML text, account identifiers, or file paths.
6. **Laravel for Go adapter:** Subpackage `laravelcamt` provides framework service registration (`laravelcamt.New`, `laravelcamt.From`) and size-checked `*web.Upload` parsing (`Importer.ParseUpload`).
