package services

import (
	"testing"
	"time"

	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestStore(t *testing.T) store.Store {
	t.Helper()
	s, err := store.NewSQLiteStore(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })

	// Create a test user
	user := &models.User{
		ID:           "test-user-001",
		Email:        "test@example.com",
		Name:         "Test User",
		PasswordHash: "hashed",
		CreatedAt:    time.Now().UTC(),
	}
	require.NoError(t, s.CreateUser(user))
	return s
}

func TestCreateLoan(t *testing.T) {
	s := setupTestStore(t)
	ls := NewLoanService(s)

	req := models.CreateLoanRequest{
		MerchantName:       "Amazon",
		PrincipalAmount:    "1200.00",
		AnnualInterestRate: "0.00",
		TermMonths:         6,
	}

	result, err := ls.CreateLoan("test-user-001", req)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "Amazon", result.Loan.MerchantName)
	assert.Equal(t, "1200.00", result.Loan.PrincipalAmount)
	assert.Equal(t, "0.00", result.Loan.AnnualInterestRate)
	assert.Equal(t, 6, result.Loan.TermMonths)
	assert.Equal(t, "active", result.Loan.Status)
	assert.Len(t, result.Payments, 6)

	// Each payment should be $200
	for _, p := range result.Payments {
		assert.Equal(t, "200.00", p.AmountDue)
	}
}

func TestListLoans(t *testing.T) {
	s := setupTestStore(t)
	ls := NewLoanService(s)

	// Create two loans
	_, err := ls.CreateLoan("test-user-001", models.CreateLoanRequest{
		MerchantName:       "Amazon",
		PrincipalAmount:    "600.00",
		AnnualInterestRate: "0.00",
		TermMonths:         3,
	})
	require.NoError(t, err)

	_, err = ls.CreateLoan("test-user-001", models.CreateLoanRequest{
		MerchantName:       "Best Buy",
		PrincipalAmount:    "1200.00",
		AnnualInterestRate: "0.00",
		TermMonths:         6,
	})
	require.NoError(t, err)

	loans, err := ls.ListLoans("test-user-001")
	require.NoError(t, err)
	assert.Len(t, loans, 2)
}

func TestGetLoan(t *testing.T) {
	s := setupTestStore(t)
	ls := NewLoanService(s)

	created, err := ls.CreateLoan("test-user-001", models.CreateLoanRequest{
		MerchantName:       "Target",
		PrincipalAmount:    "300.00",
		AnnualInterestRate: "0.00",
		TermMonths:         3,
	})
	require.NoError(t, err)

	result, err := ls.GetLoan(created.Loan.ID, "test-user-001")
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, created.Loan.ID, result.Loan.ID)
	assert.Equal(t, "Target", result.Loan.MerchantName)
	assert.Len(t, result.Payments, 3)

	// Test unauthorized access
	_, err = ls.GetLoan(created.Loan.ID, "other-user")
	assert.Error(t, err)
	assert.Equal(t, "unauthorized", err.Error())

	// Test not found
	_, err = ls.GetLoan("nonexistent", "test-user-001")
	assert.Error(t, err)
	assert.Equal(t, "loan not found", err.Error())
}
