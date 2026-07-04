package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/t0na80/ctxpack-cli/packer"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	budget := fs.Int("budget", 2048, "token budget for the packed block")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ctxpack --budget 2048 <snippets-dir>")
		return 2
	}
	snippets, err := packer.LoadDir(fs.Arg(0), nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ctxpack: %v\n", err)
		return 1
	}
	res, err := packer.Pack(snippets, *budget)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ctxpack: %v\n", err)
		return 1
	}
	fmt.Print(packer.Render(res, "markdown"))
	return 0
}
