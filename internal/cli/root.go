package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "paycalc",
	Short: "PayCalc - BNPL Loan Amortization & Payment Engine",
	Long: `PayCalc is a Buy Now, Pay Later (BNPL) loan management system
that demonstrates Affirm's core product: splitting purchases into
fixed installments with transparent terms and no hidden fees.`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(loanCmd)
}
