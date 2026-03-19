package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"github.com/pratushMukherjee/paycalc/pkg/money"
	"github.com/shopspring/decimal"
)

// PaymentService handles payment processing logic.
type PaymentService struct {
	store store.Store
}

// NewPaymentService creates a new PaymentService.
func NewPaymentService(s store.Store) *PaymentService {
	return &PaymentService{store: s}
}

// ProcessPayment processes a single installment payment.
// Rules:
//   - Payment must be for a valid loan owned by the user.
//   - Payment must be in "pending" or "late" status.
//   - Payments must be made in order (cannot skip installments).
//   - If past due date, payment is marked as "late" instead of "completed".
//   - If all installments are paid, the loan status is updated to "paid_off".
func (ps *PaymentService) ProcessPayment(loanID string, paymentID string, userID string) (*models.Payment, error) {
	// Get the loan
	loan, err := ps.store.GetLoanByID(loanID)
	if err != nil {
		return nil, err
	}
	if loan == nil {
		return nil, errors.New("loan not found")
	}
	if loan.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	if loan.Status != "active" {
		return nil, errors.New("loan is not active")
	}

	// Get the payment
	payment, err := ps.store.GetPaymentByID(paymentID)
	if err != nil {
		return nil, err
	}
	if payment == nil {
		return nil, errors.New("payment not found")
	}
	if payment.LoanID != loanID {
		return nil, errors.New("payment does not belong to this loan")
	}
	if payment.Status != "pending" && payment.Status != "late" {
		return nil, errors.New("payment has already been processed")
	}

	// Enforce sequential payment order
	allPayments, err := ps.store.GetPaymentsByLoanID(loanID)
	if err != nil {
		return nil, err
	}

	for _, p := range allPayments {
		if p.InstallmentNumber < payment.InstallmentNumber {
			if p.Status != "completed" && p.Status != "late" {
				return nil, fmt.Errorf("payments must be made in order: installment %d is not yet paid", p.InstallmentNumber)
			}
		}
	}

	// Determine status: if past due, mark as late
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)
	dueDate, err := parseDueDate(payment.DueDate)
	if err != nil {
		return nil, err
	}

	newStatus := "completed"
	if now.After(dueDate.AddDate(0, 0, 1)) {
		newStatus = "late"
	}

	if err := ps.store.UpdatePaymentStatus(paymentID, newStatus, &nowStr); err != nil {
		return nil, err
	}

	payment.Status = newStatus
	payment.PaidAt = &now

	// Check if all payments are now paid (completed or late)
	allPaid := true
	for _, p := range allPayments {
		if p.ID == paymentID {
			continue // this one was just paid
		}
		if p.Status != "completed" && p.Status != "late" {
			allPaid = false
			break
		}
	}

	if allPaid {
		if err := ps.store.UpdateLoanStatus(loanID, "paid_off"); err != nil {
			return nil, err
		}
	}

	return payment, nil
}

// ProcessPaymentByInstallment processes a payment by installment number.
func (ps *PaymentService) ProcessPaymentByInstallment(loanID string, installmentNumber int, userID string) (*models.Payment, error) {
	payments, err := ps.store.GetPaymentsByLoanID(loanID)
	if err != nil {
		return nil, err
	}

	for _, p := range payments {
		if p.InstallmentNumber == installmentNumber {
			return ps.ProcessPayment(loanID, p.ID, userID)
		}
	}

	return nil, errors.New("installment not found")
}

// CheckAndUpdateLatePayments scans for payments past their due date and marks them as late.
func (ps *PaymentService) CheckAndUpdateLatePayments(loanID string) error {
	payments, err := ps.store.GetPaymentsByLoanID(loanID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	for _, p := range payments {
		if p.Status != "pending" {
			continue
		}
		dueDate, err := parseDueDate(p.DueDate)
		if err != nil {
			continue
		}
		if now.After(dueDate.AddDate(0, 0, 1)) {
			if err := ps.store.UpdatePaymentStatus(p.ID, "late", nil); err != nil {
				return err
			}
		}
	}

	return nil
}

// parseDueDate tries multiple date formats to handle SQLite driver variations.
func parseDueDate(s string) (time.Time, error) {
	// Try the standard date-only format first
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	// SQLite's modernc driver may return dates with time suffix
	if t, err := time.Parse("2006-01-02T15:04:05Z", s); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	// Try with just the first 10 characters (the date portion)
	if len(s) >= 10 {
		if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unable to parse date: %s", s)
}

// GetLoanTotalPaid returns the total amount paid on a loan.
func GetLoanTotalPaid(payments []models.Payment) decimal.Decimal {
	total := money.Zero
	for _, p := range payments {
		if p.Status == "completed" || p.Status == "late" {
			amt, _ := decimal.NewFromString(p.AmountDue)
			total = total.Add(amt)
		}
	}
	return total
}
