package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/surajmandalcell/mlv-eval/internal/harness"
)

const usage = `mlv-eval - CI-gated eval harness for any AI system

usage:
  mlv-eval run [flags]

flags:
  -c string       config file (default "mlv-eval.yaml")
  -concurrency n  cases in flight at once
  -timeout d      per-case timeout (default 30s)
  -retries n      retries per failing case
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "run":
		os.Exit(cmdRun(os.Args[2:]))
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}

func cmdRun(args []string) int {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	path := fs.String("c", "mlv-eval.yaml", "config file")
	concurrency := fs.Int("concurrency", 0, "cases in flight at once")
	timeout := fs.Duration("timeout", 30*time.Second, "per-case timeout")
	retries := fs.Int("retries", 0, "retries per failing case")
	fs.Parse(args)

	cfg, err := harness.Load(*path)
	if err != nil {
		return fail(err)
	}
	caller, err := harness.NewCaller(cfg.Target, cfg.Dir)
	if err != nil {
		return fail(err)
	}
	opt := harness.Options{Concurrency: *concurrency, Timeout: *timeout, Retries: *retries}

	for _, suite := range cfg.Suites {
		cases, err := harness.LoadDataset(cfg.DatasetPath(suite))
		if err != nil {
			return fail(err)
		}
		start := time.Now()
		results := harness.Run(context.Background(), caller, cases, opt)

		errored := 0
		for _, r := range results {
			if r.Err != nil {
				errored++
				fmt.Fprintf(os.Stderr, "  %s line %d: %v\n", r.Case.ID, r.Case.Line, r.Err)
			}
		}
		fmt.Printf("%-14s %d cases, %d errors, %s\n",
			suite.Name, len(results), errored, time.Since(start).Round(time.Millisecond))
	}
	return 0
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "mlv-eval:", err)
	return 2
}
