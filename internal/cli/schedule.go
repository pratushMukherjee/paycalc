package cli

import (
	"fmt"

	"github.com/pratushMukherjee/paycalc/internal/services"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"github.com/spf13/cobra"
)

var scheduleLoanID string

var scheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "View amortization schedule for a loan",
	Long:  "Display the complete amortization schedule showing principal, interest, and balance breakdown.",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath := getDBPath()
		sqliteStore, err := store.NewSQLiteStore(dbPath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer sqliteStore.Close()

		// Get the loan to find the user ID
		loan, err := sqliteStore.GetLoanByID(scheduleLoanID)
		if err != nil {
			return fmt.Errorf("failed to get loan: %w", err)
		}
		if loan == nil {
			return fmt.Errorf("loan not found: %s", scheduleLoanID)
		}

		loanService := services.NewLoanService(sqliteStore)
		schedule, err := loanService.GetSchedule(scheduleLoanID, loan.UserID)
		if err != nil {
			return fmt.Errorf("failed to get schedule: %w", err)
		}

		fmt.Printf("\nAmortization Schedule for Loan %s\n", schedule.LoanID)
		fmt.Printf("Merchant: %s | Principal: $%s | APR: %s%% | Term: %d months\n\n",
			schedule.MerchantName, schedule.Principal, schedule.APR, schedule.TermMonths)

		fmt.Printf("%-5s  %-12s  %12s  %12s  %12s  %12s  %s\n",
			"#", "DUE DATE", "PAYMENT", "PRINCIPAL", "INTEREST", "REMAINING", "STATUS")
		fmt.Println("-----------------------------------------------------------------------------------------------")

		for _, e := range schedule.Entries {
			fmt.Printf("%-5d  %-12s  $%11s  $%11s  $%11s  $%11s  %s\n",
				e.InstallmentNumber, e.DueDate, e.PaymentAmount,
				e.PrincipalPortion, e.InterestPortion, e.RemainingBalance, e.Status)
		}

		fmt.Println("-----------------------------------------------------------------------------------------------")
		fmt.Printf("Total Payment: $%s | Total Interest: $%s\n\n",
			schedule.TotalPayment, schedule.TotalInterest)

		return nil
	},
}

func init() {
	scheduleCmd.Flags().StringVar(&scheduleLoanID, "loan-id", "", "Loan ID (required)")
	scheduleCmd.MarkFlagRequired("loan-id")
}
