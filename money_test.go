package camt

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestParseMoney(t *testing.T) {
	tests := []struct {
		name        string
		decimal     string
		currency    string
		indicator   CreditDebitIndicator
		wantMinor   int64
		wantDecimal string
	}{
		{"chf_credit_default", "27.50", "CHF", "", 2750, "27.50"},
		{"chf_debit", "27.50", "CHF", Debit, -2750, "-27.50"},
		{"chf_credit", "27.50", "CHF", Credit, 2750, "27.50"},
		{"jpy_zero_subunits", "27", "JPY", "", 27, "27"},
		{"jpy_debit", "27", "JPY", Debit, -27, "-27"},
		{"jpy_credit", "27", "JPY", Credit, 27, "27"},
		{"eur_five_decimals_trailing_zeros", "18.15000", "EUR", Credit, 1815, "18.15"},
		{"eur_five_decimals_half_up", "12.34500", "EUR", Credit, 1235, "12.35"},
		{"eur_half_up_odd_debit", "12.335", "EUR", Debit, -1234, "-12.34"},
		{"eur_half_down_below_five", "12.34499", "EUR", Credit, 1234, "12.34"},
		{"jpy_half_up", "10.5", "JPY", Credit, 11, "11"},
		{"eur_one_decimal", "47.4", "EUR", Credit, 4740, "47.40"},
		{"eur_whole_number", "200000", "SEK", Debit, -20000000, "-200000.00"},
		{"zero_debit_normalized", "0", "CHF", Debit, 0, "0.00"},
		{"zero_decimal_debit", "0.000", "EUR", Debit, 0, "0.00"},
		{"bhd_three_subunits", "12.345", "BHD", Credit, 12345, "12.345"},
		{"clf_four_subunits", "1.0025", "CLF", Debit, -10025, "-1.0025"},
		{"large_exact_18_digits", "9999999999999999.99", "EUR", Credit, 999999999999999999, "9999999999999999.99"},
		{"large_exact_debit", "9999999999999999.99", "EUR", Debit, -999999999999999999, "-9999999999999999.99"},
		{"small_cents", "0.01", "EUR", Debit, -1, "-0.01"},
		{"double_negation_debit", "-10.25", "USD", Debit, 1025, "10.25"},
		{"trailing_dot", "10.", "EUR", Credit, 1000, "10.00"}, // PHP: digits, a dot, no fraction
		{"negative_trailing_dot", "-1.", "EUR", Credit, -100, "-1.00"},
		{"leading_zeros", "000123", "EUR", Credit, 12300, "123.00"},
		{"php_trim_characters", "\u000b 1.25\r\n", "EUR", Credit, 125, "1.25"},
		{"lowercase_currency", "10.00", "eur", Credit, 1000, "10.00"}, // Money\Currency upper-cases the code
		{"lowercase_currency_debit", "1.5", "chf", Debit, -150, "-1.50"},
		{"xad", "1.00", "XAD", Credit, 100, "1.00"},
		{"half_up_negative", "-0.005", "EUR", Credit, -1, "-0.01"},
		{"debit_flips_a_negative", "-0.005", "EUR", Debit, 1, "0.01"},
		{"four_subunits_round_up", "0.00005", "CLF", Credit, 1, "0.0001"},
		// PHP's pattern needs a digit in one of its two groups, not before the decimal point.
		{"leading_dot", ".05", "EUR", Credit, 5, "0.05"},
		{"leading_dot_negative", "-.5", "EUR", Credit, -50, "-0.50"},
		{"leading_dot_debit", ".5", "EUR", Debit, -50, "-0.50"},
		{"dot_zero", ".0", "EUR", Credit, 0, "0.00"},
		{"zeros_on_both_sides", "000.500", "EUR", Credit, 50, "0.50"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseMoney(tc.decimal, tc.currency, tc.indicator)
			if err != nil {
				t.Fatalf("ParseMoney(%q, %q, %q) unexpected error: %v", tc.decimal, tc.currency, tc.indicator, err)
			}
			if got.Amount().Int64() != tc.wantMinor {
				t.Errorf("Amount() = %d, want %d", got.Amount().Int64(), tc.wantMinor)
			}
			if got.DecimalString() != tc.wantDecimal {
				t.Errorf("DecimalString() = %q, want %q", got.DecimalString(), tc.wantDecimal)
			}
			if got.Currency() != asciiUpper(tc.currency) {
				t.Errorf("Currency() = %q, want %q", got.Currency(), asciiUpper(tc.currency))
			}
		})
	}
}

func TestParseMoneyErrors(t *testing.T) {
	cases := []struct {
		name      string
		decimal   string
		currency  string
		indicator CreditDebitIndicator
	}{
		{"empty_amount", "", "EUR", Credit},
		{"unknown_currency", "10.00", "ZZZ", Credit},
		{"unknown_lowercase_currency", "10.00", "zzz", Credit},
		{"currencies_php_dropped", "10.00", "ANG", Credit}, // as HRK, CUC, SLL and ZWL
		{"scientific_notation", "1e5", "EUR", Credit},
		{"nan_string", "NaN", "EUR", Credit},
		{"multiple_dots", "1.2.3", "EUR", Credit},
		{"alpha_chars", "10.ab", "EUR", Credit},
		{"minus_and_dot", "-.", "EUR", Credit},     // PHP's pattern needs a digit somewhere
		{"explicit_plus", "+10.25", "USD", Credit}, // PHP's pattern has no plus sign
		{"lone_minus", "-", "EUR", Credit},
		{"lone_dot", ".", "EUR", Credit},
		{"thousand_separator", "1 000", "EUR", Credit},
		{"decimal_comma", "1,00", "EUR", Credit},
		{"unicode_space", "\u205f1.00", "EUR", Credit}, // not one of PHP's trim characters
		{"overflow_positive", "9999999999999999999999999999999999999999.99", "EUR", Credit},
		{"overflow_negative", "9999999999999999999999999999999999999999.99", "EUR", Debit},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseMoney(tc.decimal, tc.currency, tc.indicator)
			if !errors.Is(err, ErrInvalidAmount) {
				t.Fatalf("ParseMoney(%q, %q) error = %v, want ErrInvalidAmount", tc.decimal, tc.currency, err)
			}
		})
	}

	// The message names the field, never the amount.
	for _, decimal := range []string{"NaN", "10.ab", "1e5", "1,00", "9999999999999999999999999999999999999999.99", "+10.25", ".05", "abc"} {
		_, err := ParseMoney(decimal, "ZZZ", Credit)
		if err == nil || strings.Contains(err.Error(), decimal) {
			t.Errorf("ParseMoney(%q) error = %v: it repeats the amount or is nil", decimal, err)
		}
	}
}

// The amount is checked before the currency, as in PHP's DecimalMoneyParser.
func TestParseMoneyChecksTheAmountBeforeTheCurrency(t *testing.T) {
	_, err := ParseMoney("abc", "ZZZ", Credit)
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Field() != "value" {
		t.Errorf("ParseMoney(abc, ZZZ) = %v, want the amount refused first", err)
	}
	_, err = ParseMoney("1.00", "ZZZ", Credit)
	if !errors.As(err, &pe) || pe.Field() != "Ccy" {
		t.Errorf("ParseMoney(1.00, ZZZ) = %v, want the currency refused", err)
	}
}

func TestCurrencyTableMatchesPHP(t *testing.T) {
	if n := len(iso4217Subunits); n != 179 {
		t.Errorf("the table holds %d currencies, want the 179 of moneyphp/money v4.10.0", n)
	}
	for _, code := range []string{"ANG", "CUC", "HRK", "SLL", "ZWL"} {
		if _, ok := CurrencySubunits(code); ok {
			t.Errorf("%s is in the table; PHP's moneyphp/money v4.10.0 does not know it", code)
		}
	}
	for code, want := range map[string]int{"XAD": 2, "JPY": 0, "KWD": 3, "CLF": 4, "XAU": 0, "UYW": 4} {
		if got, ok := CurrencySubunits(code); !ok || got != want {
			t.Errorf("CurrencySubunits(%s) = %d, %v; want %d, true", code, got, ok, want)
		}
	}
}

func TestMoneyHelpersAndRedaction(t *testing.T) {
	pos, err := NewMoney(1250, "EUR")
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	neg, _ := NewMoney(-1250, "EUR")
	zero, _ := NewMoney(0, "EUR")

	if !pos.IsPositive() || pos.IsNegative() || pos.IsZero() {
		t.Errorf("unexpected sign flags for positive Money")
	}
	if !neg.IsNegative() || neg.IsPositive() || neg.IsZero() {
		t.Errorf("unexpected sign flags for negative Money")
	}
	if !zero.IsZero() || zero.IsPositive() || zero.IsNegative() {
		t.Errorf("unexpected sign flags for zero Money")
	}
	if pos.AmountString() != "1250" || pos.Subunits() != 2 {
		t.Errorf("unexpected AmountString=%q Subunits=%d", pos.AmountString(), pos.Subunits())
	}
	if !pos.Equals(pos) || pos.Equals(neg) {
		t.Errorf("unexpected Equals result")
	}

	if got := fmt.Sprintf("%v|%#v", pos, pos); got != "camt.Money{…}|camt.Money{…}" {
		t.Errorf("Money fmt redaction failed: %q", got)
	}
	rawJSON, err := json.Marshal(pos)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if string(rawJSON) != `"[CAMT data redacted]"` {
		t.Errorf("Money JSON redaction failed: %s", rawJSON)
	}
}
