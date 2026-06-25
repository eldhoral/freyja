package domain

import (
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
)

var MinAmount = Decimal{Decimal: decimal.NewFromFloat(0.01)}

var ValidCurrencyRegex = regexp.MustCompile(`^[A-Z]{3}$`)

func ValidateCurrency(currency string) bool {
	return ValidCurrencyRegex.MatchString(strings.ToUpper(currency))
}

func NormalizeCurrency(currency string) (string, error) {
	upper := strings.ToUpper(strings.TrimSpace(currency))
	if !ValidateCurrency(upper) {
		return "", ErrInvalidCurrency
	}
	return upper, nil
}

func ValidateAmount(amount Decimal) error {
	if amount.LessThan(MinAmount.Decimal) {
		if amount.LessThanOrEqual(decimal.Zero) {
			return ErrInvalidAmount
		}
		return ErrAmountTooSmall
	}
	return nil
}

func RoundAmount(amount Decimal) Decimal {
	return Decimal{Decimal: amount.Round(2)}
}
