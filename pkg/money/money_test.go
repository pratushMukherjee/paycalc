package money

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecimalArithmetic(t *testing.T) {
	// Test that decimal avoids floating-point errors
	// Classic example: 0.1 + 0.2 should equal 0.3 exactly
	a, err := NewFromString("0.10")
	require.NoError(t, err)
	b, err := NewFromString("0.20")
	require.NoError(t, err)

	sum := Add(a, b)
	expected, _ := NewFromString("0.30")
	assert.True(t, Equal(sum, expected), "0.10 + 0.20 should equal 0.30, got %s", sum.String())

	// Test money multiplication
	price, _ := NewFromString("19.99")
	quantity := NewFromInt(3)
	total := Mul(price, quantity)
	expectedTotal, _ := NewFromString("59.97")
	assert.True(t, Equal(total, expectedTotal), "19.99 * 3 should be 59.97, got %s", total.String())

	// Test division and rounding
	amount, _ := NewFromString("100.00")
	parts := NewFromInt(3)
	divided := Div(amount, parts)
	rounded := RoundToCents(divided)
	expectedDiv, _ := NewFromString("33.33")
	assert.True(t, Equal(rounded, expectedDiv), "100 / 3 rounded should be 33.33, got %s", rounded.String())
}

func TestFormatUSD(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"0.00", "$0.00"},
		{"1.00", "$1.00"},
		{"99.99", "$99.99"},
		{"100.00", "$100.00"},
		{"1000.00", "$1,000.00"},
		{"1234.56", "$1,234.56"},
		{"12345.67", "$12,345.67"},
		{"1000000.00", "$1,000,000.00"},
		{"0.01", "$0.01"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			d, err := NewFromString(tt.input)
			require.NoError(t, err)
			result := FormatUSD(d)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSplitEvenly(t *testing.T) {
	// Even split
	amount, _ := NewFromString("900.00")
	parts := SplitEvenly(amount, 3)
	require.Len(t, parts, 3)
	for _, p := range parts {
		expected, _ := NewFromString("300.00")
		assert.True(t, p.Equal(expected))
	}

	// Uneven split with remainder
	amount2, _ := NewFromString("100.00")
	parts2 := SplitEvenly(amount2, 3)
	require.Len(t, parts2, 3)

	total := decimal.Zero
	for _, p := range parts2 {
		total = total.Add(p)
	}
	assert.True(t, total.Equal(amount2), "sum of parts should equal original amount")

	// The last part should absorb the remainder
	expectedBase, _ := NewFromString("33.33")
	expectedLast, _ := NewFromString("33.34")
	assert.True(t, parts2[0].Equal(expectedBase))
	assert.True(t, parts2[1].Equal(expectedBase))
	assert.True(t, parts2[2].Equal(expectedLast))
}

func TestToString(t *testing.T) {
	d, _ := NewFromString("123.456")
	result := ToString(d)
	assert.Equal(t, "123.46", result, "ToString should round to 2 decimal places")

	d2, _ := NewFromString("100")
	result2 := ToString(d2)
	assert.Equal(t, "100.00", result2, "ToString should always show 2 decimal places")
}
