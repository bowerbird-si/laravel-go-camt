package camt

import (
	"encoding/json"
	"errors"
	"fmt"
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
		{"leading_dot", ".05", "EUR", Credit, 5, "0.05"},
		{"explicit_plus", "+10.25", "USD", Credit, 1025, "10.25"},
		{"double_negation_debit", "-10.25", "USD", Debit, 1025, "10.25"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseMoney(tc.decimal, tc.currency, tc.indicator)
			if err != nil {
				t.Fatalf("ParseMoney(%q, %q, %q) unexpected error: %v", tc.decimal, tc.currency, tc.indicator, err)
			}
			if got.Amount() != tc.wantMinor {
				t.Errorf("Amount() = %d, want %d", got.Amount(), tc.wantMinor)
			}
			if got.DecimalString() != tc.wantDecimal {
				t.Errorf("DecimalString() = %q, want %q", got.DecimalString(), tc.wantDecimal)
			}
			if got.Currency() != tc.currency {
				t.Errorf("Currency() = %q, want %q", got.Currency(), tc.currency)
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
		{"lowercase_currency", "10.00", "eur", Credit},
		{"scientific_notation", "1e5", "EUR", Credit},
		{"nan_string", "NaN", "EUR", Credit},
		{"multiple_dots", "1.2.3", "EUR", Credit},
		{"trailing_dot", "10.", "EUR", Credit},
		{"alpha_chars", "10.ab", "EUR", Credit},
		{"overflow_positive", "99999999999999999999.99", "EUR", Credit},
		{"overflow_negative", "99999999999999999999.99", "EUR", Debit},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseMoney(tc.decimal, tc.currency, tc.indicator)
			if !errors.Is(err, ErrInvalidAmount) {
				t.Fatalf("ParseMoney(%q, %q) error = %v, want ErrInvalidAmount", tc.decimal, tc.currency, err)
			}
		})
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
