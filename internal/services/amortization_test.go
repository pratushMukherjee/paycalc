package services

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestZeroAPRSchedule3Months(t *testing.T) {
	principal := decimal.NewFromInt(900)
	rate := decimal.NewFromInt(0)
	startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	payments := GenerateSchedule("loan-001", principal, rate, 3, startDate)

	require.Len(t, payments, 3)

	// Each payment should be $300.00
	for i, p := range payments {
		assert.Equal(t, "300.00", p.AmountDue, "installment %d amount", i+1)
		assert.Equal(t, "300.00", p.PrincipalPortion, "installment %d principal", i+1)
		assert.Equal(t, "0.00", p.InterestPortion, "installment %d interest", i+1)
		assert.Equal(t, i+1, p.InstallmentNumber)
		assert.Equal(t, "pending", p.Status)
	}

	// Verify total equals principal
	total := decimal.Zero
	for _, p := range payments {
		amt, _ := decimal.NewFromString(p.AmountDue)
		total = total.Add(amt)
	}
	assert.True(t, total.Equal(principal), "total payments should equal principal")
}

func TestZeroAPRSchedule6Months(t *testing.T) {
	principal := decimal.NewFromInt(1200)
	rate := decimal.NewFromInt(0)
	startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	payments := GenerateSchedule("loan-002", principal, rate, 6, startDate)

	require.Len(t, payments, 6)

	for _, p := range payments {
		assert.Equal(t, "200.00", p.AmountDue)
		assert.Equal(t, "0.00", p.InterestPortion)
	}

	// Check due dates are monthly
	assert.Equal(t, "2025-02-01", payments[0].DueDate)
	assert.Equal(t, "2025-07-01", payments[5].DueDate)
}

func TestZeroAPRSchedule12Months(t *testing.T) {
	principal, _ := decimal.NewFromString("1000.00")
	rate := decimal.NewFromInt(0)
	startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	payments := GenerateSchedule("loan-003", principal, rate, 12, startDate)

	require.Len(t, payments, 12)

	// $1000 / 12 = $83.33 * 11 = $916.63, last = $83.37
	for i := 0; i < 11; i++ {
		assert.Equal(t, "83.33", payments[i].AmountDue, "installment %d", i+1)
	}
	assert.Equal(t, "83.37", payments[11].AmountDue, "last installment should get remainder")

	// Verify total equals principal
	total := decimal.Zero
	for _, p := range payments {
		amt, _ := decimal.NewFromString(p.AmountDue)
		total = total.Add(amt)
	}
	assert.True(t, total.Equal(principal), "total payments ($%s) should equal principal ($%s)", total.StringFixed(2), principal.StringFixed(2))
}

func TestSimpleInterestSchedule(t *testing.T) {
	principal := decimal.NewFromInt(5000)
	rate := decimal.NewFromInt(10) // 10% APR
	startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	payments := GenerateSchedule("loan-004", principal, rate, 12, startDate)

	require.Len(t, payments, 12)

	// Simple interest: I = 5000 * 0.10 * (12/12) = $500
	// Total = $5500, monthly = $458.33 * 11 = $5041.63, last = $458.37
	totalAmount := decimal.Zero
	totalInterest := decimal.Zero
	totalPrincipal := decimal.Zero

	for _, p := range payments {
		amt, _ := decimal.NewFromString(p.AmountDue)
		inter, _ := decimal.NewFromString(p.InterestPortion)
		princ, _ := decimal.NewFromString(p.PrincipalPortion)
		totalAmount = totalAmount.Add(amt)
		totalInterest = totalInterest.Add(inter)
		totalPrincipal = totalPrincipal.Add(princ)
	}

	expectedTotal, _ := decimal.NewFromString("5500.00")
	expectedInterest, _ := decimal.NewFromString("500.00")

	assert.True(t, totalAmount.Equal(expectedTotal), "total amount should be $5500.00, got $%s", totalAmount.StringFixed(2))
	assert.True(t, totalInterest.Equal(expectedInterest), "total interest should be $500.00, got $%s", totalInterest.StringFixed(2))
	assert.True(t, totalPrincipal.Equal(principal), "total principal should be $5000.00, got $%s", totalPrincipal.StringFixed(2))

	// Every payment should have some interest
	for i, p := range payments {
		inter, _ := decimal.NewFromString(p.InterestPortion)
		assert.True(t, inter.IsPositive(), "installment %d should have positive interest", i+1)
	}
}

func TestRemainderCentHandling(t *testing.T) {
	// $100 / 3 = $33.33 * 2 = $66.66, last = $33.34
	principal, _ := decimal.NewFromString("100.00")
	rate := decimal.NewFromInt(0)
	startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	payments := GenerateSchedule("loan-005", principal, rate, 3, startDate)

	require.Len(t, payments, 3)

	assert.Equal(t, "33.33", payments[0].AmountDue)
	assert.Equal(t, "33.33", payments[1].AmountDue)
	assert.Equal(t, "33.34", payments[2].AmountDue, "last payment should absorb remainder cent")

	total := decimal.Zero
	for _, p := range payments {
		amt, _ := decimal.NewFromString(p.AmountDue)
		total = total.Add(amt)
	}
	assert.True(t, total.Equal(principal), "total must exactly equal principal")
}
