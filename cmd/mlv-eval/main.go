package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/surajmandalcell/mlv-eval/internal/harness"
	"github.com/surajmandalcell/mlv-eval/internal/mock"
	"github.com/surajmandalcell/mlv-eval/internal/preset"
)

// set by goreleaser at build time
var (
	version = "dev"
	commit  = "none"
)

const usage = `mlv-eval - CI-gated eval harness for any AI system

usage:
  mlv-eval init [preset]   write a runnable example project here
  mlv-eval run [flags]
  mlv-eval mock <preset>   stand in target used by the bundled examples
  mlv-eval version

flags:
  -c string       config file (default "mlv-eval.yaml")
  -concurrency n  cases in flight at once
  -timeout d      per-case timeout (default 30s)
  -retries n      retries per failing case
  -json           write the report as json, for CI
  -suite name     run one suite instead of all of them
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "run":
		os.Exit(cmdRun(os.Args[2:]))
	case "init":
		os.Exit(cmdInit(os.Args[2:]))
	case "mock":
		os.Exit(cmdMock(os.Args[2:]))
	case "version", "-v", "--version":
		fmt.Printf("mlv-eval %s (%s)\n", version, commit)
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
	asJSON := fs.Bool("json", false, "write the report as json")
	only := fs.String("suite", "", "run one suite by name")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	cfg, err := harness.Load(*path)
	if err != nil {
		return fail(err)
	}
	if exe, err := os.Executable(); err == nil {
		cfg.Target.Command = harness.SelfCommand(cfg.Target.Command, exe)
	}
	caller, err := harness.NewCaller(cfg.Target, cfg.Dir)
	if err != nil {
		return fail(err)
	}
	opt := harness.Options{Concurrency: *concurrency, Timeout: *timeout, Retries: *retries}
	if err := opt.Validate(); err != nil {
		return fail(err)
	}

	var suites []harness.SuiteResult
	for _, suite := range cfg.Suites {
		if *only != "" && suite.Name != *only {
			continue
		}
		scorers, err := harness.BuildScorers(suite, cfg.Dir)
		if err != nil {
			return fail(err)
		}
		cases, err := harness.LoadDataset(cfg.DatasetPath(suite), harness.NeedsExpected(scorers))
		if err != nil {
			return fail(err)
		}
		start := time.Now()
		results := harness.Run(context.Background(), caller, cases, opt)
		harness.ScoreAll(results, scorers)
		suites = append(suites, harness.Summarize(suite, scorers, results, time.Since(start)))
	}
	if len(suites) == 0 {
		return fail(fmt.Errorf("no suite named %q, config has: %s", *only, strings.Join(cfg.SuiteNames(), ", ")))
	}
	if *asJSON {
		return harness.ReportJSON(os.Stdout, suites)
	}
	return harness.Report(os.Stdout, suites)
}

func cmdInit(args []string) int {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	dir := fs.String("dir", ".", "where to write the project")
	force := fs.Bool("force", false, "overwrite files that already exist")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	name := "query2rank"
	if fs.NArg() > 0 {
		name = fs.Arg(0)
		// flag stops at the first plain argument, so parse what follows the preset
		if err := fs.Parse(fs.Args()[1:]); err != nil {
			return 2
		}
		if fs.NArg() > 0 {
			return fail(fmt.Errorf("init takes one preset, got extra %q", fs.Args()))
		}
	}
	written, err := preset.Scaffold(name, *dir, *force)
	if err != nil {
		return fail(err)
	}
	fmt.Printf("wrote %d files for the %s preset\n", len(written), name)
	for _, f := range written {
		fmt.Println("  " + f)
	}
	fmt.Print("\nnext: mlv-eval run\n")
	return 0
}

// cmdMock is the stand in target the scaffolds point at, so a fresh project
// runs without a model behind it.
func cmdMock(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: mlv-eval mock <preset>")
		return 2
	}
	if err := mock.Run(args[0], os.Stdin, os.Stdout); err != nil {
		return fail(err)
	}
	return 0
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "mlv-eval:", err)
	return 2
}
