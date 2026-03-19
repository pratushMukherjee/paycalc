package models

import "time"

// Payment represents a single installment in a loan's payment schedule.
type Payment struct {
	ID                string     `json:"id"`
	LoanID            string     `json:"loan_id"`
	InstallmentNumber int        `json:"installment_number"`
	AmountDue         string     `json:"amount_due"`
	PrincipalPortion  string     `json:"principal_portion"`
	InterestPortion   string     `json:"interest_portion"`
	DueDate           string     `json:"due_date"`
	Status            string     `json:"status"`
	PaidAt            *time.Time `json:"paid_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

// AmortizationEntry is a single row in an amortization schedule display.
type AmortizationEntry struct {
	InstallmentNumber int    `json:"installment_number"`
	DueDate           string `json:"due_date"`
	PaymentAmount     string `json:"payment_amount"`
	PrincipalPortion  string `json:"principal_portion"`
	InterestPortion   string `json:"interest_portion"`
	RemainingBalance  string `json:"remaining_balance"`
	Status            string `json:"status"`
}

// AmortizationSchedule is the full schedule for a loan.
type AmortizationSchedule struct {
	LoanID       string              `json:"loan_id"`
	MerchantName string              `json:"merchant_name"`
	Principal    string              `json:"principal"`
	APR          string              `json:"apr"`
	TermMonths   int                 `json:"term_months"`
	Entries      []AmortizationEntry `json:"entries"`
	TotalPayment string              `json:"total_payment"`
	TotalInterest string             `json:"total_interest"`
}
