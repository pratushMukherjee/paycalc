package cli

import (
	"fmt"

	"github.com/pratushMukherjee/paycalc/internal/services"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"github.com/spf13/cobra"
)

var listUserID string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List loans for a user",
	Long:  "List all BNPL loans associated with a specific user.",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath := getDBPath()
		sqliteStore, err := store.NewSQLiteStore(dbPath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer sqliteStore.Close()

		loanService := services.NewLoanService(sqliteStore)

		loans, err := loanService.ListLoans(listUserID)
		if err != nil {
			return fmt.Errorf("failed to list loans: %w", err)
		}

		if len(loans) == 0 {
			fmt.Println("No loans found for this user.")
			return nil
		}

		fmt.Printf("%-36s  %-15s  %12s  %6s  %8s  %s\n",
			"LOAN ID", "MERCHANT", "PRINCIPAL", "APR", "TERM", "STATUS")
		fmt.Println("------------------------------------------------------------------------------------------------------------")

		for _, loan := range loans {
			fmt.Printf("%-36s  %-15s  $%11s  %5s%%  %5d mo  %s\n",
				loan.ID, loan.MerchantName, loan.PrincipalAmount,
				loan.AnnualInterestRate, loan.TermMonths, loan.Status)
		}

		return nil
	},
}

func init() {
	listCmd.Flags().StringVar(&listUserID, "user-id", "", "User ID (required)")
	listCmd.MarkFlagRequired("user-id")
}
