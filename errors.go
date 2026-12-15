package camt

import (
	"errors"
	"fmt"
)

var (
	// ErrIO indicates the parser could not read the input. File paths and
	// underlying OS error strings are intentionally omitted to avoid leaking
	// local paths into logs.
	ErrIO = errors.New("could not read CAMT input")
	// ErrEmptyDocument indicates the input contains no XML root element.
	// Mirrors PHP Genkgo\Camt\Exception\ReaderException ("Empty document").
	ErrEmptyDocument = errors.New("empty CAMT XML document")
	// ErrInputTooLarge indicates the input exceeded Limits.MaxBytes.
	ErrInputTooLarge = errors.New("CAMT input exceeds byte limit")
	// ErrLimitExceeded indicates the input exceeded a structural parser limit
	// (nesting depth, element count, record count, entry count, detail count, or
	// text size).
	ErrLimitExceeded = errors.New("CAMT input exceeds structural limit")
	// ErrInvalidEncoding indicates the input contains invalid UTF-8 bytes.
	ErrInvalidEncoding = errors.New("invalid UTF-8 encoding in CAMT input")
	// ErrUnsafeXML indicates the XML contains a disallowed directive such as
	// DOCTYPE or ENTITY.
	ErrUnsafeXML = errors.New("disallowed XML directive in CAMT input")
	// ErrInvalidXML indicates malformed XML syntax.
	ErrInvalidXML = errors.New("malformed CAMT XML")
	// ErrUnsupportedFormat indicates the Document XML namespace does not match
	// any configured Format. Mirrors PHP Genkgo\Camt\Exception\ReaderException.
	ErrUnsupportedFormat = errors.New("unsupported CAMT message format")
	// ErrInvalidMessage indicates the XML does not satisfy the CAMT message
	// structure or required fields. Mirrors PHP Genkgo\Camt\Exception\InvalidMessageException.
	ErrInvalidMessage = errors.New("invalid CAMT message")
	// ErrInvalidDate indicates a missing, malformed, or impossible ISO 20022
	// date or datetime value.
	ErrInvalidDate = errors.New("invalid CAMT date")
	// ErrInvalidAmount indicates a malformed decimal amount, unknown ISO 4217
	// currency code, excess fractional precision, or integer overflow.
	ErrInvalidAmount = errors.New("invalid CAMT monetary amount")
	// ErrInvalidIBAN indicates an invalid IBAN format, unknown country code,
	// wrong length, or failed ISO 7064 mod-97 checksum. Mirrors PHP
	// Genkgo\Camt\Iban InvalidArgumentException.
	ErrInvalidIBAN = errors.New("invalid IBAN")
)

// ParseError locates a CAMT parsing failure without including raw XML text,
// account numbers, IBANs, balances, or party names. Use errors.Is with a
// sentinel error and errors.As to inspect Element, Field, or indices.
type ParseError struct {
	cause       error
	element     string
	field       string
	recordIndex int
	entryIndex  int
}

func newParseError(cause error, element, field string) *ParseError {
	return &ParseError{
		cause:       cause,
		element:     element,
		field:       field,
		recordIndex: -1,
		entryIndex:  -1,
	}
}

func newRecordParseError(cause error, element, field string, recordIdx, entryIdx int) *ParseError {
	return &ParseError{
		cause:       cause,
		element:     element,
		field:       field,
		recordIndex: recordIdx,
		entryIndex:  entryIdx,
	}
}

// Element returns the XML element name where parsing failed, if known.
func (e *ParseError) Element() string { return e.element }

// Field returns the affected field or constraint name, if known.
func (e *ParseError) Field() string { return e.field }

// RecordIndex returns the zero-based record index, or -1 if not within a record.
func (e *ParseError) RecordIndex() int { return e.recordIndex }

// EntryIndex returns the zero-based entry index within the record, or -1 if not
// within an entry.
func (e *ParseError) EntryIndex() int { return e.entryIndex }

// Error formats a privacy-safe diagnostic message omitting all raw input values.
func (e *ParseError) Error() string {
	msg := e.cause.Error()
	if e.element != "" && e.field != "" {
		msg = fmt.Sprintf("%s (%s.%s)", msg, e.element, e.field)
	} else if e.element != "" {
		msg = fmt.Sprintf("%s (%s)", msg, e.element)
	} else if e.field != "" {
		msg = fmt.Sprintf("%s (%s)", msg, e.field)
	}
	if e.recordIndex >= 0 && e.entryIndex >= 0 {
		return fmt.Sprintf("%s at record %d entry %d", msg, e.recordIndex, e.entryIndex)
	}
	if e.recordIndex >= 0 {
		return fmt.Sprintf("%s at record %d", msg, e.recordIndex)
	}
	return msg
}

// Unwrap returns the underlying sentinel error for errors.Is.
func (e *ParseError) Unwrap() error { return e.cause }
