package camt

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// CreditDebitIndicator represents ISO 20022 CdtDbtInd values.
type CreditDebitIndicator string

const (
	// Credit indicates a credit amount (CRDT).
	Credit CreditDebitIndicator = "CRDT"
	// Debit indicates a debit amount (DBIT), which negates the parsed Money amount.
	Debit CreditDebitIndicator = "DBIT"
)

// Money represents an exact monetary value in the currency's ISO 4217 minor
// units, replacing PHP moneyphp/money without floating-point arithmetic.
//
// Direct fmt formatting and JSON marshaling emit redacted placeholders to
// prevent accidental disclosure of financial figures in logs. Use Amount,
// AmountString, DecimalString, and Currency for explicit access.
type Money struct {
	amount   int64
	currency string
	subunits uint8
}

// NewMoney constructs a Money from exact minor units and a 3-letter ISO 4217
// currency code. As in PHP, the code is upper-cased before it is looked up and kept.
func NewMoney(minorUnits int64, currency string) (Money, error) {
	currency = asciiUpper(currency)
	subunits, ok := CurrencySubunits(currency)
	if !ok {
		return Money{}, newParseError(ErrInvalidAmount, "Amt", "Ccy")
	}
	return Money{
		amount:   minorUnits,
		currency: currency,
		subunits: uint8(subunits),
	}, nil
}

// ParseMoney parses an ISO 20022 decimal amount string and 3-letter ISO 4217
// currency code into exact minor units, negating the result when indicator is
// Debit ("DBIT"). Zero floating-point operations are used.
//
// The amount syntax is the one of PHP's moneyphp/money DecimalMoneyParser, which
// Genkgo\Camt\Util\MoneyFactory::create() uses: an optional minus sign, digits
// before the decimal point, the point, digits after it, where the point and
// either group of digits may be missing. A leading plus sign, a comma and a
// second point are refused. PHP turns a debit through a float first, so it
// accepts forms there that this function refuses, such as 1e5. The currency code
// is upper-cased first, as Money\Currency does.
//
// Fractional digits beyond the currency's ISO 4217 subunit precision are
// rounded half away from zero in exact base-10 arithmetic. Unknown currencies,
// other strings, and int64 overflows return ErrInvalidAmount; the amount is
// checked before the currency, as in PHP.
func ParseMoney(decimal string, currency string, indicator CreditDebitIndicator) (Money, error) {
	s := phpTrim(decimal)
	if s == "" {
		return Money{}, newParseError(ErrInvalidAmount, "Amt", "value")
	}

	neg := false
	if s[0] == '-' {
		neg = true
		s = s[1:]
	}

	// PHP's pattern `^(-)?(\d+)?\.?(\d+)?$`, with a digit in at least one of the two groups: `.5`
	// and `1.` are amounts, `-` and `.` are not.
	intPart, fracPart, _ := strings.Cut(s, ".")
	if !allASCIIDigits(intPart) || !allASCIIDigits(fracPart) || (intPart == "" && fracPart == "") {
		return Money{}, newParseError(ErrInvalidAmount, "Amt", "value")
	}

	currency = asciiUpper(currency)
	subunits, ok := CurrencySubunits(currency)
	if !ok {
		return Money{}, newParseError(ErrInvalidAmount, "Amt", "Ccy")
	}

	// Exact base-10 half-away-from-zero rounding when fractional digits exceed
	// currency subunits (matching PHP moneyphp/money DecimalMoneyParser).
	roundUp := false
	if len(fracPart) > subunits {
		if fracPart[subunits] >= '5' {
			roundUp = true
		}
		fracPart = fracPart[:subunits]
	}

	// Accumulate magnitude in uint64 to safely allow math.MinInt64 when negated.
	var mag uint64
	const maxPos = uint64(math.MaxInt64)
	const maxNeg = uint64(math.MaxInt64) + 1

	addDigit := func(d byte) bool {
		digit := uint64(d - '0')
		if mag > (maxNeg-digit)/10 {
			return false
		}
		mag = mag*10 + digit
		return true
	}

	for i := 0; i < len(intPart); i++ {
		if !addDigit(intPart[i]) {
			return Money{}, newParseError(ErrInvalidAmount, "Amt", "overflow")
		}
	}
	for i := 0; i < subunits; i++ {
		d := byte('0')
		if i < len(fracPart) {
			d = fracPart[i]
		}
		if !addDigit(d) {
			return Money{}, newParseError(ErrInvalidAmount, "Amt", "overflow")
		}
	}
	if roundUp {
		if mag >= maxNeg {
			return Money{}, newParseError(ErrInvalidAmount, "Amt", "overflow")
		}
		mag++
	}

	if indicator == Debit {
		neg = !neg
	}
	if mag == 0 {
		return Money{amount: 0, currency: currency, subunits: uint8(subunits)}, nil
	}

	var signed int64
	if neg {
		if mag > maxNeg {
			return Money{}, newParseError(ErrInvalidAmount, "Amt", "overflow")
		}
		if mag == maxNeg {
			signed = math.MinInt64
		} else {
			signed = -int64(mag)
		}
	} else {
		if mag > maxPos {
			return Money{}, newParseError(ErrInvalidAmount, "Amt", "overflow")
		}
		signed = int64(mag)
	}

	return Money{
		amount:   signed,
		currency: currency,
		subunits: uint8(subunits),
	}, nil
}

// asciiUpper upper-cases ASCII letters and leaves every other byte alone, as
// PHP's strtoupper does.
func asciiUpper(s string) string {
	hasLower := false
	for i := range len(s) {
		if s[i] >= 'a' && s[i] <= 'z' {
			hasLower = true
			break
		}
	}
	if !hasLower {
		return s
	}
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

// Amount returns the signed amount in minor units (for example -2750 for -27.50 CHF).
func (m Money) Amount() int64 { return m.amount }

// AmountString returns the signed integer minor-unit amount as a base-10 string,
// matching PHP Money\Money::getAmount().
func (m Money) AmountString() string { return strconv.FormatInt(m.amount, 10) }

// DecimalString formats the exact decimal amount using the currency's ISO 4217
// subunit width (for example "-27.50" for CHF or "-27" for JPY).
func (m Money) DecimalString() string {
	sub := int(m.subunits)
	if sub == 0 {
		return strconv.FormatInt(m.amount, 10)
	}
	neg := m.amount < 0
	var mag uint64
	if neg {
		if m.amount == math.MinInt64 {
			mag = uint64(math.MaxInt64) + 1
		} else {
			mag = uint64(-m.amount)
		}
	} else {
		mag = uint64(m.amount)
	}
	digits := strconv.FormatUint(mag, 10)
	if len(digits) <= sub {
		digits = strings.Repeat("0", sub-len(digits)+1) + digits
	}
	split := len(digits) - sub
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString(digits[:split])
	b.WriteByte('.')
	b.WriteString(digits[split:])
	return b.String()
}

// Currency returns the 3-letter ISO 4217 currency code.
// Mirrors PHP Money\Money::getCurrency()->getCode().
func (m Money) Currency() string { return m.currency }

// Subunits returns the number of ISO 4217 minor-unit decimal places for the currency.
func (m Money) Subunits() int { return int(m.subunits) }

// IsZero reports whether the amount is zero.
func (m Money) IsZero() bool { return m.amount == 0 }

// IsNegative reports whether the amount is strictly less than zero.
func (m Money) IsNegative() bool { return m.amount < 0 }

// IsPositive reports whether the amount is strictly greater than zero.
func (m Money) IsPositive() bool { return m.amount > 0 }

// Equals reports whether two Money values have the same currency and exact amount.
func (m Money) Equals(other Money) bool {
	return m.amount == other.amount && m.currency == other.currency && m.subunits == other.subunits
}

// Format writes a redacted Money for fmt logging.
func (Money) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("camt.Money{…}"))
}

// MarshalJSON encodes a redacted Money placeholder.
func (Money) MarshalJSON() ([]byte, error) {
	return redactedJSON()
}

func allASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// CurrencySubunits returns the ISO 4217 minor-unit exponent for a 3-letter
// currency code (matching moneyphp/money ISOCurrencies). The code must be in
// upper case; ParseMoney and NewMoney upper-case it for you.
func CurrencySubunits(code string) (int, bool) {
	sub, ok := iso4217Subunits[code]
	return int(sub), ok
}

// iso4217Subunits holds the ISO 4217 currency minor-unit exponents of moneyphp/money v4.10.0
// (resources/currency.php: the active codes with the fund and precious-metal codes), MIT
// licensed; see NOTICE.
var iso4217Subunits = map[string]uint8{
	"AED": 2, "AFN": 2, "ALL": 2, "AMD": 2, "AOA": 2, "ARS": 2, "AUD": 2,
	"AWG": 2, "AZN": 2, "BAM": 2, "BBD": 2, "BDT": 2, "BGN": 2, "BHD": 3, "BIF": 0,
	"BMD": 2, "BND": 2, "BOB": 2, "BOV": 2, "BRL": 2, "BSD": 2, "BTN": 2, "BWP": 2,
	"BYN": 2, "BZD": 2, "CAD": 2, "CDF": 2, "CHE": 2, "CHF": 2, "CHW": 2, "CLF": 4,
	"CLP": 0, "CNY": 2, "COP": 2, "COU": 2, "CRC": 2, "CUP": 2, "CVE": 2,
	"CZK": 2, "DJF": 0, "DKK": 2, "DOP": 2, "DZD": 2, "EGP": 2, "ERN": 2, "ETB": 2,
	"EUR": 2, "FJD": 2, "FKP": 2, "GBP": 2, "GEL": 2, "GHS": 2, "GIP": 2, "GMD": 2,
	"GNF": 0, "GTQ": 2, "GYD": 2, "HKD": 2, "HNL": 2, "HTG": 2, "HUF": 2,
	"IDR": 2, "ILS": 2, "INR": 2, "IQD": 3, "IRR": 2, "ISK": 0, "JMD": 2, "JOD": 3,
	"JPY": 0, "KES": 2, "KGS": 2, "KHR": 2, "KMF": 0, "KPW": 2, "KRW": 0, "KWD": 3,
	"KYD": 2, "KZT": 2, "LAK": 2, "LBP": 2, "LKR": 2, "LRD": 2, "LSL": 2, "LYD": 3,
	"MAD": 2, "MDL": 2, "MGA": 2, "MKD": 2, "MMK": 2, "MNT": 2, "MOP": 2, "MRU": 2,
	"MUR": 2, "MVR": 2, "MWK": 2, "MXN": 2, "MXV": 2, "MYR": 2, "MZN": 2, "NAD": 2,
	"NGN": 2, "NIO": 2, "NOK": 2, "NPR": 2, "NZD": 2, "OMR": 3, "PAB": 2, "PEN": 2,
	"PGK": 2, "PHP": 2, "PKR": 2, "PLN": 2, "PYG": 0, "QAR": 2, "RON": 2, "RSD": 2,
	"RUB": 2, "RWF": 0, "SAR": 2, "SBD": 2, "SCR": 2, "SDG": 2, "SEK": 2, "SGD": 2,
	"SHP": 2, "SLE": 2, "SOS": 2, "SRD": 2, "SSP": 2, "STN": 2, "SVC": 2,
	"SYP": 2, "SZL": 2, "THB": 2, "TJS": 2, "TMT": 2, "TND": 3, "TOP": 2, "TRY": 2,
	"TTD": 2, "TWD": 2, "TZS": 2, "UAH": 2, "UGX": 0, "USD": 2, "USN": 2, "UYI": 0,
	"UYU": 2, "UYW": 4, "UZS": 2, "VED": 2, "VES": 2, "VND": 0, "VUV": 0, "WST": 2,
	"XAD": 2, "XAF": 0, "XAG": 0, "XAU": 0, "XBA": 0, "XBB": 0, "XBC": 0, "XBD": 0,
	"XCD": 2, "XCG": 2, "XDR": 0, "XOF": 0, "XPD": 0, "XPF": 0, "XPT": 0, "XSU": 0,
	"XTS": 0, "XUA": 0, "XXX": 0, "YER": 2, "ZAR": 2, "ZMW": 2, "ZWG": 2,
}
