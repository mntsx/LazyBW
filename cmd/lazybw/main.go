package main

import (
	"fmt"
	"os"

	"github.com/miguelmnts/lazybw-go/internal/cli"
	"github.com/miguelmnts/lazybw-go/internal/terminalsecurity"
)

func main() {
	terminalsecurity.HardenProcess()
	if err := cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "LazyBW failed:", err)
		os.Exit(1)
	}
}
