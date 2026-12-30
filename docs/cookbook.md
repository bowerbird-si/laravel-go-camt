# Cookbook

End-to-end recipes for reconciling camt.053 statement balances, importing CAMT XML uploads in Laravel for Go, extracting remittance references, and configuring strict format filters.

## Reconcile statement balances with exact minor units

Import `math/big`. Verify that a `camt.053` statement's opening balance plus all booked entries equals its closing balance without floating-point rounding drift.

### Complete code

```go
func reconcileStatement(xmlDoc string) (opening, netEntries, closing *big.Int, balanced bool, err error) {
	msg, err := camt.ParseString(xmlDoc)
	if err != nil {
		return nil, nil, nil, false, err
	}
	if len(msg.Records) == 0 {
		return nil, nil, nil, false, camt.ErrInvalidMessage
	}
	opening, netEntries, closing = new(big.Int), new(big.Int), new(big.Int)
	stmt := msg.Records[0]
	for _, bal := range stmt.Balances {
		switch bal.Type {
		case camt.BalanceOpening:
			opening = bal.Amount.Amount()
		case camt.BalanceClosing:
			closing = bal.Amount.Amount()
		}
	}
	for entry := range msg.Entries() {
		netEntries.Add(netEntries, entry.Amount.Amount())
	}
	return opening, netEntries, closing, new(big.Int).Add(opening, netEntries).Cmp(closing) == 0, nil
}
```

### How it works and pitfalls

- `Money.Amount()` returns signed 128-bit minor units where `DBIT` entries are already negative, so summing across `msg.Entries()` requires no manual sign checks.
- Always confirm all balances and entries share the same `Currency()` before summing across mixed-currency statements.

## Import CAMT uploads in a Laravel route

Accept a bank statement XML upload in a Laravel for Go API route, enforce a per-upload byte cap, and map parser sentinels to HTTP status codes without leaking XML contents.

### Setup

Register `laravelcamt.New` in `laravel.Options.Packages` with explicit `Formats` and `Limits`.

### Complete code

```go
func importStatement(r *web.Request) *web.Response {
	var form struct {
		Statement *web.Upload `json:"statement"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	importer := laravelcamt.From(r)
	msg, err := importer.ParseUpload(form.Statement)
	if errors.Is(err, camt.ErrInputTooLarge) {
		return web.JSON(nil).WithStatus(http.StatusRequestEntityTooLarge)
	}
	if err != nil {
		return web.JSON(nil).WithStatus(http.StatusUnprocessableEntity)
	}
	entries := msg.AllEntries()
	return web.JSON(map[string]any{
		"format":  msg.MessageFormat.MsgID(),
		"records": len(msg.Records),
		"entries": len(entries),
		"amount":  entries[0].Amount.DecimalString(),
	})
}
```

### How it works and pitfalls

- `Importer.ParseUpload` checks `upload.Size` against `Limits.MaxBytes` before reading and enforces the same cap on the underlying stream.
- Call `ParseUpload` before the handler returns; Laravel owns and cleans up the temporary upload file after the response finishes.
- Do not log `msg` directly expecting raw fields: `camt.Message` redacts itself in `fmt` and `encoding/json` output. Log only explicit non-sensitive metadata such as `msg.MessageFormat.MsgID()` and `len(msg.Records)`.

## Extract structured and unstructured remittance references

Collect structured creditor references (`CdtrRefInf.Ref`) and unstructured payment notes (`Ustrd`) from `camt.054` credit notifications for invoice matching.

### Complete code

```go
func collectReferences(xmlDoc string) ([]string, error) {
	msg, err := camt.ParseString(xmlDoc)
	if err != nil {
		return nil, err
	}
	var refs []string
	for entry := range msg.Entries() {
		for _, detail := range entry.TransactionDetails {
			rmt := detail.RemittanceInformation
			if rmt == nil {
				continue
			}
			for _, strd := range rmt.StructuredBlocks {
				if strd.CreditorReferenceInformation != nil && strd.CreditorReferenceInformation.Ref != nil {
					refs = append(refs, *strd.CreditorReferenceInformation.Ref)
				}
			}
			for _, ustrd := range rmt.UnstructuredBlocks {
				refs = append(refs, ustrd.Message)
			}
		}
	}
	return refs, nil
}
```

### How it works and pitfalls

- Prefer iterating `StructuredBlocks` and `UnstructuredBlocks` over the legacy `RemittanceInformation.Message` field so multi-block payments are never truncated.
- When only structured blocks are present, `RemittanceInformation.Message` and `RemittanceInformation.CreditorReferenceInformation` still mirror PHP's legacy fallback behavior.

## Restrict accepted formats and custom date layouts

Accept only `camt.053.001.08` statements from a feed that emits a custom date format, rejecting unexpected message versions early.

### Complete code

```go
func parseStrictV08(xmlDoc string) (*camt.Message, error) {
	limits := camt.DefaultLimits()
	limits.MaxBytes = 2 << 20
	limits.MaxEntries = 5_000

	reader := camt.NewReader(
		camt.WithFormats(camt.FormatCamt053V08),
		camt.WithLimits(limits),
		camt.WithDateLayout("2006/01/02"),
	)
	return reader.ReadString(xmlDoc)
}
```

### How it works and pitfalls

- Any other namespace (for example `camt.053.001.02` or `camt.054.001.08`) fails with `camt.ErrUnsupportedFormat`.
- `Reader` is safe to store in a struct or package variable and reuse concurrently across worker goroutines.
