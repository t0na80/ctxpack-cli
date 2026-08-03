package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/t0na80/ctxpack-cli/packer"
)

const version = "0.3.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	budget := fs.Int("budget", 2048, "token budget for the packed block")
	format := fs.String("format", "markdown", "output format: markdown or plain")
	terms := fs.String("terms", "", "comma separated ranking terms")
	stats := fs.Bool("stats", false, "print a selection summary to stderr")
	showVersion := fs.Bool("version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "ctxpack %s\n", version)
		return 0
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: ctxpack [flags] <snippets-dir>")
		return 2
	}
	if *budget <= 0 {
		fmt.Fprintln(stderr, "ctxpack: --budget must be greater than zero")
		return 2
	}
	snippets, err := packer.LoadDir(fs.Arg(0), splitTerms(*terms))
	if err != nil {
		fmt.Fprintf(stderr, "ctxpack: %v\n", err)
		return 1
	}
	res, err := packer.Pack(snippets, *budget)
	if err != nil {
		fmt.Fprintf(stderr, "ctxpack: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, packer.Render(res, *format))
	if *stats {
		fmt.Fprintf(stderr, "selected=%d skipped=%d used=%d/%d\n", len(res.Selected), len(res.Skipped), res.Used, res.Budget)
	}
	return 0
}

func splitTerms(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
