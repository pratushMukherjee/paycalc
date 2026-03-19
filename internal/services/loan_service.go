package services

import (
	"errors"
	"time"

	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"github.com/pratushMukherjee/paycalc/pkg/money"
	"github.com/shopspring/decimal"
)

// LoanService handles loan business logic.
type LoanService struct {
	store store.Store
}

// NewLoanService creates a new LoanService.
func NewLoanService(s store.Store) *LoanService {
	return &LoanService{store: s}
}

// CreateLoan validates input, creates a loan, and generates its amortization schedule.
func (ls *LoanService) CreateLoan(userID string, req models.CreateLoanRequest) (*models.LoanWithPayments, error) {
	// Validate principal
	principal, err := money.NewFromString(req.PrincipalAmount)
	if err != nil {
		return nil, errors.New("invalid principal amount")
	}
	if !money.IsPositive(principal) {
		return nil, errors.New("principal amount must be positive")
	}

	// Validate interest rate
	rate, err := money.NewFromString(req.AnnualInterestRate)
	if err != nil {
		return nil, errors.New("invalid annual interest rate")
	}
	if money.LessThan(rate, money.Zero) {
		return nil, errors.New("annual interest rate cannot be negative")
	}

	// Validate term
	if req.TermMonths != 3 && req.TermMonths != 6 && req.TermMonths != 12 {
		return nil, errors.New("term must be 3, 6, or 12 months")
	}

	// Validate merchant name
	if req.MerchantName == "" {
		return nil, errors.New("merchant name is required")
	}

	now := time.Now().UTC()
	loanID := GenerateID()

	loan := &models.Loan{
		ID:                 loanID,
		UserID:             userID,
		MerchantName:       req.MerchantName,
		PrincipalAmount:    money.ToString(principal),
		AnnualInterestRate: money.ToString(rate),
		TermMonths:         req.TermMonths,
		Status:             "active",
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := ls.store.CreateLoan(loan); err != nil {
		return nil, err
	}

	// Generate amortization schedule
	payments := GenerateSchedule(loanID, principal, rate, req.TermMonths, now)
	for i := range payments {
		if err := ls.store.CreatePayment(&payments[i]); err != nil {
			return nil, err
		}
	}

	return &models.LoanWithPayments{
		Loan:     *loan,
		Payments: payments,
	}, nil
}

// GetLoan retrieves a loan by ID with authorization check.
func (ls *LoanService) GetLoan(loanID string, userID string) (*models.LoanWithPayments, error) {
	loan, err := ls.store.GetLoanByID(loanID)
	if err != nil {
		return nil, err
	}
	if loan == nil {
		return nil, errors.New("loan not found")
	}
	if loan.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	payments, err := ls.store.GetPaymentsByLoanID(loanID)
	if err != nil {
		return nil, err
	}

	return &models.LoanWithPayments{
		Loan:     *loan,
		Payments: payments,
	}, nil
}

// ListLoans retrieves all loans for a user.
func (ls *LoanService) ListLoans(userID string) ([]models.Loan, error) {
	return ls.store.GetLoansByUserID(userID)
}

// GetSchedule returns the amortization schedule for a loan.
func (ls *LoanService) GetSchedule(loanID string, userID string) (*models.AmortizationSchedule, error) {
	loan, err := ls.store.GetLoanByID(loanID)
	if err != nil {
		return nil, err
	}
	if loan == nil {
		return nil, errors.New("loan not found")
	}
	if loan.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	payments, err := ls.store.GetPaymentsByLoanID(loanID)
	if err != nil {
		return nil, err
	}

	return BuildAmortizationSchedule(loan, payments)
}

// GetSummary computes a summary for a loan.
func (ls *LoanService) GetSummary(loanID string, userID string) (*models.LoanSummary, error) {
	loan, err := ls.store.GetLoanByID(loanID)
	if err != nil {
		return nil, err
	}
	if loan == nil {
		return nil, errors.New("loan not found")
	}
	if loan.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	payments, err := ls.store.GetPaymentsByLoanID(loanID)
	if err != nil {
		return nil, err
	}

	totalDue := money.Zero
	totalPaid := money.Zero
	var nextDueDate string
	var nextDueAmount string
	foundNext := false

	for _, p := range payments {
		amt, _ := decimal.NewFromString(p.AmountDue)
		totalDue = totalDue.Add(amt)

		if p.Status == "completed" {
			totalPaid = totalPaid.Add(amt)
		}

		if !foundNext && (p.Status == "pending" || p.Status == "late") {
			nextDueDate = p.DueDate
			nextDueAmount = p.AmountDue
			foundNext = true
		}
	}

	totalRemaining := totalDue.Sub(totalPaid)

	return &models.LoanSummary{
		LoanID:         loan.ID,
		MerchantName:   loan.MerchantName,
		Principal:      loan.PrincipalAmount,
		TotalDue:       money.ToString(totalDue),
		TotalPaid:      money.ToString(totalPaid),
		TotalRemaining: money.ToString(totalRemaining),
		NextDueDate:    nextDueDate,
		NextDueAmount:  nextDueAmount,
		Status:         loan.Status,
	}, nil
}
