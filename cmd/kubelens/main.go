package main

import (
	"os"

	"github.com/kubelens/kubelens/internal/cli"
)

func main() {
	root := cli.NewRootCommand()
	if err := root.Execute(); err != nil {
		os.Exit(2)
	}
}
