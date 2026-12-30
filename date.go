package camt

import (
	"strings"
	"time"
)

// ParseDate parses an ISO 20022 date (YYYY-MM-DD) or datetime
// (YYYY-MM-DDTHH:MM:SS[.fractional][Z|±HH:MM]), as PHP's DateTimeImmutable
// constructor reads them for Genkgo\Camt\Decoder\Date::decode(). A date may
// carry an offset, `T` may be a lower-case `t` or a space, the offset may be
// written `±HHMM` or `±HH:MM`, and the characters PHP's date parser skips
// around a value are ignored. A time without an offset is UTC.
//
// An impossible date or time (2026-02-30, month 13, 25:00) is ErrInvalidDate.
// The two forms the PHP parser accepts beyond the ranges, the leap second `:60` and
// `24:00:00`, are placed on the moment they name, as PHP places them.
func ParseDate(raw string) (time.Time, error) {
	return parseCAMTDate(raw, "", "Date")
}

// ParseDateWithLayout parses a date string using a Go time layout, in UTC.
// Mirrors PHP Genkgo\Camt\Decoder\Date::fromFormat(), whose format letters map
// as Y is 2006, m is 01, d is 02, H is 15, i is 04 and s is 05. A field the
// layout leaves out is 1970-01-01T00:00:00Z, as it is in PHP with `!` in the
// format; without `!` PHP fills it from the current time.
func ParseDateWithLayout(raw, layout string) (time.Time, error) {
	return parseCAMTDate(raw, layout, "Date")
}

// dateSpace holds what PHP's date parser skips before and after a value: the
// ASCII whitespace characters, the NUL byte and a no-break space (U+00A0). Other
// Unicode spaces are an error there.
const dateSpace = " \t\n\r\x0b\x0c\x00\u00a0"

// parseCAMTDate parses an ISO 8601 date or datetime, or a custom Go time layout
// when layout is non-empty. See ParseDate for the accepted forms.
func parseCAMTDate(raw, customLayout, element string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, newParseError(ErrInvalidDate, element, "empty")
	}

	if customLayout != "" {
		// PHP's createFromFormat() reads the value character by character and skips nothing.
		t, err := time.ParseInLocation(customLayout, raw, time.UTC)
		if err != nil {
			return time.Time{}, newParseError(ErrInvalidDate, element, "layout")
		}
		// A layout without a year leaves year 0.
		if t.Year() == 0 {
			t = t.AddDate(1970, 0, 0)
		}
		return t, nil
	}

	s := strings.Trim(raw, dateSpace)
	if s == "" {
		return time.Time{}, newParseError(ErrInvalidDate, element, "empty")
	}

	bad := func() (time.Time, error) {
		return time.Time{}, newParseError(ErrInvalidDate, element, "format")
	}
	b := []byte(s)
	if len(b) < 10 || b[4] != '-' || b[7] != '-' {
		return bad()
	}
	year, yearOK := decimalNumber(b[0:4])
	month, monthOK := decimalNumber(b[5:7])
	day, dayOK := decimalNumber(b[8:10])
	if !yearOK || !monthOK || !dayOK {
		return bad()
	}

	var hour, minute, second, nanosecond, offset int
	var ok, offsetsOK bool
	switch {
	case len(b) == 10:
		offsetsOK = true
	case b[10] == 'Z' || b[10] == 'z' || b[10] == '+' || b[10] == '-':
		offset, offsetsOK = parseUTCOffset(s[10:])
	case b[10] == 'T' || b[10] == 't' || b[10] == ' ':
		rest := b[11:]
		if len(rest) < 8 || rest[2] != ':' || rest[5] != ':' {
			return bad()
		}
		var minuteOK, secondOK bool
		hour, ok = decimalNumber(rest[0:2])
		minute, minuteOK = decimalNumber(rest[3:5])
		second, secondOK = decimalNumber(rest[6:8])
		if !ok || !minuteOK || !secondOK {
			return bad()
		}
		pos := 8
		offsetsOK = true
		if pos < len(rest) && rest[pos] == '.' {
			pos++
			start := pos
			for pos < len(rest) && isDigit(rest[pos]) {
				pos++
			}
			if pos == start {
				return bad()
			}
			// The first nine digits are the nanoseconds; the rest is cut off.
			digits := min(pos, start+9) - start
			for i := range digits {
				nanosecond = nanosecond*10 + int(rest[start+i]-'0')
			}
			for range 9 - digits {
				nanosecond *= 10
			}
		}
		if pos < len(rest) {
			offset, offsetsOK = parseUTCOffset(string(rest[pos:]))
		}
	default:
		return bad()
	}
	if !offsetsOK {
		return bad()
	}

	// time.Date carries the hour 24 and the second 60; everything else out of
	// range is refused, as an impossible date is.
	if month < 1 || month > 12 || day < 1 || day > daysInMonth(year, month) ||
		hour > 24 || minute > 59 || second > 60 {
		return time.Time{}, newParseError(ErrInvalidDate, element, "date")
	}
	return time.Date(year, time.Month(month), day, hour, minute, second, nanosecond, time.FixedZone("", offset)), nil
}

// parseUTCOffset reads `Z`, `z`, `±HH:MM` or `±HHMM` into seconds.
func parseUTCOffset(raw string) (int, bool) {
	if raw == "Z" || raw == "z" {
		return 0, true
	}
	b := []byte(raw)
	if len(b) != 6 && len(b) != 5 {
		return 0, false
	}
	sign := 0
	switch b[0] {
	case '+':
		sign = 1
	case '-':
		sign = -1
	default:
		return 0, false
	}
	rest := b[1:]
	if len(rest) == 5 {
		if rest[2] != ':' {
			return 0, false
		}
		rest = append(rest[:2:2], rest[3:]...)
	}
	hours, hoursOK := decimalNumber(rest[0:2])
	minutes, minutesOK := decimalNumber(rest[2:4])
	if !hoursOK || !minutesOK || hours > 23 || minutes > 59 {
		return 0, false
	}
	return sign * (hours*3600 + minutes*60), true
}

// decimalNumber reads one to four ASCII digits as a decimal number.
func decimalNumber(b []byte) (int, bool) {
	n := 0
	for _, c := range b {
		if !isDigit(c) {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

func daysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	}
	return 0
}

// In the ISO subset the decoder accepts, check the lexical form before
// normalizing offsets, hour 24 and leap seconds. Custom layouts stay explicit.
func (r *Reader) readDate(raw, element string, datetime bool) (time.Time, error) {
	if raw != "" && r.strictValidation && r.dateLayout == "" && !schemaDate(raw, datetime) {
		return time.Time{}, newParseError(ErrInvalidDate, element, "format")
	}
	return parseCAMTDate(raw, r.dateLayout, element)
}

func schemaDate(raw string, datetime bool) bool {
	s := strings.Trim(raw, " \t\r\n")
	if len(s) < 10 {
		return false
	}
	tail := s[10:]
	if datetime {
		if len(tail) < 9 || tail[0] != 'T' || tail[7:9] == "60" {
			return false
		}
		clock := tail[:9]
		tail = tail[9:]
		midnight := strings.HasPrefix(clock, "T24")
		if midnight && clock != "T24:00:00" {
			return false
		}
		if strings.HasPrefix(tail, ".") {
			tail = tail[1:]
			for len(tail) > 0 && isDigit(tail[0]) {
				if midnight && tail[0] != '0' {
					return false
				}
				tail = tail[1:]
			}
		}
	}
	return tail == "" || tail == "Z" || (len(tail) == 6 && (tail[0] == '+' || tail[0] == '-') && tail[3] == ':' && tail[1:] <= "14:00")
}
