package services

import (
	"testing"

	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessPayment(t *testing.T) {
	s := setupTestStore(t)
	ls := NewLoanService(s)
	ps := NewPaymentService(s)

	// Create a loan
	created, err := ls.CreateLoan("test-user-001", models.CreateLoanRequest{
		MerchantName:       "Amazon",
		PrincipalAmount:    "900.00",
		AnnualInterestRate: "0.00",
		TermMonths:         3,
	})
	require.NoError(t, err)

	// Pay the first installment
	payment, err := ps.ProcessPayment(created.Loan.ID, created.Payments[0].ID, "test-user-001")
	require.NoError(t, err)
	require.NotNil(t, payment)

	assert.Equal(t, "completed", payment.Status)
	assert.Equal(t, 1, payment.InstallmentNumber)
	assert.NotNil(t, payment.PaidAt)
}

func TestLatePayment(t *testing.T) {
	s := setupTestStore(t)
	ls := NewLoanService(s)
	ps := NewPaymentService(s)

	// Create a loan
	created, err := ls.CreateLoan("test-user-001", models.CreateLoanRequest{
		MerchantName:       "Amazon",
		PrincipalAmount:    "300.00",
		AnnualInterestRate: "0.00",
		TermMonths:         3,
	})
	require.NoError(t, err)

	// Set the first payment's due date to the past using the store interface method
	err = s.UpdatePaymentDueDate(created.Payments[0].ID, "2020-01-01")
	require.NoError(t, err)

	// Process the payment -- should be marked as late since due date is in the past
	payment, err := ps.ProcessPayment(created.Loan.ID, created.Payments[0].ID, "test-user-001")
	require.NoError(t, err)
	assert.Equal(t, "late", payment.Status, "payment past due date should be marked late")
}

func TestOutOfOrderPaymentRejection(t *testing.T) {
	s := setupTestStore(t)
	ls := NewLoanService(s)
	ps := NewPaymentService(s)

	// Create a loan with 3 installments
	created, err := ls.CreateLoan("test-user-001", models.CreateLoanRequest{
		MerchantName:       "Amazon",
		PrincipalAmount:    "900.00",
		AnnualInterestRate: "0.00",
		TermMonths:         3,
	})
	require.NoError(t, err)
	require.Len(t, created.Payments, 3)

	// Try to pay installment 2 before installment 1
	_, err = ps.ProcessPayment(created.Loan.ID, created.Payments[1].ID, "test-user-001")
	assert.Error(t, err, "should reject out-of-order payment")
	assert.Contains(t, err.Error(), "payments must be made in order")

	// Try to pay installment 3 before 1 and 2
	_, err = ps.ProcessPayment(created.Loan.ID, created.Payments[2].ID, "test-user-001")
	assert.Error(t, err, "should reject out-of-order payment")

	// Pay in correct order: 1, then 2
	_, err = ps.ProcessPayment(created.Loan.ID, created.Payments[0].ID, "test-user-001")
	require.NoError(t, err)

	_, err = ps.ProcessPayment(created.Loan.ID, created.Payments[1].ID, "test-user-001")
	require.NoError(t, err)

	// Now installment 3 should work
	payment, err := ps.ProcessPayment(created.Loan.ID, created.Payments[2].ID, "test-user-001")
	require.NoError(t, err)
	assert.Equal(t, "completed", payment.Status)
}
