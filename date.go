package camt

import (
	"strings"
	"time"
)

// ParseDate parses an ISO 20022 date (YYYY-MM-DD) or datetime
// (YYYY-MM-DDTHH:MM:SS[.fractional][Z|±HH:MM]). Dates and naive datetimes
// without a timezone offset are interpreted in UTC.
// Mirrors PHP Genkgo\Camt\Decoder\Date::decode().
func ParseDate(raw string) (time.Time, error) {
	return parseCAMTDate(raw, "", "Date")
}

// ParseDateWithLayout parses a date string using a custom Go time layout in UTC.
// Mirrors PHP Genkgo\Camt\Decoder\Date::fromFormat().
func ParseDateWithLayout(raw, layout string) (time.Time, error) {
	return parseCAMTDate(raw, layout, "Date")
}

// parseCAMTDate parses an ISO 20022 date (YYYY-MM-DD) or datetime
// (YYYY-MM-DDTHH:MM:SS[.fractional][Z|±HH:MM]), or a custom Go time layout when
// layout is non-empty. Dates and naive datetimes without a timezone offset are
// interpreted in UTC, matching PHP DateTimeImmutable under UTC.
func parseCAMTDate(raw, customLayout, element string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, newParseError(ErrInvalidDate, element, "empty")
	}

	if customLayout != "" {
		t, err := time.ParseInLocation(customLayout, s, time.UTC)
		if err != nil {
			return time.Time{}, newParseError(ErrInvalidDate, element, "layout")
		}
		return t, nil
	}

	// ISO date only: YYYY-MM-DD (or YYYY-MM-DDZ / YYYY-MM-DD±HH:MM).
	if len(s) == 10 && s[4] == '-' && s[7] == '-' {
		t, err := time.ParseInLocation(time.DateOnly, s, time.UTC)
		if err != nil {
			return time.Time{}, newParseError(ErrInvalidDate, element, "date")
		}
		return t, nil
	}

	// ISO datetime with timezone (RFC3339 / RFC3339Nano, including fractional seconds).
	if strings.ContainsRune(s, 'T') || strings.ContainsRune(s, 't') {
		norm := s
		if strings.ContainsRune(norm, 't') {
			norm = strings.Replace(norm, "t", "T", 1)
		}
		if hasTimezoneSuffix(norm) {
			t, err := time.Parse(time.RFC3339Nano, norm)
			if err != nil {
				return time.Time{}, newParseError(ErrInvalidDate, element, "datetime")
			}
			return t, nil
		}
		// Naive ISO datetime without timezone suffix: treat as UTC.
		t, err := time.ParseInLocation("2006-01-02T15:04:05.999999999", norm, time.UTC)
		if err != nil {
			return time.Time{}, newParseError(ErrInvalidDate, element, "datetime")
		}
		return t, nil
	}

	// Date with timezone suffix (e.g. 2025-07-23Z or 2025-07-23+02:00).
	if len(s) > 10 && s[4] == '-' && s[7] == '-' {
		datePart := s[:10]
		tzPart := s[10:]
		if tzPart == "Z" || tzPart == "z" {
			t, err := time.ParseInLocation(time.DateOnly, datePart, time.UTC)
			if err != nil {
				return time.Time{}, newParseError(ErrInvalidDate, element, "date")
			}
			return t, nil
		}
		if (tzPart[0] == '+' || tzPart[0] == '-') && len(tzPart) == 6 && tzPart[3] == ':' {
			t, err := time.Parse(time.RFC3339, datePart+"T00:00:00"+tzPart)
			if err != nil {
				return time.Time{}, newParseError(ErrInvalidDate, element, "date")
			}
			return t, nil
		}
	}

	return time.Time{}, newParseError(ErrInvalidDate, element, "format")
}

func hasTimezoneSuffix(s string) bool {
	if s == "" {
		return false
	}
	last := s[len(s)-1]
	if last == 'Z' || last == 'z' {
		return true
	}
	tIdx := strings.IndexByte(s, 'T')
	if tIdx < 0 {
		return false
	}
	afterT := s[tIdx+1:]
	return strings.ContainsAny(afterT, "+-")
}
