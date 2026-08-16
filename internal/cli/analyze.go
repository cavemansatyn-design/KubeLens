package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/analysis"
	"github.com/kubelens/kubelens/internal/input"
	"github.com/kubelens/kubelens/internal/kubernetes"
	"github.com/kubelens/kubelens/internal/output"
)

func newAnalyzeCommand() *cobra.Command {
	var (
		format      string
		verbose     bool
		strict      bool
		noColor     bool
		policyFiles []string
		namespace   string
		podName     string
		kubeconfig  string
	)

	cmd := &cobra.Command{
		Use:   "analyze [pod-manifest.yaml]",
		Short: "Analyze a Pod manifest or live cluster Pod",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}

			var (
				pod *corev1.Pod
				err error
			)

			switch {
			case len(args) == 1:
				pod, err = input.LoadPodFromFile(args[0])
			case podName != "":
				client, clientErr := kubernetes.NewClient(kubeconfig)
				if clientErr != nil {
					return clientErr
				}
				pod, err = client.GetPod(ctx, namespace, podName)
			default:
				return fmt.Errorf("provide a Pod manifest path or --namespace and --pod")
			}
			if err != nil {
				return err
			}

			engine := analysis.NewEngine()
			report, err := engine.Analyze(ctx, pod, analysis.Options{
				PolicyFiles: policyFiles,
				Strict:      strict,
			})
			if err != nil {
				return err
			}

			outFormat := output.FormatTerminal
			if format == "json" {
				outFormat = output.FormatJSON
			}

			if err := output.Render(cmd.OutOrStdout(), report, outFormat, !noColor, verbose); err != nil {
				return err
			}

			exit(output.ExitCode(report, strict))
			return nil
		},
	}

	cmd.Flags().StringVar(&format, "format", "terminal", "Output format: terminal or json")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Include decision trace details")
	cmd.Flags().BoolVar(&strict, "strict", false, "Treat warnings as failures for exit code")
	cmd.Flags().BoolVar(&noColor, "no-color", false, "Disable ANSI colors")
	cmd.Flags().StringArrayVar(&policyFiles, "policy", nil, "Policy file to evaluate (repeatable)")
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Namespace for live Pod analysis")
	cmd.Flags().StringVar(&podName, "pod", "", "Pod name for live cluster analysis")
	cmd.Flags().StringVar(&kubeconfig, "kubeconfig", "", "Path to kubeconfig file")

	return cmd
}
