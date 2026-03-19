package money

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// Zero is a convenience constant for zero money.
var Zero = decimal.NewFromInt(0)

// NewFromString parses a decimal string into a decimal.Decimal.
// Returns an error if the string is not a valid decimal number.
func NewFromString(s string) (decimal.Decimal, error) {
	return decimal.NewFromString(s)
}

// NewFromFloat creates a decimal.Decimal from a float64.
// This should ONLY be used for non-money values like interest rates.
// For money, always use NewFromString.
func NewFromFloat(f float64) decimal.Decimal {
	return decimal.NewFromFloat(f)
}

// NewFromInt creates a decimal.Decimal from an int64.
func NewFromInt(i int64) decimal.Decimal {
	return decimal.NewFromInt(i)
}

// RoundToCents rounds a decimal to 2 decimal places using banker's rounding.
func RoundToCents(d decimal.Decimal) decimal.Decimal {
	return d.Round(2)
}

// FormatUSD formats a decimal as a USD string (e.g., "$1,234.56").
func FormatUSD(d decimal.Decimal) string {
	rounded := RoundToCents(d)
	sign := ""
	if rounded.IsNegative() {
		sign = "-"
		rounded = rounded.Abs()
	}

	intPart := rounded.IntPart()
	// Get fractional part by subtracting integer part
	fracPart := rounded.Sub(decimal.NewFromInt(intPart))
	cents := fracPart.Mul(decimal.NewFromInt(100)).IntPart()

	// Format with commas
	intStr := fmt.Sprintf("%d", intPart)
	if len(intStr) > 3 {
		var parts []string
		for i := len(intStr); i > 0; i -= 3 {
			start := i - 3
			if start < 0 {
				start = 0
			}
			parts = append([]string{intStr[start:i]}, parts...)
		}
		intStr = strings.Join(parts, ",")
	}

	return fmt.Sprintf("%s$%s.%02d", sign, intStr, cents)
}

// Add adds two decimals.
func Add(a, b decimal.Decimal) decimal.Decimal {
	return a.Add(b)
}

// Sub subtracts b from a.
func Sub(a, b decimal.Decimal) decimal.Decimal {
	return a.Sub(b)
}

// Mul multiplies two decimals.
func Mul(a, b decimal.Decimal) decimal.Decimal {
	return a.Mul(b)
}

// Div divides a by b. Panics if b is zero.
func Div(a, b decimal.Decimal) decimal.Decimal {
	return a.Div(b)
}

// IsPositive returns true if d > 0.
func IsPositive(d decimal.Decimal) bool {
	return d.IsPositive()
}

// IsZero returns true if d == 0.
func IsZero(d decimal.Decimal) bool {
	return d.IsZero()
}

// Equal returns true if a == b.
func Equal(a, b decimal.Decimal) bool {
	return a.Equal(b)
}

// GreaterThan returns true if a > b.
func GreaterThan(a, b decimal.Decimal) bool {
	return a.GreaterThan(b)
}

// LessThan returns true if a < b.
func LessThan(a, b decimal.Decimal) bool {
	return a.LessThan(b)
}

// ToString converts a decimal to a string representation.
func ToString(d decimal.Decimal) string {
	return d.StringFixed(2)
}

// SplitEvenly splits an amount into n parts, distributing remainder cents to the last part.
// Returns a slice of n decimals that sum exactly to the original amount.
func SplitEvenly(total decimal.Decimal, n int) []decimal.Decimal {
	if n <= 0 {
		return nil
	}

	nDec := decimal.NewFromInt(int64(n))
	basePayment := RoundToCents(total.Div(nDec))
	payments := make([]decimal.Decimal, n)

	runningTotal := Zero
	for i := 0; i < n-1; i++ {
		payments[i] = basePayment
		runningTotal = runningTotal.Add(basePayment)
	}

	// Last payment gets the remainder to ensure exact sum
	payments[n-1] = total.Sub(runningTotal)

	return payments
}
