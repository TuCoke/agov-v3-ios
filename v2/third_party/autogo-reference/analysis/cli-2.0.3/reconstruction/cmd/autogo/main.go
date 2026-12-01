package main

import (
	"example.com/autogo-cli-reconstruction/internal/cli"
	"os"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
