package camt

// MessageFamily identifies the ISO 20022 CAMT message family.
type MessageFamily string

const (
	// FamilyReport identifies camt.052 Bank-to-Customer Account Reports.
	FamilyReport MessageFamily = "camt.052"
	// FamilyStatement identifies camt.053 Bank-to-Customer Statements.
	FamilyStatement MessageFamily = "camt.053"
	// FamilyNotification identifies camt.054 Bank-to-Customer Debit/Credit Notifications.
	FamilyNotification MessageFamily = "camt.054"
)

// Format identifies a supported ISO 20022 CAMT message format version.
// Mirrors PHP Genkgo\Camt\MessageFormatInterface implementations.
type Format struct {
	xmlNS       string
	msgID       string
	name        string
	family      MessageFamily
	version     string
	rootElement string
	recordTag   string
}

var (
	// FormatCamt052V01 is Genkgo\Camt\Camt052\MessageFormat\V01 (camt.052.001.01).
	FormatCamt052V01 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.052.001.01",
		msgID:       "camt.052.001.01",
		name:        "BankToCustomerAccountReportV01",
		family:      FamilyReport,
		version:     "01",
		rootElement: "BkToCstmrAcctRptV01",
		recordTag:   "Rpt",
	}
	// FormatCamt052V02 is Genkgo\Camt\Camt052\MessageFormat\V02 (camt.052.001.02).
	FormatCamt052V02 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.052.001.02",
		msgID:       "camt.052.001.02",
		name:        "BankToCustomerAccountReportV02",
		family:      FamilyReport,
		version:     "02",
		rootElement: "BkToCstmrAcctRpt",
		recordTag:   "Rpt",
	}
	// FormatCamt052V04 is Genkgo\Camt\Camt052\MessageFormat\V04 (camt.052.001.04).
	FormatCamt052V04 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.052.001.04",
		msgID:       "camt.052.001.04",
		name:        "BankToCustomerAccountReportV04",
		family:      FamilyReport,
		version:     "04",
		rootElement: "BkToCstmrAcctRpt",
		recordTag:   "Rpt",
	}
	// FormatCamt052V06 is Genkgo\Camt\Camt052\MessageFormat\V06 (camt.052.001.06).
	FormatCamt052V06 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.052.001.06",
		msgID:       "camt.052.001.06",
		name:        "BankToCustomerAccountReportV06",
		family:      FamilyReport,
		version:     "06",
		rootElement: "BkToCstmrAcctRpt",
		recordTag:   "Rpt",
	}
	// FormatCamt052V08 is Genkgo\Camt\Camt052\MessageFormat\V08 (camt.052.001.08).
	FormatCamt052V08 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.052.001.08",
		msgID:       "camt.052.001.08",
		name:        "BankToCustomerAccountReportV08",
		family:      FamilyReport,
		version:     "08",
		rootElement: "BkToCstmrAcctRpt",
		recordTag:   "Rpt",
	}
	// FormatCamt053V02 is Genkgo\Camt\Camt053\MessageFormat\V02 (camt.053.001.02).
	FormatCamt053V02 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.053.001.02",
		msgID:       "camt.053.001.02",
		name:        "BankToCustomerStatementV02",
		family:      FamilyStatement,
		version:     "02",
		rootElement: "BkToCstmrStmt",
		recordTag:   "Stmt",
	}
	// FormatCamt053V03 is Genkgo\Camt\Camt053\MessageFormat\V03 (camt.053.001.03).
	FormatCamt053V03 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.053.001.03",
		msgID:       "camt.053.001.03",
		name:        "BankToCustomerStatementV03",
		family:      FamilyStatement,
		version:     "03",
		rootElement: "BkToCstmrStmt",
		recordTag:   "Stmt",
	}
	// FormatCamt053V04 is Genkgo\Camt\Camt053\MessageFormat\V04 (camt.053.001.04).
	FormatCamt053V04 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.053.001.04",
		msgID:       "camt.053.001.04",
		name:        "BankToCustomerStatementV04",
		family:      FamilyStatement,
		version:     "04",
		rootElement: "BkToCstmrStmt",
		recordTag:   "Stmt",
	}
	// FormatCamt053V08 is Genkgo\Camt\Camt053\MessageFormat\V08 (camt.053.001.08).
	FormatCamt053V08 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.053.001.08",
		msgID:       "camt.053.001.08",
		name:        "BankToCustomerStatementV08",
		family:      FamilyStatement,
		version:     "08",
		rootElement: "BkToCstmrStmt",
		recordTag:   "Stmt",
	}
	// FormatCamt054V02 is Genkgo\Camt\Camt054\MessageFormat\V02 (camt.054.001.02).
	FormatCamt054V02 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.054.001.02",
		msgID:       "camt.054.001.02",
		name:        "BankToCustomerDebitCreditNotificationV02",
		family:      FamilyNotification,
		version:     "02",
		rootElement: "BkToCstmrDbtCdtNtfctn",
		recordTag:   "Ntfctn",
	}
	// FormatCamt054V04 is Genkgo\Camt\Camt054\MessageFormat\V04 (camt.054.001.04).
	FormatCamt054V04 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.054.001.04",
		msgID:       "camt.054.001.04",
		name:        "BankToCustomerDebitCreditNotificationV04",
		family:      FamilyNotification,
		version:     "04",
		rootElement: "BkToCstmrDbtCdtNtfctn",
		recordTag:   "Ntfctn",
	}
	// FormatCamt054V08 is Genkgo\Camt\Camt054\MessageFormat\V08 (camt.054.001.08).
	FormatCamt054V08 = Format{
		xmlNS:       "urn:iso:std:iso:20022:tech:xsd:camt.054.001.08",
		msgID:       "camt.054.001.08",
		name:        "BankToCustomerDebitCreditNotificationV08",
		family:      FamilyNotification,
		version:     "08",
		rootElement: "BkToCstmrDbtCdtNtfctn",
		recordTag:   "Ntfctn",
	}
)

var allDefaultFormats = []Format{
	FormatCamt052V01,
	FormatCamt052V02,
	FormatCamt052V04,
	FormatCamt052V06,
	FormatCamt052V08,
	FormatCamt053V02,
	FormatCamt053V03,
	FormatCamt053V04,
	FormatCamt053V08,
	FormatCamt054V02,
	FormatCamt054V04,
	FormatCamt054V08,
}

// DefaultFormats returns a fresh slice containing all 12 CAMT message formats
// registered by PHP Genkgo\Camt\Config::getDefault().
func DefaultFormats() []Format {
	out := make([]Format, len(allDefaultFormats))
	copy(out, allDefaultFormats)
	return out
}

// FormatByXMLNS resolves a built-in Format by its ISO 20022 XML namespace URN.
func FormatByXMLNS(xmlNS string) (Format, bool) {
	for _, f := range allDefaultFormats {
		if f.xmlNS == xmlNS {
			return f, true
		}
	}
	return Format{}, false
}

// FormatByMsgID resolves a built-in Format by its ISO 20022 message identifier
// (for example "camt.053.001.08").
func FormatByMsgID(msgID string) (Format, bool) {
	for _, f := range allDefaultFormats {
		if f.msgID == msgID {
			return f, true
		}
	}
	return Format{}, false
}

// XMLNS returns the ISO 20022 XML namespace URN. Mirrors PHP MessageFormatInterface::getXmlNs().
func (f Format) XMLNS() string { return f.xmlNS }

// MsgID returns the ISO 20022 message identifier (for example "camt.053.001.02").
// Mirrors PHP MessageFormatInterface::getMsgId().
func (f Format) MsgID() string { return f.msgID }

// Name returns the ISO 20022 schema name (for example "BankToCustomerStatementV02").
// Mirrors PHP MessageFormatInterface::getName().
func (f Format) Name() string { return f.name }

// Family returns the CAMT family (camt.052, camt.053, or camt.054).
func (f Format) Family() MessageFamily { return f.family }

// Version returns the two-digit version string (for example "02", "08").
func (f Format) Version() string { return f.version }

// String returns the message identifier.
func (f Format) String() string { return f.msgID }

// IsZero reports whether the Format is unset.
func (f Format) IsZero() bool { return f.msgID == "" }

// supportsExtendedAccounts reports whether the format's PHP decoder accepts
// BBAN, UPIC, and PrtryAcct in addition to IBAN and Othr.
func (f Format) supportsExtendedAccounts() bool {
	return f.family == FamilyReport || f.family == FamilyNotification
}

// hasOriginalBusinessQuery reports whether GrpHdr uses camt.054 V04/V08 rules.
func (f Format) hasOriginalBusinessQuery() bool {
	return f.family == FamilyNotification && (f.version == "04" || f.version == "08")
}
