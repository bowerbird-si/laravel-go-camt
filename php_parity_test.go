package camt

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// parityDocument builds a document of the given format: a group header and one
// record with an Id, a CreDtTm, an Other account and whatever body holds.
func parityDocument(t *testing.T, msgID, recordBody string) string {
	t.Helper()
	f, ok := FormatByMsgID(msgID)
	if !ok {
		t.Fatalf("unknown format %q", msgID)
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?><Document xmlns="%s"><%s><GrpHdr><MsgId>MSG-PARITY-1</MsgId><CreDtTm>2026-06-15T10:00:00Z</CreDtTm></GrpHdr><%s><Id>REC-PARITY-1</Id><CreDtTm>2026-06-15T10:00:00Z</CreDtTm><Acct><Id><Othr><Id>EXAMPLE-ACCOUNT</Id></Othr></Id></Acct>%s</%s></%s></Document>`,
		f.xmlNS, f.rootElement, f.recordTag, recordBody, f.recordTag, f.rootElement)
}

const (
	parityRecordStart = `<Id>REC-PARITY-1</Id>`
	parityAccount     = `<Acct><Id><Othr><Id>EXAMPLE-ACCOUNT</Id></Othr></Id></Acct>`
	parityBalance     = `<Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-06-15</Dt></Dt></Bal>`
)

// parityEntry is an entry with a status in the form the version uses.
func parityEntry(version, extra string) string {
	status := `<Sts>BOOK</Sts>`
	if version == "08" {
		status = `<Sts><Cd>BOOK</Cd></Sts>`
	}
	return `<Ntry><Amt Ccy="EUR">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd>` + status + `<BkTxCd/>` + extra + `</Ntry>`
}

func mustParse(t *testing.T, r *Reader, doc string) *Message {
	t.Helper()
	msg, err := r.ReadString(doc)
	if err != nil {
		t.Fatalf("ReadString: %v", err)
	}
	return msg
}

func mustRefuse(t *testing.T, r *Reader, doc string) error {
	t.Helper()
	_, err := r.ReadString(doc)
	if err == nil {
		t.Fatalf("ReadString accepted the document")
	}
	return err
}

// TestParseDateReadsTheFormsPHPReads pins the date forms PHP's DateTimeImmutable
// constructor reads in an ISO 20022 document, with the two forms XML Schema
// allows beyond the usual ranges, and the ones the port refuses.
func TestParseDateReadsTheFormsPHPReads(t *testing.T) {
	utc := time.FixedZone("", 0)
	cases := []struct {
		value string
		want  time.Time
	}{
		{"2026-06-15", time.Date(2026, 6, 15, 0, 0, 0, 0, utc)},
		{" 2026-06-15", time.Date(2026, 6, 15, 0, 0, 0, 0, utc)},
		{"2026-06-15 ", time.Date(2026, 6, 15, 0, 0, 0, 0, utc)},
		{"\t2026-06-15\n", time.Date(2026, 6, 15, 0, 0, 0, 0, utc)},
		{"2026-06-15\u00a0", time.Date(2026, 6, 15, 0, 0, 0, 0, utc)},
		{"\u00a02026-06-15\u00a0", time.Date(2026, 6, 15, 0, 0, 0, 0, utc)},
		{"2026-06-15Z", time.Date(2026, 6, 15, 0, 0, 0, 0, utc)},
		{"2026-06-15z", time.Date(2026, 6, 15, 0, 0, 0, 0, utc)},
		{"2026-06-15+02:00", time.Date(2026, 6, 15, 0, 0, 0, 0, time.FixedZone("", 7200))},
		{"2026-06-15+0200", time.Date(2026, 6, 15, 0, 0, 0, 0, time.FixedZone("", 7200))},
		{"2026-06-15T10:30:45Z", time.Date(2026, 6, 15, 10, 30, 45, 0, utc)},
		{"2026-06-15t10:30:45z", time.Date(2026, 6, 15, 10, 30, 45, 0, utc)},
		{"2026-06-15 10:30:45", time.Date(2026, 6, 15, 10, 30, 45, 0, utc)},
		{"2026-06-15T10:30:45+02:00", time.Date(2026, 6, 15, 10, 30, 45, 0, time.FixedZone("", 7200))},
		{"2026-06-15T10:30:45+0200", time.Date(2026, 6, 15, 10, 30, 45, 0, time.FixedZone("", 7200))},
		{"2026-06-15T10:30:45-05:30", time.Date(2026, 6, 15, 10, 30, 45, 0, time.FixedZone("", -19800))},
		{"2026-06-15T10:30:45.5Z", time.Date(2026, 6, 15, 10, 30, 45, 500_000_000, utc)},
		{"2026-06-15T10:30:45.5", time.Date(2026, 6, 15, 10, 30, 45, 500_000_000, utc)},
		{"2026-06-15T10:30:45.123456789Z", time.Date(2026, 6, 15, 10, 30, 45, 123_456_789, utc)},
		{"0000-01-01", time.Date(0, 1, 1, 0, 0, 0, 0, utc)},
		{"9999-12-31", time.Date(9999, 12, 31, 0, 0, 0, 0, utc)},
		// XML Schema allows the leap second and the hour 24; PHP places them on the moment they name.
		{"2026-06-30T23:59:60Z", time.Date(2026, 7, 1, 0, 0, 0, 0, utc)},
		{"2026-06-15T12:34:60+01:00", time.Date(2026, 6, 15, 12, 35, 0, 0, time.FixedZone("", 3600))},
		{"2026-12-31T24:00:00+01:00", time.Date(2027, 1, 1, 0, 0, 0, 0, time.FixedZone("", 3600))},
		{"2024-02-28T24:00:00", time.Date(2024, 2, 29, 0, 0, 0, 0, utc)},
		// PHP reads an hour up to 24, a minute up to 59 and a second up to 60, whatever the other
		// fields hold, and places them on the moment they name.
		{"2026-06-15T24:00:00Z", time.Date(2026, 6, 16, 0, 0, 0, 0, utc)},
		{"2026-06-15T24:30:00Z", time.Date(2026, 6, 16, 0, 30, 0, 0, utc)},
		{"2026-06-15T24:00:60Z", time.Date(2026, 6, 16, 0, 1, 0, 0, utc)},
		{"2026-06-15T24:59:60Z", time.Date(2026, 6, 16, 1, 0, 0, 0, utc)},
		{"2026-06-15T23:59:60Z", time.Date(2026, 6, 16, 0, 0, 0, 0, utc)},
	}
	for _, tc := range cases {
		got, err := ParseDate(tc.value)
		if err != nil {
			t.Errorf("ParseDate(%q): %v", tc.value, err)
			continue
		}
		if !got.Equal(tc.want) || got.String() != tc.want.String() {
			t.Errorf("ParseDate(%q) = %v, want %v", tc.value, got, tc.want)
		}
	}

	refused := []string{
		"",                       // empty
		"2026-06-15T10:30:45,5Z", // a comma before the fraction: PHP refuses it too
		"2026-13-01",             // PHP refuses month 13 as well
		"2026-06-31",
		"2026-02-30", // PHP moves it to March; the port refuses an impossible date
		"2026-06-15T25:00:00Z",
		"2026-06-30T23:59:61Z",
		"2026-02-30T24:00:00Z",
		// A field beyond its range is refused whatever the other fields hold: one of the two
		// forms above does not make the port carry the others.
		"2026-06-15T25:00:60Z",
		"2026-06-15T47:00:60Z",
		"2026-06-15T12:75:60Z",
		"2026-06-15T24:99:99Z",
		"2026-06-15T12:60:00Z",
		"2026-06-15T24:00:61Z",
		"2026-06-15T10:65:00Z",
		"2026-06-15T10:30:65Z",
		"2026-06-15T10:30",     // no seconds
		"2026-06-15x10:30:45Z", // only T, t or a space
		"2026-06-15T10:30:45.", // no digits after the dot
		"2026-06-15T10:30:45+24:00",
		"2026-06-15T10:30:45Zx",
		"2026-06-15-",
		"2026-06-15\u205f", // PHP skips ASCII whitespace and a no-break space only
		// Formats PHP's constructor reads as well; an ISO 20022 document never carries them.
		"2026-1-5", "20260615", "2026/06/15", "tomorrow", "@1700000000", "not-a-date",
	}
	for _, value := range refused {
		if _, err := ParseDate(value); !errors.Is(err, ErrInvalidDate) {
			t.Errorf("ParseDate(%q) error = %v, want ErrInvalidDate", value, err)
		}
	}

	// A layout is read character by character, as PHP's createFromFormat() does, and what it
	// leaves out is 1970-01-01T00:00:00Z, as it is in PHP with `!` in the format.
	got, err := ParseDateWithLayout("03/10", "01/02")
	if want := time.Date(1970, 3, 10, 0, 0, 0, 0, time.UTC); err != nil || !got.Equal(want) {
		t.Errorf("ParseDateWithLayout(\"03/10\", \"01/02\") = %v, %v; want %v", got, err, want)
	}
	for _, value := range []string{" 03/10", "03/10 ", ""} {
		if _, err := ParseDateWithLayout(value, "01/02"); !errors.Is(err, ErrInvalidDate) {
			t.Errorf("ParseDateWithLayout(%q) error = %v, want ErrInvalidDate", value, err)
		}
	}
}

// TestHour24AndSecond60ArePlacedInDocuments pins, in a document, that an hour 24 or a second 60
// is placed on the moment it names, as PHP places it. With validation off PHP reads these too;
// with it on its XSD validation refuses all but 24:00:00, where the port's validation reads every
// date its decoder reads.
func TestHour24AndSecond60ArePlacedInDocuments(t *testing.T) {
	utc := time.FixedZone("", 0)
	for date, want := range map[string]time.Time{
		"2026-06-15T24:00:00Z": time.Date(2026, 6, 16, 0, 0, 0, 0, utc),
		"2026-06-15T24:30:00Z": time.Date(2026, 6, 16, 0, 30, 0, 0, utc),
		"2026-06-15T23:59:60Z": time.Date(2026, 6, 16, 0, 0, 0, 0, utc),
	} {
		doc := strings.Replace(parityDocument(t, "camt.053.001.02", parityBalance+parityEntry("02", "")), "2026-06-15T10:00:00Z", date, 1)
		got := mustParse(t, NewReader(WithoutXSDValidation()), doc).GroupHeader.CreatedOn
		if !got.Equal(want) {
			t.Errorf("group header date %s = %v, want %v", date, got, want)
		}
	}
}

func TestStatusTextKeepsItsSpaces(t *testing.T) {
	// PHP takes `(string) $xmlEntry->Sts` as it is.
	entry := strings.Replace(parityEntry("02", ""), "<Sts>BOOK</Sts>", "<Sts> BOOK </Sts>", 1)
	msg := mustParse(t, NewReader(), parityDocument(t, "camt.053.001.02", parityBalance+entry))
	if status := msg.Records[0].Entries[0].Status; status == nil || *status != " BOOK " {
		t.Errorf("Status = %v, want %q", status, " BOOK ")
	}
}

func TestTextIsReadAsWritten(t *testing.T) {
	info := func(content string) string {
		entry := parityEntry("02", "<AddtlNtryInf>"+content+"</AddtlNtryInf>")
		return mustParse(t, NewReader(), parityDocument(t, "camt.053.001.02", parityBalance+entry)).Records[0].Entries[0].AdditionalInfo
	}
	if got := info(" Jane &amp; Co "); got != " Jane & Co " {
		t.Errorf("text with spaces and an entity = %q", got)
	}
	// XML 1.0: CRLF and a lone CR become LF; a reference to CR keeps it.
	if got := info("a&#13;b\rc\r\nd"); got != "a\rb\nc\nd" {
		t.Errorf("line ends = %q", got)
	}
	if got := info("a<!-- note -->b<![CDATA[ & <x>]]>"); got != "ab & <x>" {
		t.Errorf("comment and CDATA = %q", got)
	}
}

func TestOnlyWellFormedXMLIsRead(t *testing.T) {
	doc := parityDocument(t, "camt.053.001.02", parityBalance+parityEntry("02", ""))
	lenient := NewReader(WithoutXSDValidation())

	// Whitespace, comments and processing instructions may surround the root element.
	noDeclaration := strings.TrimPrefix(doc, `<?xml version="1.0" encoding="UTF-8"?>`)
	latin1 := strings.Replace(doc, `encoding="UTF-8"`, `encoding="ISO-8859-1"`, 1)
	for _, accepted := range []string{
		doc + "\n  ", doc + "<!-- after the root -->", doc + "<?pi data?>", "\n\t" + noDeclaration,
		latin1, // ASCII bytes read the same whatever the declaration says
	} {
		if _, err := lenient.ReadString(accepted); err != nil {
			t.Errorf("refused a document with whitespace, a comment or a processing instruction around the root: %v", err)
		}
	}
	for _, refused := range []string{doc + "trailing", "leading" + doc, doc + "<![CDATA[x]]>", doc + "&amp;", doc + "<Extra/>"} {
		if _, err := lenient.ReadString(refused); !errors.Is(err, ErrInvalidXML) {
			t.Errorf("content outside the root was not refused with ErrInvalidXML: %v", err)
		}
	}

	// The XML declaration comes first and once, xml is no target in another spelling, and a
	// target is followed by whitespace when there is an instruction.
	for _, refused := range []string{
		" " + doc, "\t" + doc, "<!-- before -->" + doc, doc + "<?xml version=\"1.0\"?>", "\ufeff\ufeff" + doc,
		strings.Replace(doc, "<?xml version", "<?XML version", 1), strings.Replace(doc, "<?xml ", "<?xmlversion=\"1.0\" ", 1),
		strings.Replace(doc, "<GrpHdr>", "<GrpHdr><?pi=1?><?pi x?><?pi?>", 1),
	} {
		if _, err := lenient.ReadString(refused); !errors.Is(err, ErrInvalidXML) {
			t.Errorf("a misplaced or malformed declaration was not refused with ErrInvalidXML: %v", err)
		}
	}
	// Other things libxml2 refuses too: two hyphens in a comment, a repeated attribute, a raw `<`
	// in an attribute value, an attribute without quotes.
	for _, malformed := range []string{
		strings.Replace(doc, "</BkToCstmrStmt>", "<!-- a -- b --></BkToCstmrStmt>", 1),
		strings.Replace(doc, "<BkToCstmrStmt>", `<BkToCstmrStmt x="1" x="2">`, 1),
		strings.Replace(doc, "<BkToCstmrStmt>", `<BkToCstmrStmt x="a<b">`, 1),
		strings.Replace(doc, "<BkToCstmrStmt>", `<BkToCstmrStmt x=1>`, 1),
		strings.Replace(doc, "</Document>", "\x00</Document>", 1),
	} {
		if _, err := lenient.ReadString(malformed); !errors.Is(err, ErrInvalidXML) {
			t.Errorf("malformed markup was not refused with ErrInvalidXML: %v", err)
		}
	}
	// A document that declares XML 1.1 is read, as libxml2 reads it for PHP.
	if _, err := lenient.ReadString(strings.Replace(doc, `version="1.0"`, `version="1.1"`, 1)); err != nil {
		t.Errorf("refused a document that declares XML 1.1: %v", err)
	}

	// XML 1.0 keeps control characters and surrogates out of a document, raw or through a
	// reference. encoding/xml reads a surrogate reference as U+FFFD instead of refusing it.
	illegal := []string{
		"a\x01b", "a\x0bb", "a\x0cc", "a\x00b",
		"a&#1;b", "a&#x0B;b", "a&#0;b", "a&#xFFFE;b", "a&#xFFFF;b", "a&#x110000;b",
		"a&#xD800;b", "a&#55296;b", "a&#57343;b", "a&#Xdc00;b", "a&#x0000DFFF;b",
	}
	for _, content := range illegal {
		entry := parityEntry("02", "<AddtlNtryInf>"+content+"</AddtlNtryInf>")
		if _, err := lenient.ReadString(parityDocument(t, "camt.053.001.02", parityBalance+entry)); !errors.Is(err, ErrInvalidXML) {
			t.Errorf("content %q was not refused with ErrInvalidXML: %v", content, err)
		}
	}
	entry := parityEntry("02", "<AddtlNtryInf>a<![CDATA[\x01]]>b</AddtlNtryInf>")
	if _, err := lenient.ReadString(parityDocument(t, "camt.053.001.02", parityBalance+entry)); !errors.Is(err, ErrInvalidXML) {
		t.Errorf("a control character in CDATA was not refused: %v", err)
	}
	for _, value := range []string{"&#1;", "&#xD800;", "&#55348;"} {
		if _, err := lenient.ReadString(strings.Replace(doc, "<BkToCstmrStmt>", `<BkToCstmrStmt x="`+value+`">`, 1)); !errors.Is(err, ErrInvalidXML) {
			t.Errorf("a forbidden character reference in an attribute (%s) was not refused: %v", value, err)
		}
	}
	// Only XML's five predefined entities: HTML entities are refused.
	entry = parityEntry("02", "<AddtlNtryInf>&nbsp;&copy;&eacute;</AddtlNtryInf>")
	if _, err := lenient.ReadString(parityDocument(t, "camt.053.001.02", parityBalance+entry)); !errors.Is(err, ErrInvalidXML) {
		t.Errorf("an HTML entity was not refused: %v", err)
	}

	// The same characters in a comment or a processing instruction, a comment that ends with three
	// hyphens, `]]>` in character data, and a control character in a name: libxml2 refuses each,
	// wherever it stands.
	inside := func(markup string) string {
		return strings.Replace(doc, "<BkToCstmrStmt>", "<BkToCstmrStmt>"+markup, 1)
	}
	for _, malformed := range []string{
		"<!-- a\x01b -->" + doc, inside("<!-- a\x01b -->"), doc + "<!-- a\x01b -->", inside("<!-- a\x1fb -->"),
		inside("<?pi a\x01b?>"), doc + "<?pi a\x01b?>", inside("<!-- a --->"),
		strings.Replace(doc, "<MsgId>", "<MsgId>]]>", 1),
		strings.Replace(doc, "<MsgId>MSG-PARITY-1", "<MsgId>MSG-PARITY-1]]>", 1),
		strings.Replace(doc, "<GrpHdr>", "<Gr\x01Hdr>", 1),
		strings.Replace(doc, "<Amt Ccy=", "<Amt C\x01cy=", 1),
	} {
		if _, err := lenient.ReadString(malformed); !errors.Is(err, ErrInvalidXML) {
			t.Errorf("markup libxml2 refuses was read: %.44q: %v", malformed[38:], err)
		}
	}
	// What libxml2 reads: DEL in a comment, a comment that starts with a hyphen or holds `]]>`, a
	// processing instruction without an instruction or with markup in it, `]]` in character data,
	// `]]>` in an attribute value, and a CDATA section.
	for _, read := range []string{
		inside("<!-- a\x7fb -->"), inside("<!--- a -->"), inside("<!-- a]]>b -->"), inside("<?pi?>"),
		inside("<?pi a<b&amp;c?>"),
		strings.Replace(doc, "<MsgId>", "<MsgId>]]", 1),
		strings.Replace(doc, "<BkToCstmrStmt>", `<BkToCstmrStmt x="a]]>b">`, 1),
		strings.Replace(doc, "<MsgId>", "<MsgId><![CDATA[MSG-PARITY-1]]>", 1),
	} {
		if _, err := lenient.ReadString(read); err != nil {
			t.Errorf("refused what libxml2 reads: %.44q: %v", read[38:], err)
		}
	}
	for _, content := range []string{
		"a\tb", "a\nb", "a\rb", "a&#9;b", "a&#10;b", "a&#13;b", "a&#x20AC;b", "a&lt;&gt;&apos;&quot;&amp;b",
		"a&#55295;b", "a&#57344;b", "a&#x00D7FF;b", "a&#xFFFD;b", "a\uFFFDb",
	} {
		entry = parityEntry("02", "<AddtlNtryInf>"+content+"</AddtlNtryInf>")
		if _, err := lenient.ReadString(parityDocument(t, "camt.053.001.02", parityBalance+entry)); err != nil {
			t.Errorf("refused %q: %v", content, err)
		}
	}
}

func TestAttributeValuesAreBoundedLikeText(t *testing.T) {
	doc := parityDocument(t, "camt.053.001.02", parityBalance+parityEntry("02", ""))
	limits := DefaultLimits()
	limits.MaxTextBytes = 64
	if _, err := NewReader(WithLimits(limits)).ReadString(doc); err != nil {
		t.Fatalf("a document within the limit: %v", err)
	}
	// The xmlns attribute of the root is 46 bytes long.
	limits.MaxTextBytes = 16
	if _, err := NewReader(WithLimits(limits)).ReadString(doc); !errors.Is(err, ErrLimitExceeded) {
		t.Errorf("a long attribute value: %v, want ErrLimitExceeded", err)
	}
}

// TestStrictModeFollowsTheXSD checks strict mode against the XSD of each format
// and against PHP: it never refuses what the XSD accepts, it refuses what the
// XSD requires, and with validation off PHP reads the same documents leniently.
func TestStrictModeFollowsTheXSD(t *testing.T) {
	strict := NewReader()
	lenient := NewReader(WithoutXSDValidation())
	details := func(inner string) string { return `<NtryDtls><TxDtls>` + inner + `</TxDtls></NtryDtls>` }
	balanceType := `<Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp>`
	// The record's CreDtTm is the one followed by the account.
	withoutRecordDate := func(doc string) string {
		return strings.Replace(doc, "<CreDtTm>2026-06-15T10:00:00Z</CreDtTm>"+parityAccount, parityAccount, 1)
	}

	t.Run("record_without_CreDtTm", func(t *testing.T) {
		// The XSD makes CreDtTm optional in the .001.08 formats, but PHP's camt.052 and camt.053
		// decoders need it in every version. PHP's camt.054 decoder reads it as optional in every
		// version, and so does the port with validation off.
		for _, msgID := range []string{
			"camt.052.001.08", "camt.053.001.08", "camt.054.001.08",
			"camt.052.001.04", "camt.053.001.04", "camt.054.001.04", "camt.053.001.02",
		} {
			version := msgID[len(msgID)-2:]
			notification := strings.HasPrefix(msgID, "camt.054.")
			body := parityEntry(version, "")
			if strings.HasPrefix(msgID, "camt.053.") {
				body = parityBalance + body
			}
			doc := withoutRecordDate(parityDocument(t, msgID, body))
			if notification && version == "08" {
				if rec := mustParse(t, strict, doc).Records[0]; rec.CreatedOn != nil {
					t.Errorf("%s: CreatedOn = %v, want nil", msgID, rec.CreatedOn)
				}
			} else {
				mustRefuse(t, strict, doc)
			}
			if notification {
				if rec := mustParse(t, lenient, doc).Records[0]; rec.CreatedOn != nil {
					t.Errorf("%s lenient: CreatedOn = %v, want nil", msgID, rec.CreatedOn)
				}
			} else if _, err := lenient.ReadString(doc); !errors.Is(err, ErrInvalidDate) {
				t.Errorf("%s lenient: error = %v, want ErrInvalidDate", msgID, err)
			}
		}

		// An empty CreDtTm is no date: the XSD refuses it, and PHP's camt.054 decoder skips it.
		empty := strings.Replace(parityDocument(t, "camt.054.001.02", parityEntry("02", "")),
			"<CreDtTm>2026-06-15T10:00:00Z</CreDtTm>"+parityAccount, "<CreDtTm/>"+parityAccount, 1)
		mustRefuse(t, strict, empty)
		if rec := mustParse(t, lenient, empty).Records[0]; rec.CreatedOn != nil {
			t.Errorf("an empty CreDtTm lenient: CreatedOn = %v, want nil", rec.CreatedOn)
		}
	})

	t.Run("balance_type", func(t *testing.T) {
		doc := func(recordBody string) string {
			return parityDocument(t, "camt.053.001.02", recordBody+parityEntry("02", ""))
		}
		withoutCode := strings.Replace(parityBalance, "<Cd>OPBD</Cd>", "", 1)
		mustRefuse(t, strict, doc(withoutCode))
		mustParse(t, lenient, doc(withoutCode))
		// A code the port does not know leaves the balance out, as in PHP, also with validation on.
		unknown := doc(strings.Replace(parityBalance, "<Cd>OPBD</Cd>", "<Cd>ZZZZ</Cd>", 1))
		mustParse(t, strict, unknown)
		if rec := mustParse(t, lenient, unknown).Records[0]; len(rec.Balances) != 0 {
			t.Errorf("an unknown balance code gave %d balances, want 0", len(rec.Balances))
		}
	})

	t.Run("FrToDt", func(t *testing.T) {
		period := `<FrToDt><FrDtTm>2026-06-01T00:00:00Z</FrDtTm><ToDtTm>2026-06-15T00:00:00Z</ToDtTm></FrToDt>`
		doc := func(extra string) string {
			return parityDocument(t, "camt.052.001.04", `<Id>R</Id>`+period+extra+parityAccount+parityEntry("04", ""))
		}
		mustParse(t, strict, doc(""))
		mustRefuse(t, strict, doc("<FrToDt><FrDtTm>2026-06-01T00:00:00Z</FrDtTm></FrToDt>"))
		mustRefuse(t, strict, strings.Replace(doc(""), "</FrToDt>", "<Extra/></FrToDt>", 1))
	})

	t.Run("TxDtls_amount", func(t *testing.T) {
		// The XSD requires Amt in a TxDtls of camt.052.001.04, .06, camt.053.001.03, .04 and
		// camt.054.001.04; it is optional in every .001.08 format, and the .001.02 formats
		// have no Amt there at all.
		for _, msgID := range []string{
			"camt.053.001.02", "camt.053.001.03", "camt.053.001.04", "camt.053.001.08",
			"camt.052.001.02", "camt.052.001.04", "camt.052.001.06", "camt.052.001.08",
			"camt.054.001.02", "camt.054.001.04", "camt.054.001.08",
		} {
			version := msgID[len(msgID)-2:]
			body := parityEntry(version, details("<Refs><EndToEndId>E</EndToEndId></Refs>"))
			if strings.HasPrefix(msgID, "camt.053.") {
				body = parityBalance + body
			}
			doc := parityDocument(t, msgID, body)
			switch msgID {
			case "camt.052.001.04", "camt.052.001.06", "camt.053.001.03", "camt.053.001.04", "camt.054.001.04":
				mustRefuse(t, strict, doc)
			default:
				mustParse(t, strict, doc)
			}
			mustParse(t, lenient, doc)
		}
	})

	t.Run("required_elements", func(t *testing.T) {
		entry := parityEntry("02", "")
		doc := parityDocument(t, "camt.053.001.02", parityBalance+entry)
		mustParse(t, strict, doc)
		for name, body := range map[string]string{
			"no_Sts":          parityBalance + strings.Replace(entry, "<Sts>BOOK</Sts>", "", 1),
			"empty_Sts":       parityBalance + strings.Replace(entry, "<Sts>BOOK</Sts>", "<Sts></Sts>", 1),
			"no_BkTxCd":       parityBalance + strings.Replace(entry, "<BkTxCd/>", "", 1),
			"no_Bal":          entry,
			"Bal_without_Tp":  strings.Replace(parityBalance, balanceType, "", 1) + entry,
			"unknown_element": parityBalance + "<Extra/>" + entry,
		} {
			t.Run(name, func(t *testing.T) {
				mustRefuse(t, strict, parityDocument(t, "camt.053.001.02", body))
				mustParse(t, lenient, parityDocument(t, "camt.053.001.02", body))
			})
		}
		// A message id of spaces is a value for the XSD (minimum length one character).
		spaced := strings.Replace(doc, "<MsgId>MSG-PARITY-1</MsgId>", "<MsgId> </MsgId>", 1)
		if got := mustParse(t, strict, spaced).GroupHeader.MessageID; got != " " {
			t.Errorf("MessageID = %q, want a space", got)
		}
	})

	t.Run("camt052_v01", func(t *testing.T) {
		// AccountIdentification3Choice is IBAN, BBAN, UPIC or PrtryAcct: no Othr.
		v01Account := `<Acct><Id><BBAN>000000000000</BBAN></Id></Acct>`
		v01 := func(body string) string {
			return strings.Replace(parityDocument(t, "camt.052.001.01", body), parityAccount, v01Account, 1)
		}
		// camt.052.001.01 has no NtryDtls: its TxDtls sit directly under Ntry.
		mustRefuse(t, strict, v01(parityEntry("01", details(""))))
		direct := strings.Replace(parityEntry("01", ""), "</Ntry>", "<TxDtls><AddtlTxInf>Note</AddtlTxInf></TxDtls></Ntry>", 1)
		if got := mustParse(t, strict, v01(direct)).Records[0].Entries[0].TransactionDetails; len(got) != 0 {
			t.Errorf("TxDtls under Ntry were read: %d details, want 0 as in PHP", len(got))
		}
		// v01 puts Cd or Prtry directly under Bal/Tp; a balance with CdOrPrtry is not read there.
		mustRefuse(t, strict, v01(parityBalance+parityEntry("01", "")))
		v01Balance := strings.Replace(parityBalance, balanceType, `<Tp><Cd>OPBD</Cd></Tp>`, 1)
		mustParse(t, strict, v01(v01Balance+parityEntry("01", "")))
	})

	t.Run("pagination", func(t *testing.T) {
		page := func(pgNb, lastPage string) string {
			return `<StmtPgntn><PgNb>` + pgNb + `</PgNb><LastPgInd>` + lastPage + `</LastPgInd></StmtPgntn>`
		}
		for _, pg := range []string{page("1", "true"), page("00012", "0"), page("1", "false")} {
			mustParse(t, strict, parityDocument(t, "camt.053.001.04", pg+parityBalance+parityEntry("04", "")))
		}
		refused := []string{
			page("abc", "true"), page("", "true"), page("123456", "true"), page("1", "yes"), page("1", ""),
			`<StmtPgntn><PgNb>1</PgNb><LastPgInd>true</LastPgInd><Extra/></StmtPgntn>`,
		}
		for _, pg := range refused {
			doc := parityDocument(t, "camt.053.001.04", pg+parityBalance+parityEntry("04", ""))
			mustRefuse(t, strict, doc)
			mustParse(t, lenient, doc)
		}
	})

	t.Run("namespace_of_the_root", func(t *testing.T) {
		// PHP reads the literal xmlns attribute: a namespace declared on a prefix is not found.
		doc := parityDocument(t, "camt.053.001.02", parityBalance+parityEntry("02", ""))
		prefixed := strings.Replace(strings.Replace(doc, `<Document xmlns="`, `<c:Document xmlns:c="`, 1), "</Document>", "</c:Document>", 1)
		if _, err := lenient.ReadString(prefixed); !errors.Is(err, ErrUnsupportedFormat) {
			t.Errorf("a root with a prefixed namespace: %v, want ErrUnsupportedFormat", err)
		}

		// PHP looks for the container under the root whatever the root is called; the XSD names it.
		renamed := strings.Replace(strings.Replace(doc, "<Document ", "<statement ", 1), "</Document>", "</statement>", 1)
		mustParse(t, lenient, renamed)
		mustRefuse(t, strict, renamed)
	})

	t.Run("statement_without_account", func(t *testing.T) {
		doc := strings.Replace(parityDocument(t, "camt.053.001.02", parityBalance+parityEntry("02", "")), parityAccount, "", 1)
		mustRefuse(t, strict, doc)
		// Camt053\Decoder\Message::getAccount returns an empty Other account.
		acct := mustParse(t, lenient, doc).Records[0].Account
		if acct.Kind != AccountKindOther || acct.Identification != "" {
			t.Errorf("lenient account = %q %q, want an empty other account", acct.Kind, acct.Identification)
		}
		report := strings.Replace(parityDocument(t, "camt.052.001.02", parityEntry("02", "")), parityAccount, "", 1)
		if _, err := lenient.ReadString(report); !errors.Is(err, ErrInvalidMessage) {
			t.Errorf("lenient report without account: %v, want ErrInvalidMessage", err)
		}
	})
}
