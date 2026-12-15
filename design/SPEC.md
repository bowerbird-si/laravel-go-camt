# Design specification: `laravel-go-camt`

Port of `genkgo/camt` `2.11.0` (MIT, commit `96ffa7613d0d79d19de3c45b9017c5958527f5df`) to Go and Laravel for Go.

## 1. Scope and supported formats

`laravel-go-camt` parses all 12 ISO 20022 CAMT message formats registered by `Genkgo\Camt\Config::getDefault()`:

| Family | MsgID | XML Namespace | Root Element | Record Element |
| --- | --- | --- | --- | --- |
| Report (`camt.052`) | `camt.052.001.01` | `urn:iso:std:iso:20022:tech:xsd:camt.052.001.01` | `BkToCstmrAcctRptV01` | `Rpt` |
| Report (`camt.052`) | `camt.052.001.02` | `urn:iso:std:iso:20022:tech:xsd:camt.052.001.02` | `BkToCstmrAcctRpt` | `Rpt` |
| Report (`camt.052`) | `camt.052.001.04` | `urn:iso:std:iso:20022:tech:xsd:camt.052.001.04` | `BkToCstmrAcctRpt` | `Rpt` |
| Report (`camt.052`) | `camt.052.001.06` | `urn:iso:std:iso:20022:tech:xsd:camt.052.001.06` | `BkToCstmrAcctRpt` | `Rpt` |
| Report (`camt.052`) | `camt.052.001.08` | `urn:iso:std:iso:20022:tech:xsd:camt.052.001.08` | `BkToCstmrAcctRpt` | `Rpt` |
| Statement (`camt.053`) | `camt.053.001.02` | `urn:iso:std:iso:20022:tech:xsd:camt.053.001.02` | `BkToCstmrStmt` | `Stmt` |
| Statement (`camt.053`) | `camt.053.001.03` | `urn:iso:std:iso:20022:tech:xsd:camt.053.001.03` | `BkToCstmrStmt` | `Stmt` |
| Statement (`camt.053`) | `camt.053.001.04` | `urn:iso:std:iso:20022:tech:xsd:camt.053.001.04` | `BkToCstmrStmt` | `Stmt` |
| Statement (`camt.053`) | `camt.053.001.08` | `urn:iso:std:iso:20022:tech:xsd:camt.053.001.08` | `BkToCstmrStmt` | `Stmt` |
| Notification (`camt.054`) | `camt.054.001.02` | `urn:iso:std:iso:20022:tech:xsd:camt.054.001.02` | `BkToCstmrDbtCdtNtfctn` | `Ntfctn` |
| Notification (`camt.054`) | `camt.054.001.04` | `urn:iso:std:iso:20022:tech:xsd:camt.054.001.04` | `BkToCstmrDbtCdtNtfctn` | `Ntfctn` |
| Notification (`camt.054`) | `camt.054.001.08` | `urn:iso:std:iso:20022:tech:xsd:camt.054.001.08` | `BkToCstmrDbtCdtNtfctn` | `Ntfctn` |

## 2. Package layout

- Root package `camt` (`github.com/bowerbird-si/laravel-go-camt`): framework-free, standard-library-only core parser, money/IBAN/date primitives, and CAMT domain models.
- Subpackage `laravelcamt` (`github.com/bowerbird-si/laravel-go-camt/laravelcamt`): thin Laravel for Go adapter providing `Config`, `Package.Register`, `From(ctx)`, and `Importer.ParseUpload(*web.Upload)`.

## 3. Upstream dependencies replaced natively

1. **`moneyphp/money`** — Replaced by `camt.Money` and `camt.ParseMoney`, using exact integer arithmetic (`int64` minor units) and an embedded ISO 4217 currency subunit table. Zero floating-point conversion is used.
2. **`jschaedl/iban-validation`** — Replaced by `camt.IBAN` and `camt.ParseIBAN`, implementing normalization (whitespace removal, optional leading `IBAN` prefix, ASCII uppercasing), ISO 13616 country-length checks, and ISO 7064 mod-97-10 checksum verification.
3. **`ext-dom` / `ext-libxml` XSD validation** — Replaced by pure-Go streaming XML parsing and structural validation (`WithStrictValidation(true)` by default), avoiding C/libxml2 dependencies and DTD/XXE exposure while checking required CAMT message structure, element types, currencies, dates, and indicators.

## 4. Compatibility nuances with `genkgo/camt` 2.11.0

- **Related party ordering:** For each `<RltdPties>` element, parties are emitted in order: `Creditor` (`Cdtr`), `UltimateCreditor` (`UltmtCdtr`), `Debtor` (`Dbtr`), `UltimateDebtor` (`UltmtDbtr`). Both camt v02–v06 direct children and camt v08 `<Pty>` / `<Agt><FinInstnId>` wrappers are supported.
- **Related agent ordering:** For each `<RltdAgts>` element, agents are emitted in order: `CreditorAgent` (`CdtrAgt`), `DebtorAgent` (`DbtrAgt`). BIC is read from `BIC` or `BICFI` (`BICFI` only in camt.054, matching upstream).
- **Entry status:** Supports both camt v02–v06 text (`<Sts>BOOK</Sts>`) and camt v08 substructure (`<Sts><Cd>BOOK</Cd></Sts>` or `<Sts><Prtry>...</Prtry></Sts>`).
- **Balance types:** Maps `OPBD`/`PRCD` -> `opening`, `OPAV` -> `opening_available`, `CLBD` -> `closing`, `CLAV` -> `closing_available`, `FWAV` -> `forward_available`, `INFO` -> `information`, `ITBD` -> `interim`, `ITAV` -> `interim_available`, `XPCD` -> `expected_credit`. Unknown balance type codes are ignored, matching upstream.
- **Remittance information:** Preserves all `<Ustrd>` blocks and all `<Strd>` blocks (`CdtrRefInf` + `AddtlRmtInf`), plus legacy convenience accessors (`Message` from first unstructured block or first structured `CdtrRefInf.Ref` when no unstructured block exists, and `CreditorReferenceInformation`).
- **camt.054 v04/v08 group header:** Decodes `<OrgnlBizQry>` (`MsgId`, `MsgNmId`, `CreDtTm`) into `GroupHeader.OriginalBusinessQuery`.
- **camt.054 notifications:** `<Ntfctn><CreDtTm>` is optional (`*time.Time`), and notifications have no balances.
- **Concurrency:** `Reader` is immutable after construction and safe for concurrent reuse; the matched `Format` is returned on `Message.MessageFormat` rather than mutating reader state.

## 5. Synthetic data rule

All fixtures, tests, and documentation use exclusively provably unassignable or checksum-invalid identifiers (for example IBANs with check digits `00` such as `BE00000000000000`, `example.com` / `example.test` emails, synthetic BICs, and fictional names such as `Jane Van Placeholder`). A repository scan test fails if any committed file contains a checksum-valid IBAN or a valid Belgian enterprise number.
