package main

import (
	"context"
	"encoding/json"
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
  mlv-eval diff baseline.json candidate.json
  mlv-eval mock <preset>   stand in target used by the bundled examples
  mlv-eval version

flags:
  -c string       config file (default "mlv-eval.yaml")
  -concurrency n  cases in flight at once
  -timeout d      per-case timeout (default 30s)
  -retries n      retries per failing case
  -json           write the report as json, for CI
  -suite name     run one suite instead of all of them
  -trials n       emit a trial series as JSON (requires -name, -dataset and -split)
  -mode string    independent, replay or fixture (default independent)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "diff":
		if len(os.Args) != 4 {
			os.Exit(fail(fmt.Errorf("use diff baseline.json candidate.json")))
		}
		if err := harness.Diff(os.Stdout, os.Args[2], os.Args[3]); err != nil {
			os.Exit(fail(err))
		}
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
	count := fs.Int("trials", 0, "number of trial runs")
	var series harness.Series
	fs.StringVar(&series.Version, "name", "", "version label")
	fs.StringVar(&series.Dataset, "dataset", "", "dataset revision")
	fs.StringVar(&series.Split, "split", "", "tuning, regression, validation or demo")
	fs.StringVar(&series.Mode, "mode", "independent", "independent, replay or fixture")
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

	trialMode, metadata := false, false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "trials":
			trialMode = true
		case "name", "dataset", "split", "mode":
			metadata = true
		}
	})
	if metadata && !trialMode {
		return fail(fmt.Errorf("trial metadata requires -trials"))
	}
	if trialMode {
		if *count < 1 || *retries != 0 || (*count != 1 && series.Mode == "replay") {
			return fail(fmt.Errorf("use positive -trials without retries and only one deterministic replay"))
		}
		if err := series.ValidateHeader(); err != nil {
			return fail(err)
		}
		for i := range *count {
			series.Trials = append(series.Trials, harness.Trial{ID: fmt.Sprint(i + 1), Checks: map[string]bool{}, Metrics: map[string]float64{}})
		}
	}
	var suites []harness.SuiteResult
	exit := 0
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
		for i := range max(1, *count) {
			start := time.Now()
			results := harness.Run(context.Background(), caller, cases, opt)
			harness.ScoreAll(results, scorers)
			summary := harness.Summarize(suite, scorers, results, time.Since(start))
			if i == 0 {
				suites = append(suites, summary)
			}
			if trialMode {
				if err := series.Trials[i].Add(summary); err != nil {
					return fail(err)
				}
				if !summary.Pass() {
					exit = 1
				}
			}
		}
	}
	if len(suites) == 0 {
		return fail(fmt.Errorf("no suite named %q, config has: %s", *only, strings.Join(cfg.SuiteNames(), ", ")))
	}
	if trialMode {
		if err := series.Validate(); err != nil {
			return fail(err)
		}
		if err := json.NewEncoder(os.Stdout).Encode(series); err != nil {
			return fail(err)
		}
		return exit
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
