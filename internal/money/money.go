// Package money holds the amount and currency types that every domain shares.
// An amount never travels without its currency, and amounts in different
// currencies are never added together.
package money

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Micro is an amount in millionths of a currency unit: 1.00 is 1_000_000, and
// one cent is 10_000. Tool prices are often a fraction of a cent.
type Micro int64

const microPerUnit = 1_000_000

// Currency is the currency an amount is in. Every currency check in the
// database allows these values.
type Currency string

const (
	USD Currency = "USD"
	EUR Currency = "EUR"
)

var (
	ErrInvalidAmount   = errors.New("invalid amount")
	ErrInvalidCurrency = errors.New("invalid currency")
)

// ParseCurrency checks a currency read from outside the program.
func ParseCurrency(s string) (Currency, error) {
	switch currency := Currency(s); currency {
	case USD, EUR:
		return currency, nil
	default:
		return "", fmt.Errorf("money: parse currency: %w: %q", ErrInvalidCurrency, s)
	}
}

var amountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

// ParseAmount reads an amount a person typed, such as "25" or "25.50".
// It refuses more than two decimals instead of rounding them.
func ParseAmount(s string) (Micro, error) {
	if !amountPattern.MatchString(s) {
		return 0, fmt.Errorf("money: parse amount: %w", ErrInvalidAmount)
	}

	whole, cents, _ := strings.Cut(s, ".")
	units, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || units >= math.MaxInt64/microPerUnit {
		return 0, fmt.Errorf("money: parse amount: %w", ErrInvalidAmount)
	}
	// "5" after the point means 50 cents. The pattern leaves only digits.
	hundredths, err := strconv.ParseInt((cents + "00")[:2], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("money: parse amount: %w", ErrInvalidAmount)
	}

	return Micro(units*microPerUnit + hundredths*microPerUnit/100), nil
}

// Decimal writes the exact amount with two to six decimals: "25.00", "0.000116".
func (m Micro) Decimal() string {
	sign, amount := "", uint64(m) //nolint:gosec // G115: a negative amount is negated below
	if m < 0 {
		sign, amount = "-", -amount
	}
	digits := fmt.Sprintf("%06d", amount%microPerUnit)
	decimals := digits[:2] + strings.TrimRight(digits[2:], "0")

	return fmt.Sprintf("%s%d.%s", sign, amount/microPerUnit, decimals)
}
