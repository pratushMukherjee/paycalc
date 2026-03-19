package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/pratushMukherjee/paycalc/internal/services"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	dbPath := "paycalc.db"
	if v := os.Getenv("DB_PATH"); v != "" {
		dbPath = v
	}

	sqliteStore, err := store.NewSQLiteStore(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer sqliteStore.Close()

	fmt.Println("Seeding database...")

	// Create users
	aliceHash, _ := bcrypt.GenerateFromPassword([]byte("alice123"), bcrypt.DefaultCost)
	bobHash, _ := bcrypt.GenerateFromPassword([]byte("bob123"), bcrypt.DefaultCost)

	alice := &models.User{
		ID:           "user-alice-001",
		Email:        "alice@example.com",
		Name:         "Alice Johnson",
		PasswordHash: string(aliceHash),
		CreatedAt:    time.Now().UTC(),
	}

	bob := &models.User{
		ID:           "user-bob-002",
		Email:        "bob@example.com",
		Name:         "Bob Smith",
		PasswordHash: string(bobHash),
		CreatedAt:    time.Now().UTC(),
	}

	for _, user := range []*models.User{alice, bob} {
		if err := sqliteStore.CreateUser(user); err != nil {
			fmt.Printf("  User %s may already exist: %v\n", user.Email, err)
		} else {
			fmt.Printf("  Created user: %s (%s)\n", user.Name, user.Email)
		}
	}

	// Create loans using the loan service
	loanService := services.NewLoanService(sqliteStore)

	// Loan 1: Alice, 0% APR, 3 months, $900 from Amazon
	loan1, err := loanService.CreateLoan(alice.ID, models.CreateLoanRequest{
		MerchantName:       "Amazon",
		PrincipalAmount:    "900.00",
		AnnualInterestRate: "0.00",
		TermMonths:         3,
	})
	if err != nil {
		fmt.Printf("  Loan 1 creation failed: %v\n", err)
	} else {
		fmt.Printf("  Created loan: %s (Amazon, $900, 0%% APR, 3mo)\n", loan1.Loan.ID)

		// Mark first installment as paid
		paymentService := services.NewPaymentService(sqliteStore)
		if len(loan1.Payments) > 0 {
			_, err := paymentService.ProcessPayment(loan1.Loan.ID, loan1.Payments[0].ID, alice.ID)
			if err != nil {
				fmt.Printf("    Failed to mark first payment as paid: %v\n", err)
			} else {
				fmt.Printf("    Marked installment #1 as paid\n")
			}
		}
	}

	// Loan 2: Alice, 0% APR, 6 months, $1200 from Best Buy
	loan2, err := loanService.CreateLoan(alice.ID, models.CreateLoanRequest{
		MerchantName:       "Best Buy",
		PrincipalAmount:    "1200.00",
		AnnualInterestRate: "0.00",
		TermMonths:         6,
	})
	if err != nil {
		fmt.Printf("  Loan 2 creation failed: %v\n", err)
	} else {
		fmt.Printf("  Created loan: %s (Best Buy, $1200, 0%% APR, 6mo)\n", loan2.Loan.ID)
	}

	// Loan 3: Bob, 10% APR, 12 months, $5000 from Peloton
	loan3, err := loanService.CreateLoan(bob.ID, models.CreateLoanRequest{
		MerchantName:       "Peloton",
		PrincipalAmount:    "5000.00",
		AnnualInterestRate: "10.00",
		TermMonths:         12,
	})
	if err != nil {
		fmt.Printf("  Loan 3 creation failed: %v\n", err)
	} else {
		fmt.Printf("  Created loan: %s (Peloton, $5000, 10%% APR, 12mo)\n", loan3.Loan.ID)
	}

	fmt.Println("\nSeed complete!")
	fmt.Println("\nTest credentials:")
	fmt.Println("  Alice: alice@example.com / alice123")
	fmt.Println("  Bob:   bob@example.com / bob123")
}
