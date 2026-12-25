package camt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

var syntheticIBANPlaceholderRe = regexp.MustCompile(`\{\{SYNTHETIC_VALID_IBAN:([A-Z]{2}):([A-Z0-9]+)(?::(spaced|lower|spaced_lower))?\}\}`)

func expandSyntheticIBANTemplates(input string) (string, map[string]string) {
	redactions := map[string]string{}
	expanded := syntheticIBANPlaceholderRe.ReplaceAllStringFunc(input, func(match string) string {
		parts := syntheticIBANPlaceholderRe.FindStringSubmatch(match)
		cc := parts[1]
		bban := parts[2]
		mod := parts[3]
		iban := syntheticTestIBAN(cc, bban)
		canonical := "{{SYNTHETIC_VALID_IBAN:" + cc + ":" + bban + "}}"
		redactions[iban] = canonical
		switch mod {
		case "spaced":
			return spaceGroup4(iban)
		case "lower":
			return strings.ToLower(iban)
		case "spaced_lower":
			return strings.ToLower(spaceGroup4(iban))
		default:
			return iban
		}
	})
	return expanded, redactions
}

func spaceGroup4(s string) string {
	var parts []string
	for i := 0; i < len(s); i += 4 {
		end := i + 4
		if end > len(s) {
			end = len(s)
		}
		parts = append(parts, s[i:end])
	}
	return strings.Join(parts, " ")
}

func redactAny(v any, redactions map[string]string) any {
	if len(redactions) == 0 {
		return v
	}
	switch x := v.(type) {
	case string:
		out := x
		for raw, token := range redactions {
			out = strings.ReplaceAll(out, raw, token)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = redactAny(item, redactions)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = redactAny(val, redactions)
		}
		return out
	default:
		return v
	}
}

type conformanceCaseFile struct {
	Group string           `json:"group"`
	Cases []map[string]any `json:"cases"`
}

type conformanceFixtureFile struct {
	Group string `json:"group"`
	Cases []struct {
		ID  string         `json:"id"`
		Out map[string]any `json:"out"`
	} `json:"cases"`
}

func TestPHPConformanceFixtures(t *testing.T) {
	casesDir := filepath.Join("testdata", "cases")
	fixturesDir := filepath.Join("testdata", "conformance")
	if override := os.Getenv("CAMT_CONFORMANCE_DIR"); override != "" {
		casesDir = filepath.Join(override, "cases")
		fixturesDir = filepath.Join(override, "fixtures")
	}

	entries, err := os.ReadDir(casesDir)
	if err != nil {
		if os.IsNotExist(err) {
			t.Skip("no conformance cases synced yet")
		}
		t.Fatalf("read cases dir: %v", err)
	}

	groupsRun := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		groupsRun++
		groupName := strings.TrimSuffix(entry.Name(), ".json")
		t.Run(groupName, func(t *testing.T) {
			caseBytes, err := os.ReadFile(filepath.Join(casesDir, entry.Name()))
			if err != nil {
				t.Fatalf("read cases: %v", err)
			}
			fixBytes, err := os.ReadFile(filepath.Join(fixturesDir, entry.Name()))
			if err != nil {
				t.Fatalf("read fixtures: %v", err)
			}
			var cf conformanceCaseFile
			if err := json.Unmarshal(caseBytes, &cf); err != nil {
				t.Fatalf("unmarshal cases: %v", err)
			}
			var ff conformanceFixtureFile
			if err := json.Unmarshal(fixBytes, &ff); err != nil {
				t.Fatalf("unmarshal fixtures: %v", err)
			}
			expectedByID := make(map[string]map[string]any, len(ff.Cases))
			for _, fc := range ff.Cases {
				expectedByID[fc.ID] = fc.Out
			}

			for _, c := range cf.Cases {
				id, _ := c["id"].(string)
				expected, ok := expectedByID[id]
				if !ok {
					t.Errorf("case %q missing from fixture %s", id, entry.Name())
					continue
				}
				t.Run(id, func(t *testing.T) {
					actual := runConformanceCase(t, c)
					compareConformanceOutcome(t, id, expected, actual)
				})
			}
		})
	}
	if groupsRun == 0 {
		t.Skip("no conformance case files present yet")
	}
}

func compareConformanceOutcome(t *testing.T, id string, expected, actual map[string]any) {
	t.Helper()
	expOK, _ := expected["ok"].(bool)
	actOK, _ := actual["ok"].(bool)
	if expOK != actOK {
		t.Fatalf("case %s: ok = %v, want %v (expected=%v actual=%v)", id, actOK, expOK, expected, actual)
	}
	if !expOK {
		// Both failed; Go uses typed sentinel errors instead of PHP exception class names.
		return
	}
	// Normalize via JSON round-trip so types (slices, ints -> float64) match json.Unmarshal.
	actBytes, err := json.Marshal(actual)
	if err != nil {
		t.Fatalf("case %s: marshal actual: %v", id, err)
	}
	var actNorm map[string]any
	if err := json.Unmarshal(actBytes, &actNorm); err != nil {
		t.Fatalf("case %s: unmarshal actual: %v", id, err)
	}
	if !reflect.DeepEqual(expected, actNorm) {
		expPretty, _ := json.MarshalIndent(expected, "", "  ")
		actPretty, _ := json.MarshalIndent(actNorm, "", "  ")
		t.Errorf("case %s mismatch:\n--- want (PHP) ---\n%s\n--- got (Go) ---\n%s", id, expPretty, actPretty)
	}
}

func runConformanceCase(t *testing.T, c map[string]any) map[string]any {
	t.Helper()
	fn, _ := c["fn"].(string)
	switch fn {
	case "config.default":
		r := NewReader()
		fmts := make([]any, 0, len(r.Formats()))
		for _, f := range r.Formats() {
			fmts = append(fmts, map[string]any{
				"xml_ns": f.XMLNS(),
				"msg_id": f.MsgID(),
				"name":   f.Name(),
			})
		}
		return map[string]any{
			"ok":             true,
			"xsd_validation": r.StrictValidation(),
			"formats":        fmts,
		}

	case "config.disable_xsd":
		r := NewReader(WithoutXSDValidation())
		return map[string]any{
			"ok":             true,
			"xsd_validation": r.StrictValidation(),
		}

	case "reader.read_string":
		rawXML, _ := c["xml"].(string)
		expanded, redactions := expandSyntheticIBANTemplates(rawXML)
		r := makeConformanceReader(t, c)
		msg, err := r.ReadString(expanded)
		if err != nil {
			return map[string]any{"ok": false, "error": err.Error()}
		}
		return redactAny(map[string]any{
			"ok":      true,
			"message": dumpConformanceMessage(msg),
		}, redactions).(map[string]any)

	case "reader.read_file":
		r := makeConformanceReader(t, c)
		if missing, _ := c["missing"].(bool); missing {
			_, err := r.ReadFile(filepath.Join(t.TempDir(), "missing.xml"))
			if err != nil {
				return map[string]any{"ok": false, "error": err.Error()}
			}
			return map[string]any{"ok": true}
		}
		rawXML, _ := c["xml"].(string)
		expanded, redactions := expandSyntheticIBANTemplates(rawXML)
		path := filepath.Join(t.TempDir(), "case.xml")
		if err := os.WriteFile(path, []byte(expanded), 0o600); err != nil {
			t.Fatalf("write temp file: %v", err)
		}
		msg, err := r.ReadFile(path)
		if err != nil {
			return map[string]any{"ok": false, "error": err.Error()}
		}
		return redactAny(map[string]any{
			"ok":      true,
			"message": dumpConformanceMessage(msg),
		}, redactions).(map[string]any)

	case "iban.parse":
		rawIBAN, _ := c["iban"].(string)
		expanded, redactions := expandSyntheticIBANTemplates(rawIBAN)
		var cmpStr string
		hasCmp := false
		if eqRaw, ok := c["equals"].(string); ok {
			var cmpRed map[string]string
			cmpStr, cmpRed = expandSyntheticIBANTemplates(eqRaw)
			for k, v := range cmpRed {
				redactions[k] = v
			}
			hasCmp = true
		}
		iban, err := ParseIBAN(expanded)
		if err != nil {
			return map[string]any{"ok": false, "error": err.Error()}
		}
		res := map[string]any{
			"ok":         true,
			"normalized": iban.String(),
		}
		if hasCmp {
			res["equals"] = iban.Equals(cmpStr)
		}
		return redactAny(res, redactions).(map[string]any)

	case "money.create":
		ccy, _ := c["currency"].(string)
		amt, _ := c["amount"].(string)
		indStr, _ := c["indicator"].(string)
		m, err := ParseMoney(amt, ccy, CreditDebitIndicator(indStr))
		if err != nil {
			return map[string]any{"ok": false, "error": err.Error()}
		}
		return map[string]any{
			"ok":    true,
			"money": dumpConformanceMoney(&m),
		}

	case "date.decode":
		val, _ := c["value"].(string)
		var dt time.Time
		var err error
		if phpFmt, ok := c["format"].(string); ok && phpFmt != "" {
			dt, err = ParseDateWithLayout(val, phpFormatToGoLayout(phpFmt))
		} else {
			dt, err = ParseDate(val)
		}
		if err != nil {
			return map[string]any{"ok": false, "error": err.Error()}
		}
		return map[string]any{
			"ok":  true,
			"iso": dumpConformanceDate(&dt),
		}

	default:
		t.Fatalf("unknown conformance fn %q", fn)
		return nil
	}
}

func makeConformanceReader(t *testing.T, c map[string]any) *Reader {
	t.Helper()
	var opts []Option
	if rawFmts, ok := c["formats"].([]any); ok {
		var fmts []Format
		for _, item := range rawFmts {
			msgID, _ := item.(string)
			f, found := FormatByMsgID(msgID)
			if !found {
				t.Fatalf("unknown format msg_id %q", msgID)
			}
			fmts = append(fmts, f)
		}
		opts = append(opts, WithFormats(fmts...))
	}
	if xsd, ok := c["xsd_validation"].(bool); ok && !xsd {
		opts = append(opts, WithoutXSDValidation())
	}
	return NewReader(opts...)
}

// phpFormatToGoLayout maps the PHP date format letters Genkgo\Camt feeds use onto a Go layout.
// A backslash makes the next letter a literal, as in PHP.
func phpFormatToGoLayout(phpFmt string) string {
	s := strings.TrimPrefix(phpFmt, "!")
	repl := strings.NewReplacer(
		"Y", "2006",
		"m", "01",
		"d", "02",
		"H", "15",
		"i", "04",
		"s", "05",
		"P", "Z07:00",
	)
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			out.WriteByte(s[i+1])
			i++
			continue
		}
		out.WriteByte(s[i])
	}
	return repl.Replace(out.String())
}

func dumpConformanceDate(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format("2006-01-02T15:04:05-07:00")
}

func dumpConformanceMoney(m *Money) any {
	if m == nil {
		return nil
	}
	return map[string]any{
		"amount":   m.AmountString(),
		"currency": m.Currency(),
	}
}

func dumpConformanceAccount(a *Account) any {
	if a == nil {
		return nil
	}
	switch a.Kind {
	case AccountKindIBAN:
		return map[string]any{
			"kind":           "iban",
			"identification": a.Identification,
			"iban":           a.IBAN.String(),
			"name":           strPtrOrNil(a.Name),
		}
	case AccountKindOther:
		return map[string]any{
			"kind":           "other",
			"identification": a.Identification,
			"scheme_name":    strPtrOrNil(a.SchemeName),
			"issuer":         strPtrOrNil(a.Issuer),
		}
	case AccountKindBBAN:
		return map[string]any{
			"kind":           "bban",
			"identification": a.Identification,
			"bban":           a.Identification,
		}
	case AccountKindUPIC:
		return map[string]any{
			"kind":           "upic",
			"identification": a.Identification,
			"upic":           a.Identification,
		}
	case AccountKindProprietary:
		return map[string]any{
			"kind":           "proprietary",
			"identification": a.Identification,
			"id":             a.Identification,
		}
	default:
		return map[string]any{
			"kind":           "unknown",
			"identification": a.Identification,
		}
	}
}

func dumpConformanceAddress(a *Address) any {
	if a == nil {
		return nil
	}
	lines := a.AddressLines
	if lines == nil {
		lines = []string{}
	}
	return map[string]any{
		"country":              strPtrOrNil(a.Country),
		"country_sub_division": strPtrOrNil(a.CountrySubDivision),
		"department":           strPtrOrNil(a.Department),
		"sub_department":       strPtrOrNil(a.SubDepartment),
		"street_name":          strPtrOrNil(a.StreetName),
		"building_number":      strPtrOrNil(a.BuildingNumber),
		"post_code":            strPtrOrNil(a.PostCode),
		"town_name":            strPtrOrNil(a.TownName),
		"address_lines":        lines,
	}
}

func dumpConformanceContact(c *ContactDetails) any {
	if c == nil {
		return nil
	}
	return map[string]any{
		"name_prefix":   strPtrOrNil(c.NamePrefix),
		"name":          strPtrOrNil(c.Name),
		"phone_number":  strPtrOrNil(c.PhoneNumber),
		"mobile_number": strPtrOrNil(c.MobileNumber),
		"fax_number":    strPtrOrNil(c.FaxNumber),
		"email_address": strPtrOrNil(c.EmailAddress),
		"other":         strPtrOrNil(c.Other),
	}
}

func dumpConformanceIdentification(id *Identification) any {
	if id == nil {
		return nil
	}
	if id.Organisation != nil {
		o := id.Organisation
		return map[string]any{
			"kind":               "organisation",
			"identification":     strPtrOrNil(o.Identification),
			"bic":                strPtrOrNil(o.BIC),
			"ibei":               strPtrOrNil(o.IBEI),
			"bei":                strPtrOrNil(o.BEI),
			"eangln":             strPtrOrNil(o.EANGLN),
			"chips_universal_id": strPtrOrNil(o.CHIPSUniversalID),
			"duns":               strPtrOrNil(o.DUNS),
			"bank_party_id":      strPtrOrNil(o.BankPartyID),
			"tax_id":             strPtrOrNil(o.TaxID),
			"issuer":             strPtrOrNil(o.Issuer),
			"other_id":           strPtrOrNil(o.OtherID),
			"other_issuer":       strPtrOrNil(o.OtherIssuer),
			"other_scheme_name":  strPtrOrNil(o.OtherSchemeName),
			"other_type":         strPtrOrNil(o.OtherType),
		}
	}
	if id.Private != nil {
		p := id.Private
		return map[string]any{
			"kind":              "private",
			"identification":    strPtrOrNil(p.Identification),
			"birth_date":        dumpConformanceDate(p.BirthDate),
			"province_of_birth": strPtrOrNil(p.ProvinceOfBirth),
			"city_of_birth":     strPtrOrNil(p.CityOfBirth),
			"country_of_birth":  strPtrOrNil(p.CountryOfBirth),
			"other_id":          strPtrOrNil(p.OtherID),
			"other_issuer":      strPtrOrNil(p.OtherIssuer),
			"other_scheme_name": strPtrOrNil(p.OtherSchemeName),
		}
	}
	return nil
}

func dumpConformancePagination(p *Pagination) any {
	if p == nil {
		return nil
	}
	return map[string]any{
		"page_number": p.PageNumber,
		"last_page":   p.LastPage,
	}
}

func dumpConformanceBTC(btc *BankTransactionCode) any {
	if btc == nil {
		return nil
	}
	var domn any
	if btc.Domain != nil {
		var fmly any
		if btc.Domain.Family != nil {
			fmly = map[string]any{
				"code":            btc.Domain.Family.Code,
				"sub_family_code": btc.Domain.Family.SubFamilyCode,
			}
		}
		domn = map[string]any{
			"code":   btc.Domain.Code,
			"family": fmly,
		}
	}
	var prtry any
	if btc.Proprietary != nil {
		prtry = map[string]any{
			"code":   btc.Proprietary.Code,
			"issuer": btc.Proprietary.Issuer,
		}
	}
	return map[string]any{
		"domain":      domn,
		"proprietary": prtry,
	}
}

func dumpConformanceCharges(c *Charges) any {
	if c == nil {
		return nil
	}
	recs := make([]any, 0, len(c.Records))
	for i := range c.Records {
		r := &c.Records[i]
		recs = append(recs, map[string]any{
			"amount":                     dumpConformanceMoney(r.Amount),
			"charges_included_indicator": r.ChargesIncludedIndicator,
			"identification":             strPtrOrNil(r.Identification),
		})
	}
	return map[string]any{
		"total_charges_and_tax_amount": dumpConformanceMoney(c.TotalChargesAndTaxAmount),
		"records":                      recs,
	}
}

func dumpConformanceMessage(msg *Message) map[string]any {
	gh := msg.GroupHeader
	var origQuery any
	if gh.OriginalBusinessQuery != nil {
		q := gh.OriginalBusinessQuery
		origQuery = map[string]any{
			"message_id":      q.MessageID,
			"message_name_id": strPtrOrNil(q.MessageNameID),
			"created_on":      dumpConformanceDate(q.CreatedOn),
		}
	}
	var rcpt any
	if gh.MessageRecipient != nil {
		r := gh.MessageRecipient
		rcpt = map[string]any{
			"name":                 strPtrOrNil(r.Name),
			"address":              dumpConformanceAddress(r.Address),
			"country_of_residence": strPtrOrNil(r.CountryOfResidence),
			"contact_details":      dumpConformanceContact(r.ContactDetails),
			"identification":       dumpConformanceIdentification(r.Identification),
		}
	}

	records := make([]any, 0, len(msg.Records))
	for i := range msg.Records {
		rec := &msg.Records[i]
		balances := make([]any, 0, len(rec.Balances))
		for j := range rec.Balances {
			b := &rec.Balances[j]
			balances = append(balances, map[string]any{
				"type":   string(b.Type),
				"amount": dumpConformanceMoney(&b.Amount),
				"date":   dumpConformanceDate(&b.Date),
			})
		}
		entries := make([]any, 0, len(rec.Entries))
		for j := range rec.Entries {
			e := &rec.Entries[j]
			details := make([]any, 0, len(e.TransactionDetails))
			for k := range e.TransactionDetails {
				d := &e.TransactionDetails[k]
				var ref any
				if d.Reference != nil {
					rf := d.Reference
					props := make([]any, 0, len(rf.Proprietaries))
					for _, p := range rf.Proprietaries {
						props = append(props, map[string]any{
							"type":      strPtrOrNil(p.Type),
							"reference": strPtrOrNil(p.Reference),
						})
					}
					ref = map[string]any{
						"message_id":                           strPtrOrNil(rf.MessageID),
						"account_servicer_reference":           strPtrOrNil(rf.AccountServicerReference),
						"payment_information_id":               strPtrOrNil(rf.PaymentInformationID),
						"instruction_id":                       strPtrOrNil(rf.InstructionID),
						"end_to_end_id":                        strPtrOrNil(rf.EndToEndID),
						"uuid_end_to_end_reference":            strPtrOrNil(rf.UUIDEndToEndReference),
						"transaction_id":                       strPtrOrNil(rf.TransactionID),
						"mandate_id":                           strPtrOrNil(rf.MandateID),
						"cheque_number":                        strPtrOrNil(rf.ChequeNumber),
						"clearing_system_reference":            strPtrOrNil(rf.ClearingSystemReference),
						"account_owner_transaction_id":         strPtrOrNil(rf.AccountOwnerTransactionID),
						"account_servicer_transaction_id":      strPtrOrNil(rf.AccountServicerTransactionID),
						"market_infrastructure_transaction_id": strPtrOrNil(rf.MarketInfrastructureTransactionID),
						"processing_id":                        strPtrOrNil(rf.ProcessingID),
						"proprietaries":                        props,
					}
				}
				parties := make([]any, 0, len(d.RelatedParties))
				for pIdx := range d.RelatedParties {
					rp := &d.RelatedParties[pIdx]
					parties = append(parties, map[string]any{
						"role":           string(rp.Role),
						"name":           strPtrOrNil(rp.Name),
						"address":        dumpConformanceAddress(rp.Address),
						"identification": dumpConformanceIdentification(rp.Identification),
						"account":        dumpConformanceAccount(rp.Account),
					})
				}
				agents := make([]any, 0, len(d.RelatedAgents))
				for _, ra := range d.RelatedAgents {
					agents = append(agents, map[string]any{
						"role": string(ra.Role),
						"name": ra.Name,
						"bic":  ra.BIC,
					})
				}
				var rmt any
				if d.RemittanceInformation != nil {
					ri := d.RemittanceInformation
					ustrd := make([]any, 0, len(ri.UnstructuredBlocks))
					for _, u := range ri.UnstructuredBlocks {
						ustrd = append(ustrd, u.Message)
					}
					strd := make([]any, 0, len(ri.StructuredBlocks))
					for _, s := range ri.StructuredBlocks {
						var cri any
						if s.CreditorReferenceInformation != nil {
							c := s.CreditorReferenceInformation
							cri = map[string]any{
								"ref":         strPtrOrNil(c.Ref),
								"code":        strPtrOrNil(c.Code),
								"proprietary": strPtrOrNil(c.Proprietary),
							}
						}
						strd = append(strd, map[string]any{
							"additional_remittance_information": strPtrOrNil(s.AdditionalRemittanceInformation),
							"creditor_reference_information":    cri,
						})
					}
					var legacyCri any
					if ri.CreditorReferenceInformation != nil {
						c := ri.CreditorReferenceInformation
						legacyCri = map[string]any{
							"ref":         strPtrOrNil(c.Ref),
							"code":        strPtrOrNil(c.Code),
							"proprietary": strPtrOrNil(c.Proprietary),
						}
					}
					rmt = map[string]any{
						"message":                        strPtrOrNil(ri.Message),
						"creditor_reference_information": legacyCri,
						"unstructured_blocks":            ustrd,
						"structured_blocks":              strd,
					}
				}
				var rltdDates any
				if d.RelatedDates != nil {
					rltdDates = map[string]any{
						"acceptance_date_time": dumpConformanceDate(&d.RelatedDates.AcceptanceDateTime),
					}
				}
				var rtrInfo any
				if d.ReturnInformation != nil {
					rtrInfo = map[string]any{
						"code":                   d.ReturnInformation.Code,
						"additional_information": d.ReturnInformation.AdditionalInformation,
					}
				}
				var detCdi any
				if d.CreditDebitIndicator != nil {
					detCdi = string(*d.CreditDebitIndicator)
				}
				details = append(details, map[string]any{
					"credit_debit_indicator":             detCdi,
					"reference":                          ref,
					"related_parties":                    parties,
					"related_agents":                     agents,
					"remittance_information":             rmt,
					"related_dates":                      rltdDates,
					"return_information":                 rtrInfo,
					"additional_transaction_information": strPtrOrNil(d.AdditionalTransactionInformation),
					"bank_transaction_code":              dumpConformanceBTC(d.BankTransactionCode),
					"charges":                            dumpConformanceCharges(d.Charges),
					"amount_details":                     dumpConformanceMoney(d.AmountDetails),
					"amount":                             dumpConformanceMoney(d.Amount),
				})
			}
			var entCdi any
			if e.CreditDebitIndicator != nil {
				entCdi = string(*e.CreditDebitIndicator)
			}
			entries = append(entries, map[string]any{
				"index":                      e.Index,
				"amount":                     dumpConformanceMoney(&e.Amount),
				"credit_debit_indicator":     entCdi,
				"booking_date":               dumpConformanceDate(e.BookingDate),
				"value_date":                 dumpConformanceDate(e.ValueDate),
				"additional_info":            e.AdditionalInfo,
				"reversal_indicator":         e.ReversalIndicator,
				"reference":                  strPtrOrNil(e.Reference),
				"account_servicer_reference": strPtrOrNil(e.AccountServicerReference),
				"batch_payment_id":           strPtrOrNil(e.BatchPaymentID),
				"status":                     strPtrOrNil(e.Status),
				"bank_transaction_code":      dumpConformanceBTC(e.BankTransactionCode),
				"charges":                    dumpConformanceCharges(e.Charges),
				"transaction_details":        details,
			})
		}
		records = append(records, map[string]any{
			"kind":                       string(rec.Kind),
			"id":                         rec.ID,
			"created_on":                 dumpConformanceDate(rec.CreatedOn),
			"account":                    dumpConformanceAccount(&rec.Account),
			"pagination":                 dumpConformancePagination(rec.Pagination),
			"electronic_sequence_number": strPtrOrNil(rec.ElectronicSequenceNumber),
			"legal_sequence_number":      strPtrOrNil(rec.LegalSequenceNumber),
			"copy_duplicate_indicator":   strPtrOrNil(rec.CopyDuplicateIndicator),
			"from_date":                  dumpConformanceDate(rec.FromDate),
			"to_date":                    dumpConformanceDate(rec.ToDate),
			"additional_information":     strPtrOrNil(rec.AdditionalInformation),
			"balances":                   balances,
			"entries":                    entries,
		})
	}

	iterCount := 0
	iterRecordIDs := []any{}
	for entry := range msg.Entries() {
		iterCount++
		iterRecordIDs = append(iterRecordIDs, msg.Records[entry.RecordIndex].ID)
	}

	return map[string]any{
		"format": map[string]any{
			"xml_ns": msg.MessageFormat.XMLNS(),
			"msg_id": msg.MessageFormat.MsgID(),
			"name":   msg.MessageFormat.Name(),
		},
		"group_header": map[string]any{
			"message_id":              gh.MessageID,
			"created_on":              dumpConformanceDate(&gh.CreatedOn),
			"additional_information":  strPtrOrNil(gh.AdditionalInformation),
			"message_recipient":       rcpt,
			"pagination":              dumpConformancePagination(gh.Pagination),
			"original_business_query": origQuery,
		},
		"records":                   records,
		"entry_iterator_count":      iterCount,
		"entry_iterator_record_ids": iterRecordIDs,
	}
}

func strPtrOrNil(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}
