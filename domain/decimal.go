package domain

import (
	"database/sql/driver"
	"fmt"

	"github.com/shopspring/decimal"
)

type Decimal struct {
	decimal.Decimal
}

func NewDecimal(value float64) Decimal {
	return Decimal{Decimal: decimal.NewFromFloat(value)}
}

func NewDecimalFromString(value string) (Decimal, error) {
	d, err := decimal.NewFromString(value)
	if err != nil {
		return Decimal{}, err
	}
	return Decimal{Decimal: d}, nil
}

func ZeroDecimal() Decimal {
	return Decimal{Decimal: decimal.Zero}
}

func (d *Decimal) Scan(value interface{}) error {
	if value == nil {
		d.Decimal = decimal.Zero
		return nil
	}
	switch v := value.(type) {
	case []byte:
		return d.Decimal.UnmarshalText(v)
	case string:
		return d.Decimal.UnmarshalText([]byte(v))
	case int64:
		d.Decimal = decimal.NewFromInt(v)
		return nil
	case float64:
		d.Decimal = decimal.NewFromFloat(v)
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into Decimal", value)
	}
}

func (d Decimal) Value() (driver.Value, error) {
	return d.Decimal.String(), nil
}

func (Decimal) GormDataType() string {
	return "numeric(20,2)"
}
