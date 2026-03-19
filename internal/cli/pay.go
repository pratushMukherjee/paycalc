package cli

import (
	"fmt"
	"os"

	"github.com/pratushMukherjee/paycalc/internal/services"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"github.com/spf13/cobra"
)

var (
	payLoanID      string
	payInstallment int
)

var payCmd = &cobra.Command{
	Use:   "pay",
	Short: "Process a payment for a loan installment",
	Long:  "Mark a specific installment of a loan as paid. Payments must be made in sequential order.",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath := getDBPath()
		sqliteStore, err := store.NewSQLiteStore(dbPath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer sqliteStore.Close()

		// Get the loan to find the user ID
		loan, err := sqliteStore.GetLoanByID(payLoanID)
		if err != nil {
			return fmt.Errorf("failed to get loan: %w", err)
		}
		if loan == nil {
			return fmt.Errorf("loan not found: %s", payLoanID)
		}

		paymentService := services.NewPaymentService(sqliteStore)
		payment, err := paymentService.ProcessPaymentByInstallment(payLoanID, payInstallment, loan.UserID)
		if err != nil {
			return fmt.Errorf("failed to process payment: %w", err)
		}

		fmt.Printf("Payment processed successfully!\n")
		fmt.Printf("  Payment ID:     %s\n", payment.ID)
		fmt.Printf("  Installment:    #%d\n", payment.InstallmentNumber)
		fmt.Printf("  Amount:         $%s\n", payment.AmountDue)
		fmt.Printf("  Status:         %s\n", payment.Status)
		if payment.PaidAt != nil {
			fmt.Printf("  Paid At:        %s\n", payment.PaidAt.Format("2006-01-02 15:04:05"))
		}

		return nil
	},
}

// loanCmd is the parent command for all loan-related subcommands.
var loanCmd = &cobra.Command{
	Use:   "loan",
	Short: "Manage loans",
	Long:  "Create, list, view schedules, and process payments for BNPL loans.",
}

// serveCmd starts the HTTP server.
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server",
	Long:  "Start the PayCalc HTTP API server.",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Exec the server binary directly
		fmt.Println("Starting PayCalc server...")
		fmt.Println("Use 'go run ./cmd/server' to start the server directly.")
		os.Exit(0)
		return nil
	},
}

func init() {
	payCmd.Flags().StringVar(&payLoanID, "loan-id", "", "Loan ID (required)")
	payCmd.Flags().IntVar(&payInstallment, "installment", 0, "Installment number (required)")
	payCmd.MarkFlagRequired("loan-id")
	payCmd.MarkFlagRequired("installment")

	loanCmd.AddCommand(createCmd)
	loanCmd.AddCommand(listCmd)
	loanCmd.AddCommand(scheduleCmd)
	loanCmd.AddCommand(payCmd)
}

func getDBPath() string {
	if v := os.Getenv("DB_PATH"); v != "" {
		return v
	}
	return "paycalc.db"
}
