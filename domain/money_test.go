package domain_test

import (
	"testing"

	"voca/domain"
)

func TestValidateCurrency(t *testing.T) {
	tests := []struct {
		name     string
		currency string
		want     bool
	}{
		{"valid USD", "USD", true},
		{"valid EUR", "EUR", true},
		{"valid IDR", "IDR", true},
		{"lowercase", "usd", true},
		{"too short", "US", false},
		{"too long", "USDD", false},
		{"numbers", "US1", false},
		{"empty", "", false},
		{"lowercase eur", "eur", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.ValidateCurrency(tt.currency)
			if got != tt.want {
				t.Errorf("ValidateCurrency(%q) = %v, want %v", tt.currency, got, tt.want)
			}
		})
	}
}

func TestNormalizeCurrency(t *testing.T) {
	tests := []struct {
		name     string
		currency string
		want     string
		wantErr  bool
	}{
		{"valid USD", "USD", "USD", false},
		{"lowercase", "usd", "USD", false},
		{"with spaces", " eur ", "EUR", false},
		{"invalid", "XY", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.NormalizeCurrency(tt.currency)
			if (err != nil) != tt.wantErr {
				t.Errorf("NormalizeCurrency(%q) error = %v, wantErr %v", tt.currency, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("NormalizeCurrency(%q) = %q, want %q", tt.currency, got, tt.want)
			}
		})
	}
}

func TestValidateAmount(t *testing.T) {
	tests := []struct {
		name    string
		amount  domain.Decimal
		wantErr bool
	}{
		{"positive", domain.NewDecimal(100.50), false},
		{"one cent", domain.NewDecimal(0.01), false},
		{"zero", domain.ZeroDecimal(), true},
		{"negative", domain.NewDecimal(-10.00), true},
		{"below min unit", domain.NewDecimal(0.001), true},
		{"large amount", domain.NewDecimal(1000000000.00), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.ValidateAmount(tt.amount)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAmount(%v) error = %v, wantErr %v", tt.amount, err, tt.wantErr)
			}
		})
	}
}

func TestRoundAmount(t *testing.T) {
	tests := []struct {
		name   string
		input  domain.Decimal
		expect domain.Decimal
	}{
		{"no rounding needed", domain.NewDecimal(100.50), domain.NewDecimal(100.50)},
		{"round down", domain.NewDecimal(12.344), domain.NewDecimal(12.34)},
		{"round up", domain.NewDecimal(12.345), domain.NewDecimal(12.35)},
		{"round up banker", domain.NewDecimal(12.346), domain.NewDecimal(12.35)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.RoundAmount(tt.input)
			if !got.Equal(tt.expect.Decimal) {
				t.Errorf("RoundAmount(%v) = %v, want %v", tt.input, got, tt.expect)
			}
		})
	}
}
