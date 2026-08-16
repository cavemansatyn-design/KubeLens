package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kubelens/kubelens/internal/server"
)

func newServeCommand() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the KubeLens web interface",
		RunE: func(cmd *cobra.Command, args []string) error {
			srv, err := server.New(addr)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "KubeLens UI available at http://%s\n", addr)
			return srv.ListenAndServe()
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "Listen address")
	return cmd
}
