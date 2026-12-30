package camt

import (
	"encoding/xml"
	"errors"
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Limits bounds resource consumption for a single parse call.
// The upstream PHP library has no equivalent configurable limits.
//
// A field that is zero, or negative, takes its value from DefaultLimits: a Limits literal that
// names one field leaves the other caps in place. There is no "unlimited": to allow more, set a
// large number.
type Limits struct {
	// MaxBytes is the maximum input size in bytes. Default: 16 MiB.
	MaxBytes uint64
	// MaxDepth is the maximum XML element nesting depth. Default: 64.
	MaxDepth int
	// MaxElements is the maximum total XML start elements. Default: 250,000.
	MaxElements int
	// MaxRecords is the maximum number of Rpt/Stmt/Ntfctn records. Default: 10,000.
	MaxRecords int
	// MaxEntries is the maximum total Ntry entries across all records. Default: 100,000.
	MaxEntries int
	// MaxTransactionDetails is the maximum total TxDtls across all entries. Default: 200,000.
	MaxTransactionDetails int
	// MaxTextBytes is the maximum accumulated bytes inside a single text element. Default: 64 KiB.
	MaxTextBytes int
}

// DefaultLimits returns conservative resource limits for untrusted bank XML.
func DefaultLimits() Limits {
	return Limits{
		MaxBytes:              16 << 20, // 16 MiB
		MaxDepth:              64,
		MaxElements:           250_000,
		MaxRecords:            10_000,
		MaxEntries:            100_000,
		MaxTransactionDetails: 200_000,
		MaxTextBytes:          64 << 10, // 64 KiB
	}
}

// withDefaults returns the limits a Reader enforces: every field that is zero, or negative,
// has the value DefaultLimits gives it. A negative MaxBytes can only come from a conversion,
// and is the top half of the uint64 range.
func (l Limits) withDefaults() Limits {
	d := DefaultLimits()
	if l.MaxBytes == 0 || l.MaxBytes > math.MaxInt64 {
		l.MaxBytes = d.MaxBytes
	}
	if l.MaxDepth <= 0 {
		l.MaxDepth = d.MaxDepth
	}
	if l.MaxElements <= 0 {
		l.MaxElements = d.MaxElements
	}
	if l.MaxRecords <= 0 {
		l.MaxRecords = d.MaxRecords
	}
	if l.MaxEntries <= 0 {
		l.MaxEntries = d.MaxEntries
	}
	if l.MaxTransactionDetails <= 0 {
		l.MaxTransactionDetails = d.MaxTransactionDetails
	}
	if l.MaxTextBytes <= 0 {
		l.MaxTextBytes = d.MaxTextBytes
	}
	return l
}

// Option configures a Reader.
type Option func(*readerConfig)

type readerConfig struct {
	formats          []Format
	formatsSet       bool
	strictValidation bool
	limits           Limits
	dateLayout       string
	currencies       map[string]int
	countries        map[string]ibanCountry
}

// WithFormats restricts the Reader to the given CAMT message formats.
// Mirrors PHP Genkgo\Camt\Config::addMessageFormat().
func WithFormats(formats ...Format) Option {
	return func(c *readerConfig) {
		c.formats = append([]Format(nil), formats...)
		c.formatsSet = true
	}
}

// WithStrictValidation toggles structural validation of the CAMT document
// (enabled by default). Mirrors PHP Genkgo\Camt\Config::getXsdValidation().
func WithStrictValidation(enabled bool) Option {
	return func(c *readerConfig) {
		c.strictValidation = enabled
	}
}

// WithoutXSDValidation disables strict structural validation.
// Mirrors PHP Genkgo\Camt\Config::disableXsdValidation().
func WithoutXSDValidation() Option {
	return WithStrictValidation(false)
}

// WithLimits sets the XML size, depth, element, record, entry, and detail limits. A field that
// is zero, or negative, keeps its value from DefaultLimits, so a literal may name the few caps
// it changes; to allow more than a default, set a large number.
func WithLimits(limits Limits) Option {
	return func(c *readerConfig) {
		c.limits = limits
	}
}

// WithDateLayout configures a custom Go time layout for decoding dates.
// Mirrors PHP Genkgo\Camt\Decoder\Date::fromFormat().
func WithDateLayout(layout string) Option {
	return func(c *readerConfig) {
		c.dateLayout = layout
	}
}

// Reader decodes ISO 20022 CAMT XML documents into Messages.
// A Reader is immutable after construction and safe for concurrent reuse.
// Mirrors PHP Genkgo\Camt\Reader and Genkgo\Camt\Config.
type Reader struct {
	formats          []Format
	strictValidation bool
	limits           Limits
	dateLayout       string
	currencies       map[string]int
	countries        map[string]ibanCountry
}

// NewReader creates a Reader configured with the supplied options.
// With no options, it supports all 12 default formats, enables strict
// validation, and applies DefaultLimits(). Limits a caller sets with WithLimits
// take their missing fields from DefaultLimits, and Limits returns the result.
func NewReader(opts ...Option) *Reader {
	cfg := readerConfig{
		strictValidation: true,
		currencies:       make(map[string]int),
		countries:        make(map[string]ibanCountry),
		limits:           DefaultLimits(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	formats := DefaultFormats()
	if cfg.formatsSet {
		formats = cfg.formats
	}
	return &Reader{
		formats:          formats,
		currencies:       cfg.currencies,
		countries:        cfg.countries,
		strictValidation: cfg.strictValidation,
		limits:           cfg.limits.withDefaults(),
		dateLayout:       cfg.dateLayout,
	}
}

// Formats returns a copy of the message formats configured on this Reader.
// Mirrors PHP Genkgo\Camt\Config::getMessageFormats().
func (r *Reader) Formats() []Format {
	out := make([]Format, len(r.formats))
	copy(out, r.formats)
	return out
}

// StrictValidation reports whether strict structural validation is enabled.
// Mirrors PHP Genkgo\Camt\Config::getXsdValidation().
func (r *Reader) StrictValidation() bool { return r.strictValidation }

// Limits returns the resource limits this Reader enforces, with every field filled in.
func (r *Reader) Limits() Limits { return r.limits }

// ReadBytes parses a CAMT XML message from bytes in the declared encoding (UTF-8 by default).
func (r *Reader) ReadBytes(data []byte) (*Message, error) {
	return r.decodeBytes(data)
}

// ReadString parses a CAMT XML message from a string in the declared encoding.
// Mirrors PHP Genkgo\Camt\Reader::readString().
func (r *Reader) ReadString(xmlText string) (*Message, error) {
	return r.decodeBytes([]byte(xmlText))
}

// ReadReader parses a CAMT XML message from an io.Reader, enforcing Limits.MaxBytes.
func (r *Reader) ReadReader(src io.Reader) (*Message, error) {
	if src == nil {
		return nil, ErrIO
	}
	// Read up to MaxBytes+1 to detect oversized streams without buffering unbounded data.
	var capped int64
	if r.limits.MaxBytes >= uint64(1<<62) {
		capped = 1 << 62
	} else {
		capped = int64(r.limits.MaxBytes) + 1
	}
	data, err := io.ReadAll(io.LimitReader(src, capped))
	if err != nil {
		return nil, ErrIO
	}
	if uint64(len(data)) > r.limits.MaxBytes {
		return nil, ErrInputTooLarge
	}
	return r.decodeBytes(data)
}

// ReadFile parses a CAMT XML message from a trusted local file path.
// For user-supplied uploads, prefer ReadReader, ReadBytes, or
// laravelcamt.Importer.ParseUpload. Mirrors PHP Genkgo\Camt\Reader::readFile().
func (r *Reader) ReadFile(path string) (*Message, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, ErrIO
	}
	defer func() { _ = f.Close() }()
	if info, statErr := f.Stat(); statErr == nil && !info.IsDir() {
		if info.Size() > 0 && uint64(info.Size()) > r.limits.MaxBytes {
			return nil, ErrInputTooLarge
		}
	}
	return r.ReadReader(f)
}

var defaultReader = NewReader()

// ParseBytes parses a CAMT XML byte slice using default formats, strict
// validation, and DefaultLimits.
func ParseBytes(data []byte) (*Message, error) { return defaultReader.ReadBytes(data) }

// ParseString parses a CAMT XML string using default settings.
func ParseString(xmlText string) (*Message, error) { return defaultReader.ReadString(xmlText) }

// ParseReader parses a CAMT XML stream using default settings.
func ParseReader(src io.Reader) (*Message, error) { return defaultReader.ReadReader(src) }

// ParseFile parses a CAMT XML file at a trusted local path using default settings.
func ParseFile(path string) (*Message, error) { return defaultReader.ReadFile(path) }

func (r *Reader) findFormat(xmlNS string) (Format, bool) {
	for _, f := range r.formats {
		if f.xmlNS == xmlNS {
			return f, true
		}
	}
	return Format{}, false
}

func (r *Reader) decodeBytes(data []byte) (*Message, error) {
	xr, err := newBoundedXMLReader(data, r.limits)
	if err != nil {
		return nil, err
	}

	// Locate the root element; a document starts with it.
	docStart, err := xr.nextRootElement()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, ErrEmptyDocument
		}
		return nil, err
	}

	// PHP reads the literal xmlns attribute of the root element (Reader::readDom). A namespace
	// the root declares through a prefix is not looked at, as it is not there.
	xmlNS := ""
	for _, attr := range docStart.Attr {
		if attr.Name.Local == "xmlns" && attr.Name.Space == "" {
			xmlNS = attr.Value
			break
		}
	}
	format, found := r.findFormat(xmlNS)
	if !found {
		return nil, newParseError(ErrUnsupportedFormat, docStart.Name.Local, "xmlns")
	}
	// The XSD names the root element Document. PHP looks for the format's container below the root
	// whatever the root is called, and so does validation off.
	if r.strictValidation && docStart.Name.Local != "Document" {
		return nil, newParseError(ErrInvalidMessage, docStart.Name.Local, "root")
	}

	// Locate format root element (e.g. BkToCstmrStmt, BkToCstmrAcctRpt, BkToCstmrDbtCdtNtfctn).
	var msgRoot *xml.StartElement
	for {
		childStart, hasChild, childErr := xr.nextStartElement()
		if childErr != nil {
			if errors.Is(childErr, io.EOF) {
				return nil, newParseError(ErrInvalidXML, "Document", "eof")
			}
			return nil, childErr
		}
		if !hasChild {
			break
		}
		if childStart.Name.Local == format.rootElement {
			s := childStart
			msgRoot = &s
			break
		}
		if r.strictValidation {
			return nil, newParseError(ErrInvalidMessage, childStart.Name.Local, "unexpected_element")
		}
		if skipErr := xr.skipSubtree(); skipErr != nil {
			return nil, skipErr
		}
	}
	if msgRoot == nil {
		return nil, newParseError(ErrInvalidMessage, format.rootElement, "missing")
	}

	msg := &Message{
		MessageFormat: format,
	}

	var hasGrpHdr bool
	totalEntries := 0
	totalDetails := 0

	for {
		elemStart, hasChild, childErr := xr.nextStartElement()
		if childErr != nil {
			if errors.Is(childErr, io.EOF) {
				return nil, newParseError(ErrInvalidXML, format.rootElement, "eof")
			}
			return nil, childErr
		}
		if !hasChild {
			break
		}

		switch elemStart.Name.Local {
		case "GrpHdr":
			if hasGrpHdr && r.strictValidation {
				return nil, newParseError(ErrInvalidMessage, "GrpHdr", "duplicate")
			}
			node, readErr := xr.readSubtree(elemStart)
			if readErr != nil {
				return nil, readErr
			}
			hdr, hdrErr := r.decodeGroupHeader(node, format)
			if hdrErr != nil {
				return nil, hdrErr
			}
			msg.GroupHeader = hdr
			hasGrpHdr = true

		case format.recordTag:
			recIdx := len(msg.Records)
			if recIdx >= r.limits.MaxRecords {
				return nil, newRecordParseError(ErrLimitExceeded, format.recordTag, "max_records", recIdx, -1)
			}
			rec, recErr := r.decodeRecordStream(xr, format, recIdx, &totalEntries, &totalDetails)
			if recErr != nil {
				return nil, recErr
			}
			msg.Records = append(msg.Records, rec)

		case "SplmtryData":
			if skipErr := xr.skipSubtree(); skipErr != nil {
				return nil, skipErr
			}

		default:
			if r.strictValidation {
				return nil, newParseError(ErrInvalidMessage, elemStart.Name.Local, "unexpected_element")
			}
			if skipErr := xr.skipSubtree(); skipErr != nil {
				return nil, skipErr
			}
		}
	}

	// Drain remainder of <Document> to verify well-formed closing tags and no directives.
	for {
		extraStart, hasExtra, extraErr := xr.nextStartElement()
		if extraErr != nil {
			if errors.Is(extraErr, io.EOF) {
				return nil, newParseError(ErrInvalidXML, "Document", "eof")
			}
			return nil, extraErr
		}
		if !hasExtra {
			break
		}
		if r.strictValidation {
			return nil, newParseError(ErrInvalidMessage, extraStart.Name.Local, "unexpected_element")
		}
		if skipErr := xr.skipSubtree(); skipErr != nil {
			return nil, skipErr
		}
	}

	// After </Document> only whitespace, comments and processing instructions may follow.
	for {
		tok, trailErr := xr.nextToken()
		if errors.Is(trailErr, io.EOF) {
			break
		}
		if trailErr != nil {
			return nil, trailErr
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return nil, newParseError(ErrInvalidXML, "Document", "trailing_element")
		case xml.EndElement:
			return nil, newParseError(ErrInvalidXML, "Document", "trailing_content")
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return nil, newParseError(ErrInvalidXML, "Document", "trailing_content")
			}
		}
	}

	if !hasGrpHdr {
		return nil, newParseError(ErrInvalidMessage, "GrpHdr", "missing")
	}
	if r.strictValidation && len(msg.Records) == 0 {
		return nil, newParseError(ErrInvalidMessage, format.recordTag, "missing")
	}

	return msg, nil
}

func (r *Reader) decodeGroupHeader(node *xmlNode, format Format) (GroupHeader, error) {
	if r.strictValidation {
		remaining := []string{"MsgId", "CreDtTm", "MsgRcpt", "MsgPgntn", "OrgnlBizQry", "AddtlInf"}
		for _, child := range node.children {
			name := child.name.Local
			pos := slices.Index(remaining, name)
			if pos < 0 || (name == "OrgnlBizQry" && (format.version == "01" || format.version == "02")) {
				return GroupHeader{}, newParseError(ErrInvalidMessage, "GrpHdr", name)
			}
			remaining = remaining[pos+1:]
			if name == "MsgId" || name == "AddtlInf" {
				n := utf8.RuneCountInString(child.textValue())
				if n == 0 || n > 500 || (name == "MsgId" && n > 35) {
					return GroupHeader{}, newParseError(ErrInvalidMessage, "GrpHdr", name)
				}
			}
		}
	}
	// The XSD types are string based with a minimum length of one character: a space is a value,
	// so only an empty MsgId is refused in strict mode.
	msgIDNode := node.child("MsgId")
	creDtTmNode := node.child("CreDtTm")
	if r.strictValidation && (msgIDNode == nil || msgIDNode.textValue() == "") {
		return GroupHeader{}, newParseError(ErrInvalidMessage, "GrpHdr", "MsgId")
	}
	creDtTm, err := r.readDate(creDtTmNode.textValue(), "CreDtTm", true)
	if err != nil {
		return GroupHeader{}, err
	}

	hdr := GroupHeader{
		MessageID: msgIDNode.textValue(),
		CreatedOn: creDtTm,
	}

	if addtl := node.child("AddtlInf"); addtl != nil {
		v := addtl.textValue()
		hdr.AdditionalInformation = &v
	}

	if format.hasOriginalBusinessQuery() || r.strictValidation {
		if obqNode := node.child("OrgnlBizQry"); obqNode != nil {
			obq := &OriginalBusinessQuery{
				MessageID: obqNode.child("MsgId").textValue(),
			}
			if cNode := obqNode.child("CreDtTm"); cNode != nil {
				t, dtErr := r.readDate(cNode.textValue(), "OrgnlBizQry.CreDtTm", true)
				if dtErr != nil {
					return GroupHeader{}, dtErr
				}
				obq.CreatedOn = &t
			}
			if nmNode := obqNode.child("MsgNmId"); nmNode != nil {
				v := nmNode.textValue()
				obq.MessageNameID = &v
			}
			if r.strictValidation {
				// OriginalBusinessQuery1: MsgId is required, the other two optional.
				if obqNode.child("MsgId").textValue() == "" {
					return GroupHeader{}, newParseError(ErrInvalidMessage, "OrgnlBizQry", "MsgId")
				}
				for _, child := range obqNode.children {
					switch child.name.Local {
					case "MsgId", "MsgNmId", "CreDtTm":
					default:
						return GroupHeader{}, newParseError(ErrInvalidMessage, "OrgnlBizQry", child.name.Local)
					}
				}
			}
			if format.hasOriginalBusinessQuery() {
				hdr.OriginalBusinessQuery = obq
			}
		}
	}
	if format.hasOriginalBusinessQuery() {
		// Match PHP Camt054\Decoder\V04\Message: MsgRcpt is decoded when present
		// on GrpHdr (note: in PHP V04/V08 MsgRcpt was nested inside OrgnlBizQry
		// check; decoding MsgRcpt whenever present on GrpHdr matches camt054.v4.xml
		// which has both, while also handling camt054.v8 with MsgRcpt alone).
		if rcptNode := node.child("MsgRcpt"); rcptNode != nil && hdr.OriginalBusinessQuery != nil {
			rcpt := decodeRecipient(rcptNode)
			hdr.MessageRecipient = &rcpt
		}
	} else {
		if rcptNode := node.child("MsgRcpt"); rcptNode != nil {
			rcpt := decodeRecipient(rcptNode)
			hdr.MessageRecipient = &rcpt
		}
	}

	if pgntn := node.child("MsgPgntn"); pgntn != nil {
		if err := r.validatePagination(pgntn, "MsgPgntn"); err != nil {
			return GroupHeader{}, err
		}
		hdr.Pagination = &Pagination{
			PageNumber: pgntn.child("PgNb").textValue(),
			LastPage:   pgntn.child("LastPgInd").textValue() == "true",
		}
	}

	return hdr, nil
}

// validatePagination applies the XSD's Pagination in strict mode: nothing but
// PgNb and LastPgInd, a PgNb of one to five digits, and a LastPgInd that is an
// xs:boolean.
func (r *Reader) validatePagination(node *xmlNode, element string) error {
	if !r.strictValidation {
		return nil
	}
	for _, child := range node.children {
		if child.name.Local != "PgNb" && child.name.Local != "LastPgInd" {
			return newParseError(ErrInvalidMessage, element, child.name.Local)
		}
	}
	page := node.child("PgNb").textValue()
	if page == "" || len(page) > 5 {
		return newParseError(ErrInvalidMessage, element, "PgNb")
	}
	for i := range len(page) {
		if !isDigit(page[i]) {
			return newParseError(ErrInvalidMessage, element, "PgNb")
		}
	}
	switch strings.Trim(node.child("LastPgInd").textValue(), " \t\n\r") {
	case "true", "false", "1", "0":
		return nil
	}
	return newParseError(ErrInvalidMessage, element, "LastPgInd")
}

// decodeRecordStream streams direct children of a single Rpt/Stmt/Ntfctn element
// so large statements with thousands of entries never hold the entire record XML
// tree in memory at once.
func (r *Reader) decodeRecordStream(
	xr *boundedXMLReader,
	format Format,
	recIdx int,
	totalEntries *int,
	totalDetails *int,
) (Record, error) {
	rec := Record{
		Kind: recordKindForFamily(format.family),
	}

	var hasCreDtTm bool
	var hasAccount bool
	var pgntnTag string
	var addtlTag string

	switch format.family {
	case FamilyReport:
		pgntnTag = "RptPgntn"
		addtlTag = "AddtlRptInf"
	case FamilyStatement:
		pgntnTag = "StmtPgntn"
		addtlTag = "AddtlStmtInf"
	case FamilyNotification:
		pgntnTag = "NtfctnPgntn"
		addtlTag = "AddtlNtfctnInf"
	}

	entryIdx := 0
	balances := 0

	for {
		elemStart, hasChild, childErr := xr.nextStartElement()
		if childErr != nil {
			if errors.Is(childErr, io.EOF) {
				return Record{}, newRecordParseError(ErrInvalidXML, format.recordTag, "eof", recIdx, -1)
			}
			return Record{}, childErr
		}
		if !hasChild {
			break
		}

		switch elemStart.Name.Local {
		case "Id":
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			rec.ID = node.textValue()

		case "CreDtTm":
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			// PHP's camt.054 decoder reads CreDtTm as optional and skips an empty one. The XSD never
			// allows an empty one, and the camt.052 and camt.053 decoders need it in every version.
			raw := node.textValue()
			if raw == "" && format.family == FamilyNotification && !r.strictValidation {
				break
			}
			t, dtErr := r.readDate(raw, "CreDtTm", true)
			if dtErr != nil {
				return Record{}, newRecordParseError(ErrInvalidDate, format.recordTag, "CreDtTm", recIdx, -1)
			}
			rec.CreatedOn = &t
			hasCreDtTm = true

		case "Acct":
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			if r.strictValidation {
				if idErr := validateAccountId(node.child("Id"), format, recIdx); idErr != nil {
					return Record{}, idErr
				}
			}
			acct, acctErr := r.decodeRecordAccount(node, format, recIdx)
			if acctErr != nil {
				return Record{}, acctErr
			}
			rec.Account = acct
			hasAccount = true

		case pgntnTag:
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			if err := r.validatePagination(node, pgntnTag); err != nil {
				return Record{}, err
			}
			rec.Pagination = &Pagination{
				PageNumber: node.child("PgNb").textValue(),
				LastPage:   node.child("LastPgInd").textValue() == "true",
			}

		case "ElctrncSeqNb":
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			v := node.textValue()
			rec.ElectronicSequenceNumber = &v

		case "LglSeqNb":
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			v := node.textValue()
			rec.LegalSequenceNumber = &v

		case "CpyDplctInd":
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			v := node.textValue()
			if r.strictValidation && v != "COPY" && v != "CODU" && v != "DUPL" {
				return Record{}, newRecordParseError(ErrInvalidMessage, format.recordTag, "CpyDplctInd", recIdx, -1)
			}
			rec.CopyDuplicateIndicator = &v

		case "FrToDt":
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			if r.strictValidation {
				// DateTimePeriodDetails and DateTimePeriod1 hold exactly FrDtTm and ToDtTm.
				for _, child := range node.children {
					if child.name.Local != "FrDtTm" && child.name.Local != "ToDtTm" {
						return Record{}, newRecordParseError(ErrInvalidMessage, "FrToDt", child.name.Local, recIdx, -1)
					}
				}
			}
			fr, dtErr := r.readDate(node.child("FrDtTm").textValue(), "FrDtTm", true)
			if dtErr != nil {
				return Record{}, newRecordParseError(ErrInvalidDate, "FrToDt", "FrDtTm", recIdx, -1)
			}
			to, dtErr := r.readDate(node.child("ToDtTm").textValue(), "ToDtTm", true)
			if dtErr != nil {
				return Record{}, newRecordParseError(ErrInvalidDate, "FrToDt", "ToDtTm", recIdx, -1)
			}
			rec.FromDate = &fr
			rec.ToDate = &to

		case addtlTag:
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			v := node.textValue()
			rec.AdditionalInformation = &v

		case "Bal":
			if format.family == FamilyNotification {
				if r.strictValidation {
					return Record{}, newRecordParseError(ErrInvalidMessage, "Bal", "unexpected_element", recIdx, -1)
				}
				if err := xr.skipSubtree(); err != nil {
					return Record{}, err
				}
				continue
			}
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			balances++
			bal, ok, balErr := r.decodeBalance(node, format, recIdx)
			if balErr != nil {
				return Record{}, balErr
			}
			if ok {
				rec.Balances = append(rec.Balances, bal)
			}

		case "Ntry":
			if *totalEntries >= r.limits.MaxEntries {
				return Record{}, newRecordParseError(ErrLimitExceeded, "Ntry", "max_entries", recIdx, entryIdx)
			}
			*totalEntries++
			node, err := xr.readSubtree(elemStart)
			if err != nil {
				return Record{}, err
			}
			entry, entryErr := r.decodeEntry(node, format, recIdx, entryIdx, totalDetails)
			if entryErr != nil {
				return Record{}, entryErr
			}
			rec.Entries = append(rec.Entries, entry)
			entryIdx++

		case "RptgSeq", "RptgSrc", "RltdAcct", "Intrst", "TxsSummry":
			// Valid ISO 20022 record elements not extracted by genkgo/camt are skipped safely.
			if err := xr.skipSubtree(); err != nil {
				return Record{}, err
			}

		default:
			if r.strictValidation {
				return Record{}, newRecordParseError(ErrInvalidMessage, format.recordTag, elemStart.Name.Local, recIdx, -1)
			}
			if err := xr.skipSubtree(); err != nil {
				return Record{}, err
			}
		}
	}

	// The XSD's text types have a minimum length of one character: a space is a value, so
	// only an empty Id is refused in strict mode.
	if r.strictValidation && rec.ID == "" {
		return Record{}, newRecordParseError(ErrInvalidMessage, format.recordTag, "Id", recIdx, -1)
	}
	// The .001.08 schemas make the record timestamp optional for all three families.
	if !hasCreDtTm && format.version != "08" && (r.strictValidation || format.family != FamilyNotification) {
		return Record{}, newRecordParseError(ErrInvalidDate, format.recordTag, "CreDtTm", recIdx, -1)
	}
	if !hasAccount {
		// Camt053\Decoder\Message::getAccount reads Othr whether or not it is there, so a
		// statement without an account gets an empty Other account (the XSD refuses the
		// document in strict mode before that).
		if r.strictValidation || format.family != FamilyStatement {
			return Record{}, newRecordParseError(ErrInvalidMessage, format.recordTag, "Acct", recIdx, -1)
		}
		rec.Account = Account{Kind: AccountKindOther}
	}
	// A statement holds at least one Bal element; a balance whose type code the port does not
	// read is left out of the result, as it is in PHP.
	if r.strictValidation && format.family == FamilyStatement && balances == 0 {
		return Record{}, newRecordParseError(ErrInvalidMessage, format.recordTag, "Bal", recIdx, -1)
	}

	return rec, nil
}

func recordKindForFamily(family MessageFamily) RecordKind {
	switch family {
	case FamilyReport:
		return RecordKindReport
	case FamilyStatement:
		return RecordKindStatement
	default:
		return RecordKindNotification
	}
}

// validateAccountId applies the XSD's account identification in strict mode: a required Id that
// holds the elements of its choice (IBAN and Othr; BBAN, UPIC and PrtryAcct in camt.052.001.01).
func validateAccountId(idNode *xmlNode, format Format, recIdx int) error {
	if idNode == nil || len(idNode.children) == 0 {
		return newRecordParseError(ErrInvalidMessage, "Acct", "Id", recIdx, -1)
	}
	for _, child := range idNode.children {
		allowed := child.name.Local == "IBAN" || child.name.Local == "Othr"
		if format == FormatCamt052V01 {
			allowed = child.name.Local == "IBAN" || child.name.Local == "BBAN" ||
				child.name.Local == "UPIC" || child.name.Local == "PrtryAcct"
		}
		if !allowed {
			return newRecordParseError(ErrInvalidMessage, "Acct", child.name.Local, recIdx, -1)
		}
	}
	return nil
}

func (r *Reader) decodeRecordAccount(acctNode *xmlNode, format Format, recIdx int) (Account, error) {
	idNode := acctNode.child("Id")
	if ibanNode := idNode.child("IBAN"); ibanNode != nil {
		iban, err := r.ParseIBAN(ibanNode.textValue())
		if err != nil {
			return Account{}, newRecordParseError(ErrInvalidIBAN, "Acct", "IBAN", recIdx, -1)
		}
		var name *string
		if nmNode := acctNode.child("Nm"); nmNode != nil {
			v := nmNode.textValue()
			name = &v
		}
		return Account{
			Kind:           AccountKindIBAN,
			Identification: iban.String(),
			IBAN:           &iban,
			Name:           name,
		}, nil
	}

	if format.supportsExtendedAccounts() {
		if bbanNode := idNode.child("BBAN"); bbanNode != nil {
			return Account{
				Kind:           AccountKindBBAN,
				Identification: bbanNode.textValue(),
			}, nil
		}
		if upicNode := idNode.child("UPIC"); upicNode != nil {
			return Account{
				Kind:           AccountKindUPIC,
				Identification: upicNode.textValue(),
			}, nil
		}
		if prtryNode := idNode.child("PrtryAcct"); prtryNode != nil {
			return Account{
				Kind:           AccountKindProprietary,
				Identification: prtryNode.child("Id").textValue(),
			}, nil
		}
	}

	if othrNode := idNode.child("Othr"); othrNode != nil {
		return decodeOtherAccount(othrNode), nil
	}

	if format.family == FamilyStatement {
		// PHP Camt053\Decoder\Message::getAccount reads Othr whether or not it is there and
		// returns an OtherAccount with an empty identification; the XSD refuses the document
		// in strict mode, before the decoder runs.
		return Account{Kind: AccountKindOther}, nil
	}
	return Account{}, newRecordParseError(ErrInvalidMessage, "Acct", "Id", recIdx, -1)
}

func (r *Reader) decodeRelatedPartyAccount(acctNode *xmlNode, format Format, recIdx, entryIdx int) (*Account, error) {
	if acctNode == nil {
		return nil, nil
	}
	idNode := acctNode.child("Id")
	if idNode == nil {
		return nil, nil
	}

	if ibanNode := idNode.child("IBAN"); ibanNode != nil {
		raw := ibanNode.textValue()
		// Camt053 checks non-empty IBAN string before constructing Iban.
		if format.family != FamilyStatement || raw != "" {
			iban, err := r.ParseIBAN(raw)
			if err != nil {
				return nil, newRecordParseError(ErrInvalidIBAN, "RltdPties", "IBAN", recIdx, entryIdx)
			}
			var name *string
			if nmNode := acctNode.child("Nm"); nmNode != nil {
				v := nmNode.textValue()
				name = &v
			}
			return &Account{
				Kind:           AccountKindIBAN,
				Identification: iban.String(),
				IBAN:           &iban,
				Name:           name,
			}, nil
		}
	}

	if format.supportsExtendedAccounts() {
		if bbanNode := idNode.child("BBAN"); bbanNode != nil {
			return &Account{
				Kind:           AccountKindBBAN,
				Identification: bbanNode.textValue(),
			}, nil
		}
		if upicNode := idNode.child("UPIC"); upicNode != nil {
			return &Account{
				Kind:           AccountKindUPIC,
				Identification: upicNode.textValue(),
			}, nil
		}
		if prtryNode := idNode.child("PrtryAcct"); prtryNode != nil {
			return &Account{
				Kind:           AccountKindProprietary,
				Identification: prtryNode.child("Id").textValue(),
			}, nil
		}
	}

	if othrNode := idNode.child("Othr"); othrNode != nil {
		acct := decodeOtherAccount(othrNode)
		return &acct, nil
	}

	return nil, nil
}

func decodeOtherAccount(othrNode *xmlNode) Account {
	acct := Account{
		Kind:           AccountKindOther,
		Identification: othrNode.child("Id").textValue(),
	}
	if schme := othrNode.child("SchmeNm"); schme != nil {
		if cd := schme.child("Cd"); cd != nil {
			v := cd.textValue()
			acct.SchemeName = &v
		}
		if prtry := schme.child("Prtry"); prtry != nil {
			v := prtry.textValue()
			acct.SchemeName = &v
		}
	}
	if issr := othrNode.child("Issr"); issr != nil {
		v := issr.textValue()
		acct.Issuer = &v
	}
	return acct
}

func (r *Reader) decodeBalance(balNode *xmlNode, format Format, recIdx int) (Balance, bool, error) {
	// In strict mode the XSD's BalanceType is required: CdOrPrtry in every format but
	// camt.052.001.01, which has Cd or Prtry directly under Tp.
	tpNode := balNode.child("Tp")
	if r.strictValidation {
		if tpNode == nil {
			return Balance{}, false, newRecordParseError(ErrInvalidMessage, "Bal", "Tp", recIdx, -1)
		}
		if format == FormatCamt052V01 {
			if tpNode.child("Cd") == nil && tpNode.child("Prtry") == nil {
				return Balance{}, false, newRecordParseError(ErrInvalidMessage, "Bal", "Tp", recIdx, -1)
			}
		} else {
			// BalanceType5Choice and BalanceType10Choice are a choice of Cd or Prtry.
			choice := tpNode.child("CdOrPrtry")
			if choice == nil {
				return Balance{}, false, newRecordParseError(ErrInvalidMessage, "Bal", "Tp", recIdx, -1)
			}
			if choice.child("Cd") == nil && choice.child("Prtry") == nil {
				return Balance{}, false, newRecordParseError(ErrInvalidMessage, "Bal", "CdOrPrtry", recIdx, -1)
			}
		}
	}
	amtNode := balNode.child("Amt")
	if amtNode == nil {
		return Balance{}, false, newRecordParseError(ErrInvalidAmount, "Bal", "Amt", recIdx, -1)
	}
	ccy, _ := amtNode.attr("Ccy")
	ind := CreditDebitIndicator(balNode.child("CdtDbtInd").textValue())
	if r.strictValidation && ind != Credit && ind != Debit {
		return Balance{}, false, newRecordParseError(ErrInvalidMessage, "Bal", "CdtDbtInd", recIdx, -1)
	}
	money, err := r.xmlMoney(amtNode.textValue(), ccy, ind)
	if err != nil {
		return Balance{}, false, newRecordParseError(ErrInvalidAmount, "Bal", "Amt", recIdx, -1)
	}

	dt, dtErr := r.decodeDateChoice(balNode.child("Dt"), "Bal.Dt")
	if dtErr != nil {
		return Balance{}, false, newRecordParseError(ErrInvalidDate, "Bal", "Dt", recIdx, -1)
	}

	if tpNode == nil || tpNode.child("CdOrPrtry") == nil {
		return Balance{}, false, nil
	}
	code := tpNode.child("CdOrPrtry").child("Cd").textValue()
	var balType BalanceType
	switch code {
	case "OPBD", "PRCD":
		balType = BalanceOpening
	case "OPAV":
		balType = BalanceOpeningAvailable
	case "CLBD":
		balType = BalanceClosing
	case "CLAV":
		balType = BalanceClosingAvailable
	case "FWAV":
		balType = BalanceForwardAvailable
	case "INFO":
		balType = BalanceInformation
	case "ITAV":
		balType = BalanceInterimAvailable
	case "ITBD":
		balType = BalanceInterim
	case "XPCD":
		balType = BalanceExpectedCredit
	default:
		// Upstream ignores unrecognized balance codes.
		return Balance{}, false, nil
	}

	return Balance{
		Type:   balType,
		Amount: money,
		Date:   dt,
	}, true, nil
}

func (r *Reader) decodeEntry(
	entryNode *xmlNode,
	format Format,
	recIdx int,
	entryIdx int,
	totalDetails *int,
) (Entry, error) {
	amtNode := entryNode.child("Amt")
	if amtNode == nil {
		return Entry{}, newRecordParseError(ErrInvalidAmount, "Ntry", "Amt", recIdx, entryIdx)
	}
	ccy, _ := amtNode.attr("Ccy")
	rawInd := entryNode.child("CdtDbtInd").textValue()
	ind := CreditDebitIndicator(rawInd)
	if r.strictValidation && ind != Credit && ind != Debit {
		return Entry{}, newRecordParseError(ErrInvalidMessage, "Ntry", "CdtDbtInd", recIdx, entryIdx)
	}
	money, err := r.xmlMoney(amtNode.textValue(), ccy, ind)
	if err != nil {
		return Entry{}, newRecordParseError(ErrInvalidAmount, "Ntry", "Amt", recIdx, entryIdx)
	}
	if err := r.validateEntry(entryNode, format, recIdx, entryIdx); err != nil {
		return Entry{}, err
	}

	entry := Entry{
		RecordIndex:    recIdx,
		Index:          entryIdx,
		Amount:         money,
		AdditionalInfo: entryNode.child("AddtlNtryInf").textValue(),
	}

	if bookg := entryNode.child("BookgDt"); bookg != nil {
		dt, dtErr := r.decodeDateChoice(bookg, "BookgDt")
		if dtErr != nil {
			return Entry{}, newRecordParseError(ErrInvalidDate, "Ntry", "BookgDt", recIdx, entryIdx)
		}
		entry.BookingDate = &dt
	}

	if val := entryNode.child("ValDt"); val != nil {
		dt, dtErr := r.decodeDateChoice(val, "ValDt")
		if dtErr != nil {
			return Entry{}, newRecordParseError(ErrInvalidDate, "Ntry", "ValDt", recIdx, entryIdx)
		}
		entry.ValueDate = &dt
	}

	if rvsl := entryNode.child("RvslInd"); rvsl != nil && rvsl.textValue() == "true" {
		entry.ReversalIndicator = true
	}

	if ref := entryNode.child("NtryRef"); ref != nil && ref.textValue() != "" {
		v := ref.textValue()
		entry.Reference = &v
	}

	if acr := entryNode.child("AcctSvcrRef"); acr != nil && acr.textValue() != "" {
		v := acr.textValue()
		entry.AccountServicerReference = &v
	}

	// Match PHP Decoder\Record::addEntries batch payment ID precedence.
	if ntryDtls := entryNode.child("NtryDtls"); ntryDtls != nil {
		if btch := ntryDtls.child("Btch"); btch != nil {
			if pmt := btch.child("PmtInfId"); pmt != nil && pmt.textValue() != "" {
				v := phpTrim(pmt.textValue())
				entry.BatchPaymentID = &v
			}
		}
		if tx := ntryDtls.child("TxDtls"); tx != nil {
			if refs := tx.child("Refs"); refs != nil {
				if pmt := refs.child("PmtInfId"); pmt != nil && pmt.textValue() != "" {
					v := phpTrim(pmt.textValue())
					entry.BatchPaymentID = &v
				}
			}
		}
	}

	if ind == Credit || ind == Debit {
		c := ind
		entry.CreditDebitIndicator = &c
	}

	entry.Status = decodeStatus(entryNode.child("Sts"))

	if bkTxCd := entryNode.child("BkTxCd"); bkTxCd != nil {
		entry.BankTransactionCode = decodeBankTransactionCode(bkTxCd)
	}

	if chrgs := entryNode.child("Chrgs"); chrgs != nil {
		decodedChrgs, chrgsErr := r.decodeCharges(chrgs, recIdx, entryIdx)
		if chrgsErr != nil {
			return Entry{}, chrgsErr
		}
		entry.Charges = decodedChrgs
	}

	// Decode TxDtls under first NtryDtls (matching PHP $xmlEntry->NtryDtls->TxDtls).
	if ntryDtls := entryNode.child("NtryDtls"); ntryDtls != nil {
		for _, txNode := range ntryDtls.childrenByName("TxDtls") {
			if *totalDetails >= r.limits.MaxTransactionDetails {
				return Entry{}, newRecordParseError(ErrLimitExceeded, "TxDtls", "max_transaction_details", recIdx, entryIdx)
			}
			*totalDetails++
			detail, detErr := r.decodeTransactionDetail(txNode, format, ind, recIdx, entryIdx)
			if detErr != nil {
				return Entry{}, detErr
			}
			entry.TransactionDetails = append(entry.TransactionDetails, detail)
		}
	}

	return entry, nil
}

// validateEntry applies the XSD's rules for Ntry in strict mode: Sts and BkTxCd are required,
// Sts is a code in the .001.08 formats and text before that, and camt.052.001.01 has no
// NtryDtls (its TxDtls sit directly under Ntry, where the PHP decoder does not read them).
func (r *Reader) validateEntry(entryNode *xmlNode, format Format, recIdx, entryIdx int) error {
	if !r.strictValidation {
		return nil
	}
	sts := entryNode.child("Sts")
	if sts == nil {
		return newRecordParseError(ErrInvalidMessage, "Ntry", "Sts", recIdx, entryIdx)
	}
	if format.version == "08" {
		if sts.child("Cd") == nil && sts.child("Prtry") == nil {
			return newRecordParseError(ErrInvalidMessage, "Ntry", "Sts", recIdx, entryIdx)
		}
	} else if sts.textValue() == "" {
		return newRecordParseError(ErrInvalidMessage, "Ntry", "Sts", recIdx, entryIdx)
	}
	if entryNode.child("BkTxCd") == nil {
		return newRecordParseError(ErrInvalidMessage, "Ntry", "BkTxCd", recIdx, entryIdx)
	}
	if format == FormatCamt052V01 && entryNode.child("NtryDtls") != nil {
		return newRecordParseError(ErrInvalidMessage, "Ntry", "NtryDtls", recIdx, entryIdx)
	}
	return nil
}

func decodeStatus(stsNode *xmlNode) *string {
	if stsNode == nil {
		return nil
	}
	if cd := stsNode.child("Cd"); cd != nil && cd.textValue() != "" {
		v := cd.textValue()
		return &v
	}
	if prtry := stsNode.child("Prtry"); prtry != nil && prtry.textValue() != "" {
		v := prtry.textValue()
		return &v
	}
	// As in PHP, the text is taken as it is, spaces included.
	if v := stsNode.textValue(); v != "" {
		return &v
	}
	return nil
}

func decodeBankTransactionCode(node *xmlNode) *BankTransactionCode {
	btc := &BankTransactionCode{}
	if prtry := node.child("Prtry"); prtry != nil {
		btc.Proprietary = &ProprietaryBankTransactionCode{
			Code:   prtry.child("Cd").textValue(),
			Issuer: prtry.child("Issr").textValue(),
		}
	}
	if domn := node.child("Domn"); domn != nil {
		d := &DomainBankTransactionCode{
			Code: domn.child("Cd").textValue(),
		}
		if fmly := domn.child("Fmly"); fmly != nil {
			d.Family = &DomainFamilyBankTransactionCode{
				Code:          fmly.child("Cd").textValue(),
				SubFamilyCode: fmly.child("SubFmlyCd").textValue(),
			}
		}
		btc.Domain = d
	}
	return btc
}

func (r *Reader) decodeCharges(chrgsNode *xmlNode, recIdx, entryIdx int) (*Charges, error) {
	charges := &Charges{}
	if ttl := chrgsNode.child("TtlChrgsAndTaxAmt"); ttl != nil {
		ccy, _ := ttl.attr("Ccy")
		m, err := r.xmlMoney(ttl.textValue(), ccy, "")
		if err != nil {
			return nil, newRecordParseError(ErrInvalidAmount, "Chrgs", "TtlChrgsAndTaxAmt", recIdx, entryIdx)
		}
		charges.TotalChargesAndTaxAmount = &m
	}
	for _, rcrd := range chrgsNode.childrenByName("Rcrd") {
		cr := ChargesRecord{}
		if amt := rcrd.child("Amt"); amt != nil {
			ccy, _ := amt.attr("Ccy")
			ind := CreditDebitIndicator(rcrd.child("CdtDbtInd").textValue())
			m, err := r.xmlMoney(amt.textValue(), ccy, ind)
			if err != nil {
				return nil, newRecordParseError(ErrInvalidAmount, "Chrgs.Rcrd", "Amt", recIdx, entryIdx)
			}
			cr.Amount = &m
		}
		// Note: PHP checked CdtDbtInd === 'true' (a quirk); ChrgInclInd === 'true'
		// is the ISO 20022 element. We support PHP's behavior faithfully while
		// checking CdtDbtInd === 'true' as PHP does so conformance fixtures match.
		if cdi := rcrd.child("CdtDbtInd"); cdi != nil && cdi.textValue() == "true" {
			cr.ChargesIncludedIndicator = true
		}
		if tp := rcrd.child("Tp"); tp != nil {
			if prtry := tp.child("Prtry"); prtry != nil {
				if id := prtry.child("Id"); id != nil && id.textValue() != "" {
					v := id.textValue()
					cr.Identification = &v
				}
			}
		}
		charges.Records = append(charges.Records, cr)
	}
	return charges, nil
}

func (r *Reader) decodeTransactionDetail(
	txNode *xmlNode,
	format Format,
	entryCdtDbtInd CreditDebitIndicator,
	recIdx int,
	entryIdx int,
) (EntryTransactionDetail, error) {
	detail := EntryTransactionDetail{}

	if entryCdtDbtInd == Credit || entryCdtDbtInd == Debit {
		c := entryCdtDbtInd
		detail.CreditDebitIndicator = &c
	}
	if r.strictValidation {
		// The XSD requires Amt in a TxDtls of camt.052.001.04, .06, camt.053.001.03, .04 and
		// camt.054.001.04; it is optional in the .001.08 formats. Their Refs allows one Prtry,
		// where later versions allow any number.
		switch format {
		case FormatCamt052V04, FormatCamt052V06, FormatCamt053V03, FormatCamt053V04, FormatCamt054V04:
			if txNode.child("Amt") == nil {
				return EntryTransactionDetail{}, newRecordParseError(ErrInvalidMessage, "TxDtls", "Amt", recIdx, entryIdx)
			}
		case FormatCamt052V02, FormatCamt053V02, FormatCamt054V02:
			if refs := txNode.child("Refs"); refs != nil && len(refs.childrenByName("Prtry")) > 1 {
				return EntryTransactionDetail{}, newRecordParseError(ErrInvalidMessage, "Refs", "Prtry", recIdx, entryIdx)
			}
		}
	}

	if refsNode := txNode.child("Refs"); refsNode != nil {
		detail.Reference = decodeReference(refsNode)
	}

	for _, rpNode := range txNode.childrenByName("RltdPties") {
		if cdtr := rpNode.child("Cdtr"); cdtr != nil {
			p, err := r.decodeRelatedParty(cdtr, PartyRoleCreditor, rpNode.child("CdtrAcct"), format, recIdx, entryIdx)
			if err != nil {
				return EntryTransactionDetail{}, err
			}
			detail.RelatedParties = append(detail.RelatedParties, p)
		}
		if ultCdtr := rpNode.child("UltmtCdtr"); ultCdtr != nil {
			p, err := r.decodeRelatedParty(ultCdtr, PartyRoleUltimateCreditor, nil, format, recIdx, entryIdx)
			if err != nil {
				return EntryTransactionDetail{}, err
			}
			detail.RelatedParties = append(detail.RelatedParties, p)
		}
		if dbtr := rpNode.child("Dbtr"); dbtr != nil {
			p, err := r.decodeRelatedParty(dbtr, PartyRoleDebtor, rpNode.child("DbtrAcct"), format, recIdx, entryIdx)
			if err != nil {
				return EntryTransactionDetail{}, err
			}
			detail.RelatedParties = append(detail.RelatedParties, p)
		}
		if ultDbtr := rpNode.child("UltmtDbtr"); ultDbtr != nil {
			p, err := r.decodeRelatedParty(ultDbtr, PartyRoleUltimateDebtor, nil, format, recIdx, entryIdx)
			if err != nil {
				return EntryTransactionDetail{}, err
			}
			detail.RelatedParties = append(detail.RelatedParties, p)
		}
	}

	for _, raNode := range txNode.childrenByName("RltdAgts") {
		if cdtrAgt := raNode.child("CdtrAgt"); cdtrAgt != nil {
			fin := cdtrAgt.child("FinInstnId")
			detail.RelatedAgents = append(detail.RelatedAgents, RelatedAgent{
				Role: AgentRoleCreditor,
				Name: fin.child("Nm").textValue(),
				BIC:  decodeAgentBIC(fin, format),
			})
		}
		if dbtrAgt := raNode.child("DbtrAgt"); dbtrAgt != nil {
			fin := dbtrAgt.child("FinInstnId")
			detail.RelatedAgents = append(detail.RelatedAgents, RelatedAgent{
				Role: AgentRoleDebtor,
				Name: fin.child("Nm").textValue(),
				BIC:  decodeAgentBIC(fin, format),
			})
		}
	}

	if rmtNode := txNode.child("RmtInf"); rmtNode != nil {
		detail.RemittanceInformation = decodeRemittanceInformation(rmtNode)
	}

	if dtsNode := txNode.child("RltdDts"); dtsNode != nil {
		if accpt := dtsNode.child("AccptncDtTm"); accpt != nil {
			t, err := parseCAMTDate(accpt.textValue(), r.dateLayout, "AccptncDtTm")
			if err != nil {
				return EntryTransactionDetail{}, newRecordParseError(ErrInvalidDate, "RltdDts", "AccptncDtTm", recIdx, entryIdx)
			}
			detail.RelatedDates = &RelatedDates{AcceptanceDateTime: t}
		}
	}

	if rtrNode := txNode.child("RtrInf"); rtrNode != nil {
		if rsn := rtrNode.child("Rsn"); rsn != nil && rsn.child("Cd") != nil {
			detail.ReturnInformation = &ReturnInformation{
				Code:                  rsn.child("Cd").textValue(),
				AdditionalInformation: rtrNode.child("AddtlInf").textValue(),
			}
		}
	}

	if addtl := txNode.child("AddtlTxInf"); addtl != nil {
		v := addtl.textValue()
		detail.AdditionalTransactionInformation = &v
	}

	// PHP EntryTransactionDetail::addBankTransactionCode always creates a
	// BankTransactionCode object on the detail (empty if BkTxCd is absent).
	if bkTxCd := txNode.child("BkTxCd"); bkTxCd != nil {
		detail.BankTransactionCode = decodeBankTransactionCode(bkTxCd)
	} else {
		detail.BankTransactionCode = &BankTransactionCode{}
	}

	if chrgs := txNode.child("Chrgs"); chrgs != nil {
		decodedChrgs, err := r.decodeCharges(chrgs, recIdx, entryIdx)
		if err != nil {
			return EntryTransactionDetail{}, err
		}
		detail.Charges = decodedChrgs
	}

	if amtDtls := txNode.child("AmtDtls"); amtDtls != nil {
		if txAmt := amtDtls.child("TxAmt"); txAmt != nil {
			if amt := txAmt.child("Amt"); amt != nil {
				ccy, _ := amt.attr("Ccy")
				m, err := r.xmlMoney(amt.textValue(), ccy, entryCdtDbtInd)
				if err != nil {
					return EntryTransactionDetail{}, newRecordParseError(ErrInvalidAmount, "AmtDtls.TxAmt", "Amt", recIdx, entryIdx)
				}
				detail.AmountDetails = &m
			}
		}
	}

	if amt := txNode.child("Amt"); amt != nil {
		ccy, _ := amt.attr("Ccy")
		m, err := r.xmlMoney(amt.textValue(), ccy, entryCdtDbtInd)
		if err != nil {
			return EntryTransactionDetail{}, newRecordParseError(ErrInvalidAmount, "TxDtls", "Amt", recIdx, entryIdx)
		}
		detail.Amount = &m
	}

	return detail, nil
}

func decodeAgentBIC(fin *xmlNode, format Format) string {
	if fin == nil {
		return ""
	}
	if format.family == FamilyNotification {
		return fin.child("BICFI").textValue()
	}
	if bic := fin.child("BIC"); bic != nil {
		return bic.textValue()
	}
	return fin.child("BICFI").textValue()
}

func (r *Reader) decodeRelatedParty(
	partyNode *xmlNode,
	role PartyRole,
	acctNode *xmlNode,
	format Format,
	recIdx int,
	entryIdx int,
) (RelatedParty, error) {
	// CAMT v08 wraps party data in <Pty> or <Agt><FinInstnId>; earlier versions
	// place <Nm>, <PstlAdr>, <Id> directly under <Cdtr>/<Dbtr>.
	detailNode := partyNode
	if pty := partyNode.child("Pty"); pty != nil {
		detailNode = pty
	} else if agt := partyNode.child("Agt"); agt != nil {
		if fin := agt.child("FinInstnId"); fin != nil {
			detailNode = fin
		}
	}

	party := RelatedParty{
		Role: role,
		Name: detailNode.childTextPtr("Nm"),
	}

	if adrNode := detailNode.child("PstlAdr"); adrNode != nil {
		adr := decodeAddress(adrNode)
		party.Address = &adr
	}

	if idNode := detailNode.child("Id"); idNode != nil {
		if prvtNode := idNode.child("PrvtId"); prvtNode != nil {
			prvt, err := r.decodePrivateIdentification(prvtNode, recIdx, entryIdx)
			if err != nil {
				return RelatedParty{}, err
			}
			party.Identification = &Identification{
				Kind:    IdentificationKindPrivate,
				Private: prvt,
			}
		} else if orgNode := idNode.child("OrgId"); orgNode != nil {
			org := decodeOrganisationIdentification(orgNode)
			party.Identification = &Identification{
				Kind:         IdentificationKindOrganisation,
				Organisation: org,
			}
		}
	}

	acct, err := r.decodeRelatedPartyAccount(acctNode, format, recIdx, entryIdx)
	if err != nil {
		return RelatedParty{}, err
	}
	party.Account = acct

	return party, nil
}

func decodeReference(refs *xmlNode) *Reference {
	ref := &Reference{
		MessageID:                         refs.childTextPtr("MsgId"),
		AccountServicerReference:          refs.childTextPtr("AcctSvcrRef"),
		PaymentInformationID:              refs.childTextPtr("PmtInfId"),
		InstructionID:                     refs.childTextPtr("InstrId"),
		EndToEndID:                        refs.childTextPtr("EndToEndId"),
		UUIDEndToEndReference:             refs.childTextPtr("UETR"),
		TransactionID:                     refs.childTextPtr("TxId"),
		MandateID:                         refs.childTextPtr("MndtId"),
		ChequeNumber:                      refs.childTextPtr("ChqNb"),
		ClearingSystemReference:           refs.childTextPtr("ClrSysRef"),
		AccountOwnerTransactionID:         refs.childTextPtr("AcctOwnrTxId"),
		AccountServicerTransactionID:      refs.childTextPtr("AcctSvcrTxId"),
		MarketInfrastructureTransactionID: refs.childTextPtr("MktInfrstrctrTxId"),
		ProcessingID:                      refs.childTextPtr("PrcgId"),
	}
	for _, prtry := range refs.childrenByName("Prtry") {
		ref.Proprietaries = append(ref.Proprietaries, ProprietaryReference{
			Type:      prtry.childTextPtr("Tp"),
			Reference: prtry.childTextPtr("Ref"),
		})
	}
	return ref
}

func decodeRemittanceInformation(rmtNode *xmlNode) *RemittanceInformation {
	rmt := &RemittanceInformation{}
	unstructuredExists := false

	for _, ustrd := range rmtNode.childrenByName("Ustrd") {
		msg := ustrd.textValue()
		rmt.UnstructuredBlocks = append(rmt.UnstructuredBlocks, UnstructuredRemittanceInformation{
			Message: msg,
		})
		if rmt.Message == nil {
			unstructuredExists = true
			v := msg
			rmt.Message = &v
		}
	}

	for _, strd := range rmtNode.childrenByName("Strd") {
		block := StructuredRemittanceInformation{
			AdditionalRemittanceInformation: strd.childTextPtr("AddtlRmtInf"),
		}
		if criNode := strd.child("CdtrRefInf"); criNode != nil {
			cri := &CreditorReferenceInformation{
				Ref: criNode.childTextPtr("Ref"),
			}
			if tp := criNode.child("Tp"); tp != nil {
				if cop := tp.child("CdOrPrtry"); cop != nil {
					if prtry := cop.child("Prtry"); prtry != nil {
						v := prtry.textValue()
						cri.Proprietary = &v
					}
					if cd := cop.child("Cd"); cd != nil {
						v := cd.textValue()
						cri.Code = &v
					}
				}
			}
			block.CreditorReferenceInformation = cri
			if !unstructuredExists && rmt.CreditorReferenceInformation == nil {
				rmt.CreditorReferenceInformation = cri
				rmt.Message = cri.Ref
			}
		}
		rmt.StructuredBlocks = append(rmt.StructuredBlocks, block)
	}

	return rmt
}

func decodeRecipient(node *xmlNode) Recipient {
	rcpt := Recipient{
		Name:               node.childTextPtr("Nm"),
		CountryOfResidence: node.childTextPtr("CtryOfRes"),
	}
	if adrNode := node.child("PstlAdr"); adrNode != nil {
		adr := decodeAddress(adrNode)
		rcpt.Address = &adr
	}
	if ctctNode := node.child("CtctDtls"); ctctNode != nil {
		ctct := ContactDetails{
			NamePrefix:   ctctNode.childTextPtr("NmPrfx"),
			Name:         ctctNode.childTextPtr("Nm"),
			PhoneNumber:  ctctNode.childTextPtr("PhneNb"),
			MobileNumber: ctctNode.childTextPtr("MobNb"),
			FaxNumber:    ctctNode.childTextPtr("FaxNb"),
			EmailAddress: ctctNode.childTextPtr("EmailAdr"),
			Other:        ctctNode.childTextPtr("Othr"),
		}
		rcpt.ContactDetails = &ctct
	}
	if idNode := node.child("Id"); idNode != nil {
		if orgNode := idNode.child("OrgId"); orgNode != nil {
			org := decodeOrganisationIdentification(orgNode)
			rcpt.Identification = &Identification{
				Kind:         IdentificationKindOrganisation,
				Organisation: org,
			}
		}
	}
	return rcpt
}

func decodeAddress(node *xmlNode) Address {
	adr := Address{
		Country:            node.childTextPtr("Ctry"),
		CountrySubDivision: node.childTextPtr("CtrySubDvsn"),
		Department:         node.childTextPtr("Dept"),
		SubDepartment:      node.childTextPtr("SubDept"),
		StreetName:         node.childTextPtr("StrtNm"),
		BuildingNumber:     node.childTextPtr("BldgNb"),
		PostCode:           node.childTextPtr("PstCd"),
		TownName:           node.childTextPtr("TwnNm"),
	}
	for _, line := range node.childrenByName("AdrLine") {
		adr.AddressLines = append(adr.AddressLines, line.textValue())
	}
	return adr
}

func decodeOrganisationIdentification(node *xmlNode) *OrganisationIdentification {
	org := &OrganisationIdentification{}
	setID := func(v string) *string {
		val := v
		org.Identification = &val
		return &val
	}

	// Exact mapping order from PHP Decoder\Factory\DTO\OrganisationIdentification.
	if n := node.child("BIC"); n != nil {
		org.BIC = setID(n.textValue())
	}
	if n := node.child("BICOrBEI"); n != nil {
		org.BIC = setID(n.textValue())
	}
	if n := node.child("AnyBIC"); n != nil {
		org.BIC = setID(n.textValue())
	}
	if n := node.child("BICOrBEI"); n != nil {
		org.BEI = setID(n.textValue())
	}
	if n := node.child("IBEI"); n != nil {
		org.IBEI = setID(n.textValue())
	}
	if n := node.child("BEI"); n != nil {
		org.BEI = setID(n.textValue())
	}
	if n := node.child("EANGLN"); n != nil {
		org.EANGLN = setID(n.textValue())
	}
	if n := node.child("USCHU"); n != nil {
		org.CHIPSUniversalID = setID(n.textValue())
	}
	if n := node.child("DUNS"); n != nil {
		org.DUNS = setID(n.textValue())
	}
	if n := node.child("BkPtyId"); n != nil {
		org.BankPartyID = setID(n.textValue())
	}
	if n := node.child("TaxIdNb"); n != nil {
		org.TaxID = setID(n.textValue())
	}

	var other *xmlNode
	if n := node.child("PrtryId"); n != nil {
		other = n
	}
	if n := node.child("Othr"); n != nil {
		other = n
	}
	if other != nil {
		if n := other.child("Id"); n != nil {
			org.OtherID = setID(n.textValue())
		}
		if n := other.child("Issr"); n != nil {
			v := n.textValue()
			org.OtherIssuer = &v
		}
		if n := other.child("Tp"); n != nil {
			v := n.textValue()
			org.OtherType = &v
		}
		if n := other.child("SchmeNm"); n != nil {
			v := n.textValue()
			org.OtherSchemeName = &v
		}
	}

	return org
}

func (r *Reader) decodePrivateIdentification(node *xmlNode, recIdx, entryIdx int) (*PrivateIdentification, error) {
	prvt := &PrivateIdentification{}
	if birth := node.child("DtAndPlcOfBirth"); birth != nil {
		if bd := birth.child("BirthDt"); bd != nil {
			t, err := parseCAMTDate(bd.textValue(), r.dateLayout, "BirthDt")
			if err != nil {
				return nil, newRecordParseError(ErrInvalidDate, "PrvtId", "BirthDt", recIdx, entryIdx)
			}
			prvt.BirthDate = &t
		}
		prvt.ProvinceOfBirth = birth.childTextPtr("PrvcOfBirth")
		prvt.CityOfBirth = birth.childTextPtr("CityOfBirth")
		prvt.CountryOfBirth = birth.childTextPtr("CtryOfBirth")
	}
	if othr := node.child("Othr"); othr != nil {
		prvt.OtherID = othr.childTextPtr("Id")
		if schme := othr.child("SchmeNm"); schme != nil {
			if cd := schme.child("Cd"); cd != nil {
				v := cd.textValue()
				prvt.OtherSchemeName = &v
			}
			if prtry := schme.child("Prtry"); prtry != nil {
				v := prtry.textValue()
				prvt.OtherSchemeName = &v
			}
		}
		prvt.OtherIssuer = othr.childTextPtr("Issr")
	}
	return prvt, nil
}

func (r *Reader) decodeDateChoice(node *xmlNode, element string) (time.Time, error) {
	if node == nil {
		return time.Time{}, newParseError(ErrInvalidDate, element, "missing")
	}
	raw := node.child("Dt").textValue()
	if raw == "" {
		raw = node.child("DtTm").textValue()
	}
	return r.readDate(raw, element, node.child("Dt").textValue() == "")
}

// XML Schema decimal permits a leading plus. Keep the standalone PHP syntax unchanged.
func (r *Reader) xmlMoney(raw, code string, indicator CreditDebitIndicator) (Money, error) {
	s := phpTrim(raw)
	if len(s) > 1 && s[0] == '+' && (isDigit(s[1]) || s[1] == '.') {
		s = s[1:]
	}
	return r.ParseMoney(s, code, indicator)
}
