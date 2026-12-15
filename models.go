package camt

import (
	"fmt"
	"iter"
	"time"
)

// RecordKind identifies whether a Record came from camt.052, camt.053, or camt.054.
type RecordKind string

const (
	// RecordKindReport identifies a camt.052 Report (Genkgo\Camt\Camt052\DTO\Report).
	RecordKindReport RecordKind = "report"
	// RecordKindStatement identifies a camt.053 Statement (Genkgo\Camt\Camt053\DTO\Statement).
	RecordKindStatement RecordKind = "statement"
	// RecordKindNotification identifies a camt.054 Notification (Genkgo\Camt\Camt054\DTO\Notification).
	RecordKindNotification RecordKind = "notification"
)

// BalanceType identifies an ISO 20022 balance classification.
// Mirrors PHP Genkgo\Camt\DTO\Balance TYPE_* constants.
type BalanceType string

const (
	// BalanceOpening maps ISO 20022 OPBD and PRCD (Balance::TYPE_OPENING).
	BalanceOpening BalanceType = "opening"
	// BalanceOpeningAvailable maps ISO 20022 OPAV (Balance::TYPE_OPENING_AVAILABLE).
	BalanceOpeningAvailable BalanceType = "opening_available"
	// BalanceClosing maps ISO 20022 CLBD (Balance::TYPE_CLOSING).
	BalanceClosing BalanceType = "closing"
	// BalanceClosingAvailable maps ISO 20022 CLAV (Balance::TYPE_CLOSING_AVAILABLE).
	BalanceClosingAvailable BalanceType = "closing_available"
	// BalanceForwardAvailable maps ISO 20022 FWAV (Balance::TYPE_FORWARD_AVAILABLE).
	BalanceForwardAvailable BalanceType = "forward_available"
	// BalanceInformation maps ISO 20022 INFO (Balance::TYPE_INFORMATION).
	BalanceInformation BalanceType = "information"
	// BalanceInterim maps ISO 20022 ITBD (Balance::TYPE_INTERIM).
	BalanceInterim BalanceType = "interim"
	// BalanceInterimAvailable maps ISO 20022 ITAV (Balance::TYPE_INTERIM_AVAILABLE).
	BalanceInterimAvailable BalanceType = "interim_available"
	// BalanceExpectedCredit maps ISO 20022 XPCD (Balance::TYPE_EXPECTED_CREDIT).
	BalanceExpectedCredit BalanceType = "expected_credit"
)

// AccountKind identifies the ISO 20022 account identifier subtype.
type AccountKind string

const (
	// AccountKindIBAN corresponds to PHP Genkgo\Camt\DTO\IbanAccount.
	AccountKindIBAN AccountKind = "iban"
	// AccountKindBBAN corresponds to PHP Genkgo\Camt\DTO\BBANAccount.
	AccountKindBBAN AccountKind = "bban"
	// AccountKindUPIC corresponds to PHP Genkgo\Camt\DTO\UPICAccount.
	AccountKindUPIC AccountKind = "upic"
	// AccountKindProprietary corresponds to PHP Genkgo\Camt\DTO\ProprietaryAccount.
	AccountKindProprietary AccountKind = "proprietary"
	// AccountKindOther corresponds to PHP Genkgo\Camt\DTO\OtherAccount.
	AccountKindOther AccountKind = "other"
)

// PartyRole identifies a related party's role in an entry transaction detail.
type PartyRole string

const (
	// PartyRoleCreditor corresponds to PHP Genkgo\Camt\DTO\Creditor (Cdtr).
	PartyRoleCreditor PartyRole = "creditor"
	// PartyRoleUltimateCreditor corresponds to PHP Genkgo\Camt\DTO\UltimateCreditor (UltmtCdtr).
	PartyRoleUltimateCreditor PartyRole = "ultimate_creditor"
	// PartyRoleDebtor corresponds to PHP Genkgo\Camt\DTO\Debtor (Dbtr).
	PartyRoleDebtor PartyRole = "debtor"
	// PartyRoleUltimateDebtor corresponds to PHP Genkgo\Camt\DTO\UltimateDebtor (UltmtDbtr).
	PartyRoleUltimateDebtor PartyRole = "ultimate_debtor"
)

// AgentRole identifies a related financial institution agent's role.
type AgentRole string

const (
	// AgentRoleCreditor corresponds to PHP Genkgo\Camt\DTO\CreditorAgent (CdtrAgt).
	AgentRoleCreditor AgentRole = "creditor_agent"
	// AgentRoleDebtor corresponds to PHP Genkgo\Camt\DTO\DebtorAgent (DbtrAgt).
	AgentRoleDebtor AgentRole = "debtor_agent"
)

// IdentificationKind distinguishes organisation vs private party identification.
type IdentificationKind string

const (
	// IdentificationKindOrganisation corresponds to PHP Genkgo\Camt\DTO\OrganisationIdentification.
	IdentificationKindOrganisation IdentificationKind = "organisation"
	// IdentificationKindPrivate corresponds to PHP Genkgo\Camt\DTO\PrivateIdentification.
	IdentificationKindPrivate IdentificationKind = "private"
)

// Message is the decoded top-level ISO 20022 CAMT message.
// Mirrors PHP Genkgo\Camt\DTO\Message.
type Message struct {
	MessageFormat Format
	GroupHeader   GroupHeader
	Records       []Record
}

// Entries yields every Entry across all Records in document order.
// Mirrors PHP Genkgo\Camt\DTO\Message::getEntries() and EntryIterator.
func (m *Message) Entries() iter.Seq[Entry] {
	return func(yield func(Entry) bool) {
		if m == nil {
			return
		}
		for i := range m.Records {
			for j := range m.Records[i].Entries {
				if !yield(m.Records[i].Entries[j]) {
					return
				}
			}
		}
	}
}

// AllEntries collects every Entry across all Records into a flat slice.
func (m *Message) AllEntries() []Entry {
	if m == nil {
		return nil
	}
	total := 0
	for i := range m.Records {
		total += len(m.Records[i].Entries)
	}
	if total == 0 {
		return nil
	}
	out := make([]Entry, 0, total)
	for i := range m.Records {
		out = append(out, m.Records[i].Entries...)
	}
	return out
}

// GroupHeader holds the message-level GrpHdr fields.
// Mirrors PHP Genkgo\Camt\DTO\GroupHeader and Genkgo\Camt\Camt054\DTO\V04\GroupHeader.
type GroupHeader struct {
	MessageID             string
	CreatedOn             time.Time
	AdditionalInformation *string
	MessageRecipient      *Recipient
	Pagination            *Pagination
	OriginalBusinessQuery *OriginalBusinessQuery
}

// OriginalBusinessQuery holds camt.054 v04/v08 GrpHdr.OrgnlBizQry fields.
// Mirrors PHP Genkgo\Camt\Camt054\DTO\V04\OriginalBusinessQuery.
type OriginalBusinessQuery struct {
	MessageID     string
	MessageNameID *string
	CreatedOn     *time.Time
}

// Pagination holds MsgPgntn / RptPgntn / StmtPgntn / NtfctnPgntn fields.
// Mirrors PHP Genkgo\Camt\DTO\Pagination.
type Pagination struct {
	PageNumber string
	LastPage   bool
}

// Recipient holds GrpHdr.MsgRcpt details.
// Mirrors PHP Genkgo\Camt\DTO\Recipient.
type Recipient struct {
	Name               *string
	Address            *Address
	CountryOfResidence *string
	ContactDetails     *ContactDetails
	Identification     *Identification
}

// ContactDetails holds MsgRcpt.CtctDtls fields.
// Mirrors PHP Genkgo\Camt\DTO\ContactDetails.
type ContactDetails struct {
	NamePrefix   *string
	Name         *string
	PhoneNumber  *string
	MobileNumber *string
	FaxNumber    *string
	EmailAddress *string
	Other        *string
}

// Address holds ISO 20022 PstlAdr postal address fields.
// Mirrors PHP Genkgo\Camt\DTO\Address.
type Address struct {
	Country            *string
	CountrySubDivision *string
	AddressLines       []string
	Department         *string
	SubDepartment      *string
	StreetName         *string
	BuildingNumber     *string
	PostCode           *string
	TownName           *string
}

// Identification wraps either an OrganisationIdentification or a
// PrivateIdentification. Mirrors PHP Genkgo\Camt\DTO\Identification.
type Identification struct {
	Kind         IdentificationKind
	Organisation *OrganisationIdentification
	Private      *PrivateIdentification
}

// Value returns the primary identification string, matching PHP
// Identification::getIdentification().
func (id *Identification) Value() *string {
	if id == nil {
		return nil
	}
	if id.Organisation != nil {
		return id.Organisation.Identification
	}
	if id.Private != nil {
		return id.Private.Identification
	}
	return nil
}

// OrganisationIdentification holds OrgId fields.
// Mirrors PHP Genkgo\Camt\DTO\OrganisationIdentification.
type OrganisationIdentification struct {
	Identification   *string
	BIC              *string
	IBEI             *string
	BEI              *string
	EANGLN           *string
	CHIPSUniversalID *string
	DUNS             *string
	BankPartyID      *string
	TaxID            *string
	Issuer           *string
	OtherID          *string
	OtherIssuer      *string
	OtherSchemeName  *string
	OtherType        *string
}

// PrivateIdentification holds PrvtId fields.
// Mirrors PHP Genkgo\Camt\DTO\PrivateIdentification.
type PrivateIdentification struct {
	Identification  *string
	BirthDate       *time.Time
	ProvinceOfBirth *string
	CityOfBirth     *string
	CountryOfBirth  *string
	OtherID         *string
	OtherIssuer     *string
	OtherSchemeName *string
}

// Record represents a camt.052 Report, camt.053 Statement, or camt.054 Notification.
// Mirrors PHP Genkgo\Camt\DTO\Record and Genkgo\Camt\DTO\RecordWithBalances.
type Record struct {
	Kind                     RecordKind
	ID                       string
	CreatedOn                *time.Time
	Account                  Account
	Pagination               *Pagination
	ElectronicSequenceNumber *string
	LegalSequenceNumber      *string
	CopyDuplicateIndicator   *string
	FromDate                 *time.Time
	ToDate                   *time.Time
	Balances                 []Balance
	Entries                  []Entry
	AdditionalInformation    *string
}

// Balance holds a statement or report balance entry (Bal).
// Mirrors PHP Genkgo\Camt\DTO\Balance.
type Balance struct {
	Type   BalanceType
	Amount Money
	Date   time.Time
}

// Account represents a bank account identified by IBAN, BBAN, UPIC,
// proprietary ID, or Other identification.
// Mirrors PHP Genkgo\Camt\DTO\Account subclasses.
type Account struct {
	Kind           AccountKind
	Identification string
	IBAN           *IBAN
	Name           *string
	SchemeName     *string
	Issuer         *string
}

// Entry represents a single booked or pending bank entry (Ntry).
// Mirrors PHP Genkgo\Camt\DTO\Entry.
type Entry struct {
	RecordIndex              int
	Index                    int
	Amount                   Money
	BookingDate              *time.Time
	ValueDate                *time.Time
	TransactionDetails       []EntryTransactionDetail
	ReversalIndicator        bool
	Reference                *string
	AccountServicerReference *string
	BatchPaymentID           *string
	AdditionalInfo           string
	BankTransactionCode      *BankTransactionCode
	Charges                  *Charges
	Status                   *string
	CreditDebitIndicator     *CreditDebitIndicator
}

// FirstTransactionDetail returns the first EntryTransactionDetail or nil.
// Mirrors PHP Genkgo\Camt\DTO\Entry::getTransactionDetail().
func (e *Entry) FirstTransactionDetail() *EntryTransactionDetail {
	if e == nil || len(e.TransactionDetails) == 0 {
		return nil
	}
	return &e.TransactionDetails[0]
}

// EntryTransactionDetail holds an individual TxDtls item under an Entry.
// Mirrors PHP Genkgo\Camt\DTO\EntryTransactionDetail.
type EntryTransactionDetail struct {
	Reference                        *Reference
	RelatedParties                   []RelatedParty
	RelatedAgents                    []RelatedAgent
	RemittanceInformation            *RemittanceInformation
	RelatedDates                     *RelatedDates
	ReturnInformation                *ReturnInformation
	AdditionalTransactionInformation *string
	BankTransactionCode              *BankTransactionCode
	Charges                          *Charges
	AmountDetails                    *Money
	Amount                           *Money
	CreditDebitIndicator             *CreditDebitIndicator
}

// FirstRelatedParty returns the first RelatedParty or nil.
// Mirrors PHP Genkgo\Camt\DTO\EntryTransactionDetail::getRelatedParty().
func (d *EntryTransactionDetail) FirstRelatedParty() *RelatedParty {
	if d == nil || len(d.RelatedParties) == 0 {
		return nil
	}
	return &d.RelatedParties[0]
}

// FirstRelatedAgent returns the first RelatedAgent or nil.
// Mirrors PHP Genkgo\Camt\DTO\EntryTransactionDetail::getRelatedAgent().
func (d *EntryTransactionDetail) FirstRelatedAgent() *RelatedAgent {
	if d == nil || len(d.RelatedAgents) == 0 {
		return nil
	}
	return &d.RelatedAgents[0]
}

// Reference holds transaction reference identifiers from TxDtls.Refs.
// Mirrors PHP Genkgo\Camt\DTO\Reference.
type Reference struct {
	MessageID                         *string
	AccountServicerReference          *string
	PaymentInformationID              *string
	InstructionID                     *string
	EndToEndID                        *string
	UUIDEndToEndReference             *string
	TransactionID                     *string
	MandateID                         *string
	ChequeNumber                      *string
	ClearingSystemReference           *string
	AccountOwnerTransactionID         *string
	AccountServicerTransactionID      *string
	MarketInfrastructureTransactionID *string
	ProcessingID                      *string
	Proprietaries                     []ProprietaryReference
}

// ProprietaryReference holds a Refs.Prtry type/reference pair.
// Mirrors PHP Genkgo\Camt\DTO\ProprietaryReference.
type ProprietaryReference struct {
	Type      *string
	Reference *string
}

// RelatedParty holds a transaction counterparty and optional account.
// Mirrors PHP Genkgo\Camt\DTO\RelatedParty and RelatedPartyTypeInterface.
type RelatedParty struct {
	Role           PartyRole
	Name           *string
	Address        *Address
	Identification *Identification
	Account        *Account
}

// RelatedAgent holds a creditor or debtor financial institution agent.
// Mirrors PHP Genkgo\Camt\DTO\RelatedAgent, CreditorAgent, and DebtorAgent.
type RelatedAgent struct {
	Role AgentRole
	Name string
	BIC  string
}

// RemittanceInformation holds structured and unstructured remittance data.
// Mirrors PHP Genkgo\Camt\DTO\RemittanceInformation.
type RemittanceInformation struct {
	Message                      *string
	CreditorReferenceInformation *CreditorReferenceInformation
	StructuredBlocks             []StructuredRemittanceInformation
	UnstructuredBlocks           []UnstructuredRemittanceInformation
}

// FirstStructuredBlock returns the first StructuredRemittanceInformation or nil.
// Mirrors PHP Genkgo\Camt\DTO\RemittanceInformation::getStructuredBlock().
func (r *RemittanceInformation) FirstStructuredBlock() *StructuredRemittanceInformation {
	if r == nil || len(r.StructuredBlocks) == 0 {
		return nil
	}
	return &r.StructuredBlocks[0]
}

// FirstUnstructuredBlock returns the first UnstructuredRemittanceInformation or nil.
// Mirrors PHP Genkgo\Camt\DTO\RemittanceInformation::getUnstructuredBlock().
func (r *RemittanceInformation) FirstUnstructuredBlock() *UnstructuredRemittanceInformation {
	if r == nil || len(r.UnstructuredBlocks) == 0 {
		return nil
	}
	return &r.UnstructuredBlocks[0]
}

// StructuredRemittanceInformation holds a single RmtInf.Strd block.
// Mirrors PHP Genkgo\Camt\DTO\StructuredRemittanceInformation.
type StructuredRemittanceInformation struct {
	CreditorReferenceInformation    *CreditorReferenceInformation
	AdditionalRemittanceInformation *string
}

// CreditorReferenceInformation holds Strd.CdtrRefInf fields.
// Mirrors PHP Genkgo\Camt\DTO\CreditorReferenceInformation.
type CreditorReferenceInformation struct {
	Ref         *string
	Code        *string
	Proprietary *string
}

// UnstructuredRemittanceInformation holds a single RmtInf.Ustrd message.
// Mirrors PHP Genkgo\Camt\DTO\UnstructuredRemittanceInformation.
type UnstructuredRemittanceInformation struct {
	Message string
}

// RelatedDates holds TxDtls.RltdDts.AccptncDtTm.
// Mirrors PHP Genkgo\Camt\DTO\RelatedDates.
type RelatedDates struct {
	AcceptanceDateTime time.Time
}

// ReturnInformation holds TxDtls.RtrInf fields.
// Mirrors PHP Genkgo\Camt\DTO\ReturnInformation.
type ReturnInformation struct {
	Code                  string
	AdditionalInformation string
}

// BankTransactionCode holds ISO 20022 BkTxCd domain and proprietary codes.
// Mirrors PHP Genkgo\Camt\DTO\BankTransactionCode.
type BankTransactionCode struct {
	Proprietary *ProprietaryBankTransactionCode
	Domain      *DomainBankTransactionCode
}

// DomainBankTransactionCode holds BkTxCd.Domn.
// Mirrors PHP Genkgo\Camt\DTO\DomainBankTransactionCode.
type DomainBankTransactionCode struct {
	Code   string
	Family *DomainFamilyBankTransactionCode
}

// DomainFamilyBankTransactionCode holds BkTxCd.Domn.Fmly.
// Mirrors PHP Genkgo\Camt\DTO\DomainFamilyBankTransactionCode.
type DomainFamilyBankTransactionCode struct {
	Code          string
	SubFamilyCode string
}

// ProprietaryBankTransactionCode holds BkTxCd.Prtry.
// Mirrors PHP Genkgo\Camt\DTO\ProprietaryBankTransactionCode.
type ProprietaryBankTransactionCode struct {
	Code   string
	Issuer string
}

// Charges holds Chrgs totals and individual charge records.
// Mirrors PHP Genkgo\Camt\DTO\Charges.
type Charges struct {
	TotalChargesAndTaxAmount *Money
	Records                  []ChargesRecord
}

// FirstRecord returns the first ChargesRecord or nil.
// Mirrors PHP Genkgo\Camt\DTO\Charges::getRecord().
func (c *Charges) FirstRecord() *ChargesRecord {
	if c == nil || len(c.Records) == 0 {
		return nil
	}
	return &c.Records[0]
}

// ChargesRecord holds a single Chrgs.Rcrd item.
// Mirrors PHP Genkgo\Camt\DTO\ChargesRecord.
type ChargesRecord struct {
	Amount                   *Money
	ChargesIncludedIndicator bool
	Identification           *string
}

// ---------------------------------------------------------------------------
// Privacy-safe formatting and JSON redaction for financial models
// ---------------------------------------------------------------------------

func redactedJSON() ([]byte, error) { return []byte(`"[CAMT data redacted]"`), nil }

// Format writes a redacted Message for fmt logging.
func (Message) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Message{…}")) }

// Format writes a redacted GroupHeader for fmt logging.
func (GroupHeader) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.GroupHeader{…}")) }

// Format writes a redacted OriginalBusinessQuery for fmt logging.
func (OriginalBusinessQuery) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.OriginalBusinessQuery{…}"))
}

// Format writes a redacted Recipient for fmt logging.
func (Recipient) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Recipient{…}")) }

// Format writes a redacted ContactDetails for fmt logging.
func (ContactDetails) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.ContactDetails{…}"))
}

// Format writes a redacted Address for fmt logging.
func (Address) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Address{…}")) }

// Format writes a redacted Identification for fmt logging.
func (Identification) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.Identification{…}"))
}

// Format writes a redacted OrganisationIdentification for fmt logging.
func (OrganisationIdentification) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.OrganisationIdentification{…}"))
}

// Format writes a redacted PrivateIdentification for fmt logging.
func (PrivateIdentification) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.PrivateIdentification{…}"))
}

// Format writes a redacted Record for fmt logging.
func (Record) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Record{…}")) }

// Format writes a redacted Balance for fmt logging.
func (Balance) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Balance{…}")) }

// Format writes a redacted Account for fmt logging.
func (Account) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Account{…}")) }

// Format writes a redacted Entry for fmt logging.
func (Entry) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Entry{…}")) }

// Format writes a redacted EntryTransactionDetail for fmt logging.
func (EntryTransactionDetail) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.EntryTransactionDetail{…}"))
}

// Format writes a redacted Reference for fmt logging.
func (Reference) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Reference{…}")) }

// Format writes a redacted ProprietaryReference for fmt logging.
func (ProprietaryReference) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.ProprietaryReference{…}"))
}

// Format writes a redacted RelatedParty for fmt logging.
func (RelatedParty) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.RelatedParty{…}")) }

// Format writes a redacted RelatedAgent for fmt logging.
func (RelatedAgent) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.RelatedAgent{…}")) }

// Format writes a redacted RemittanceInformation for fmt logging.
func (RemittanceInformation) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.RemittanceInformation{…}"))
}

// Format writes a redacted StructuredRemittanceInformation for fmt logging.
func (StructuredRemittanceInformation) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.StructuredRemittanceInformation{…}"))
}

// Format writes a redacted CreditorReferenceInformation for fmt logging.
func (CreditorReferenceInformation) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.CreditorReferenceInformation{…}"))
}

// Format writes a redacted UnstructuredRemittanceInformation for fmt logging.
func (UnstructuredRemittanceInformation) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.UnstructuredRemittanceInformation{…}"))
}

// Format writes a redacted ReturnInformation for fmt logging.
func (ReturnInformation) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.ReturnInformation{…}"))
}

// Format writes a redacted Charges for fmt logging.
func (Charges) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.Charges{…}")) }

// Format writes a redacted ChargesRecord for fmt logging.
func (ChargesRecord) Format(s fmt.State, _ rune) { _, _ = s.Write([]byte("camt.ChargesRecord{…}")) }

// MarshalJSON encodes a redacted Message.
func (Message) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted GroupHeader.
func (GroupHeader) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted OriginalBusinessQuery.
func (OriginalBusinessQuery) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Recipient.
func (Recipient) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted ContactDetails.
func (ContactDetails) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Address.
func (Address) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Identification.
func (Identification) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted OrganisationIdentification.
func (OrganisationIdentification) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted PrivateIdentification.
func (PrivateIdentification) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Record.
func (Record) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Balance.
func (Balance) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Account.
func (Account) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Entry.
func (Entry) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted EntryTransactionDetail.
func (EntryTransactionDetail) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Reference.
func (Reference) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted ProprietaryReference.
func (ProprietaryReference) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted RelatedParty.
func (RelatedParty) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted RelatedAgent.
func (RelatedAgent) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted RemittanceInformation.
func (RemittanceInformation) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted StructuredRemittanceInformation.
func (StructuredRemittanceInformation) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted CreditorReferenceInformation.
func (CreditorReferenceInformation) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted UnstructuredRemittanceInformation.
func (UnstructuredRemittanceInformation) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted ReturnInformation.
func (ReturnInformation) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Charges.
func (Charges) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted ChargesRecord.
func (ChargesRecord) MarshalJSON() ([]byte, error) { return redactedJSON() }
