package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/kubelens/kubelens/internal/model"
)

var (
	version  = model.ToolVersion
	exitFunc = os.Exit
)

// SetExitFunc replaces os.Exit for tests.
func SetExitFunc(fn func(int)) {
	if fn == nil {
		exitFunc = os.Exit
		return
	}
	exitFunc = fn
}

// NewRootCommand builds the kubelens CLI.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "kubelens",
		Short: "Kubernetes Pod diagnostics and explainable policy analysis",
		Long:  "KubeLens analyzes Kubernetes Pods for health, security, and configurable CEL policies.",
	}
	root.AddCommand(newAnalyzeCommand())
	root.AddCommand(newServeCommand())
	root.AddCommand(newPolicyCommand())
	root.AddCommand(newVersionCommand())
	return root
}

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the KubeLens version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "kubelens %s\n", version)
		},
	}
}

func exit(code int) {
	exitFunc(code)
}
