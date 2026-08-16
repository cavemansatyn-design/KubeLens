package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kubelens/kubelens/internal/policy"
)

func newPolicyCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "Manage KubeLens policy files",
	}
	cmd.AddCommand(newPolicyValidateCommand())
	return cmd
}

func newPolicyValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate [policy.yaml]",
		Short: "Validate a KubeLens policy file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := policy.ValidateFile(args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Policy %q is valid.\n", args[0])
			return nil
		},
	}
}
