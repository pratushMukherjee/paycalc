package services

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/pratushMukherjee/paycalc/pkg/money"
	"github.com/shopspring/decimal"
)

// GenerateID creates a unique hex ID.
func GenerateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// GenerateSchedule produces the amortization schedule (list of Payment records)
// for a loan. Supports both 0% APR and simple interest modes.
//
// For 0% APR: principal is split evenly; remainder cents go to last payment.
// For simple interest: total_interest = principal * rate * (term/12).
//   Monthly payment = (principal + total_interest) / term_months.
//   Each installment's interest portion = total_interest / term_months (with remainder on last).
//   Each installment's principal portion = payment - interest portion.
func GenerateSchedule(loanID string, principal decimal.Decimal, annualRate decimal.Decimal, termMonths int, startDate time.Time) []models.Payment {
	if annualRate.IsZero() {
		return generateZeroAPRSchedule(loanID, principal, termMonths, startDate)
	}
	return generateSimpleInterestSchedule(loanID, principal, annualRate, termMonths, startDate)
}

func generateZeroAPRSchedule(loanID string, principal decimal.Decimal, termMonths int, startDate time.Time) []models.Payment {
	payments := make([]models.Payment, termMonths)
	splits := money.SplitEvenly(principal, termMonths)

	for i := 0; i < termMonths; i++ {
		dueDate := startDate.AddDate(0, i+1, 0)
		payments[i] = models.Payment{
			ID:                GenerateID(),
			LoanID:            loanID,
			InstallmentNumber: i + 1,
			AmountDue:         money.ToString(splits[i]),
			PrincipalPortion:  money.ToString(splits[i]),
			InterestPortion:   money.ToString(money.Zero),
			DueDate:           dueDate.Format("2006-01-02"),
			Status:            "pending",
			CreatedAt:         time.Now().UTC(),
		}
	}

	return payments
}

func generateSimpleInterestSchedule(loanID string, principal decimal.Decimal, annualRate decimal.Decimal, termMonths int, startDate time.Time) []models.Payment {
	payments := make([]models.Payment, termMonths)
	termDec := decimal.NewFromInt(int64(termMonths))
	twelve := decimal.NewFromInt(12)

	// Simple interest: I = P * r * (t/12)
	totalInterest := money.RoundToCents(principal.Mul(annualRate.Div(decimal.NewFromInt(100))).Mul(termDec.Div(twelve)))

	// Total amount owed
	totalAmount := principal.Add(totalInterest)

	// Split total amount evenly across payments
	totalSplits := money.SplitEvenly(totalAmount, termMonths)

	// Split interest evenly across payments
	interestSplits := money.SplitEvenly(totalInterest, termMonths)

	for i := 0; i < termMonths; i++ {
		dueDate := startDate.AddDate(0, i+1, 0)
		principalPortion := totalSplits[i].Sub(interestSplits[i])

		payments[i] = models.Payment{
			ID:                GenerateID(),
			LoanID:            loanID,
			InstallmentNumber: i + 1,
			AmountDue:         money.ToString(totalSplits[i]),
			PrincipalPortion:  money.ToString(principalPortion),
			InterestPortion:   money.ToString(interestSplits[i]),
			DueDate:           dueDate.Format("2006-01-02"),
			Status:            "pending",
			CreatedAt:         time.Now().UTC(),
		}
	}

	return payments
}

// BuildAmortizationSchedule constructs an AmortizationSchedule model from a loan and its payments.
func BuildAmortizationSchedule(loan *models.Loan, payments []models.Payment) (*models.AmortizationSchedule, error) {
	principal, err := money.NewFromString(loan.PrincipalAmount)
	if err != nil {
		return nil, err
	}

	entries := make([]models.AmortizationEntry, len(payments))
	totalPayment := money.Zero
	totalInterest := money.Zero
	remaining := principal

	// Calculate total interest for the loan
	rate, err := money.NewFromString(loan.AnnualInterestRate)
	if err != nil {
		return nil, err
	}
	if !rate.IsZero() {
		termDec := decimal.NewFromInt(int64(loan.TermMonths))
		twelve := decimal.NewFromInt(12)
		loanTotalInterest := money.RoundToCents(principal.Mul(rate.Div(decimal.NewFromInt(100))).Mul(termDec.Div(twelve)))
		remaining = principal.Add(loanTotalInterest)
	}

	for i, p := range payments {
		amt, _ := money.NewFromString(p.AmountDue)
		princ, _ := money.NewFromString(p.PrincipalPortion)
		inter, _ := money.NewFromString(p.InterestPortion)

		totalPayment = totalPayment.Add(amt)
		totalInterest = totalInterest.Add(inter)
		remaining = remaining.Sub(amt)

		_ = princ // used only for display

		entries[i] = models.AmortizationEntry{
			InstallmentNumber: p.InstallmentNumber,
			DueDate:           p.DueDate,
			PaymentAmount:     money.ToString(amt),
			PrincipalPortion:  money.ToString(princ),
			InterestPortion:   money.ToString(inter),
			RemainingBalance:  money.ToString(remaining),
			Status:            p.Status,
		}
	}

	return &models.AmortizationSchedule{
		LoanID:        loan.ID,
		MerchantName:  loan.MerchantName,
		Principal:     loan.PrincipalAmount,
		APR:           loan.AnnualInterestRate,
		TermMonths:    loan.TermMonths,
		Entries:       entries,
		TotalPayment:  money.ToString(totalPayment),
		TotalInterest: money.ToString(totalInterest),
	}, nil
}
