package cli

import (
	"fmt"

	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/pratushMukherjee/paycalc/internal/services"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"github.com/spf13/cobra"
)

var (
	createMerchant string
	createAmount   string
	createTerm     int
	createRate     string
	createUserID   string
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new loan",
	Long:  "Create a new BNPL loan with the specified merchant, amount, term, and interest rate.",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath := getDBPath()
		sqliteStore, err := store.NewSQLiteStore(dbPath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer sqliteStore.Close()

		loanService := services.NewLoanService(sqliteStore)

		req := models.CreateLoanRequest{
			MerchantName:       createMerchant,
			PrincipalAmount:    createAmount,
			AnnualInterestRate: createRate,
			TermMonths:         createTerm,
		}

		result, err := loanService.CreateLoan(createUserID, req)
		if err != nil {
			return fmt.Errorf("failed to create loan: %w", err)
		}

		fmt.Printf("Loan created successfully!\n")
		fmt.Printf("  Loan ID:    %s\n", result.Loan.ID)
		fmt.Printf("  Merchant:   %s\n", result.Loan.MerchantName)
		fmt.Printf("  Principal:  $%s\n", result.Loan.PrincipalAmount)
		fmt.Printf("  APR:        %s%%\n", result.Loan.AnnualInterestRate)
		fmt.Printf("  Term:       %d months\n", result.Loan.TermMonths)
		fmt.Printf("  Status:     %s\n", result.Loan.Status)
		fmt.Printf("  Payments:   %d installments generated\n", len(result.Payments))

		return nil
	},
}

func init() {
	createCmd.Flags().StringVar(&createMerchant, "merchant", "", "Merchant name (required)")
	createCmd.Flags().StringVar(&createAmount, "amount", "", "Loan amount (required)")
	createCmd.Flags().IntVar(&createTerm, "term", 3, "Term in months (3, 6, or 12)")
	createCmd.Flags().StringVar(&createRate, "rate", "0.00", "Annual interest rate (default 0%)")
	createCmd.Flags().StringVar(&createUserID, "user-id", "", "User ID (required)")

	createCmd.MarkFlagRequired("merchant")
	createCmd.MarkFlagRequired("amount")
	createCmd.MarkFlagRequired("user-id")
}
