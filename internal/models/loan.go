package models

import "time"

// Loan represents a BNPL loan in the system.
type Loan struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	MerchantName       string    `json:"merchant_name"`
	PrincipalAmount    string    `json:"principal_amount"`
	AnnualInterestRate string    `json:"annual_interest_rate"`
	TermMonths         int       `json:"term_months"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// LoanWithPayments is a loan including its full payment schedule.
type LoanWithPayments struct {
	Loan     Loan      `json:"loan"`
	Payments []Payment `json:"payments"`
}

// CreateLoanRequest is the payload for creating a new loan.
type CreateLoanRequest struct {
	MerchantName       string `json:"merchant_name"`
	PrincipalAmount    string `json:"principal_amount"`
	AnnualInterestRate string `json:"annual_interest_rate"`
	TermMonths         int    `json:"term_months"`
}

// LoanSummary provides a high-level overview of a loan's status.
type LoanSummary struct {
	LoanID         string `json:"loan_id"`
	MerchantName   string `json:"merchant_name"`
	Principal      string `json:"principal"`
	TotalDue       string `json:"total_due"`
	TotalPaid      string `json:"total_paid"`
	TotalRemaining string `json:"total_remaining"`
	NextDueDate    string `json:"next_due_date,omitempty"`
	NextDueAmount  string `json:"next_due_amount,omitempty"`
	Status         string `json:"status"`
}
