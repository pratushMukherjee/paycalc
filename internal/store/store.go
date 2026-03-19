package store

import (
	"github.com/pratushMukherjee/paycalc/internal/models"
)

// Store defines the interface for all data persistence operations.
type Store interface {
	// User operations
	CreateUser(user *models.User) error
	GetUserByEmail(email string) (*models.User, error)
	GetUserByID(id string) (*models.User, error)

	// Loan operations
	CreateLoan(loan *models.Loan) error
	GetLoanByID(id string) (*models.Loan, error)
	GetLoansByUserID(userID string) ([]models.Loan, error)
	UpdateLoanStatus(id string, status string) error

	// Payment operations
	CreatePayment(payment *models.Payment) error
	GetPaymentsByLoanID(loanID string) ([]models.Payment, error)
	GetPaymentByID(id string) (*models.Payment, error)
	UpdatePaymentStatus(id string, status string, paidAt *string) error
	UpdatePaymentDueDate(id string, dueDate string) error

	// Close closes the store connection.
	Close() error
}
