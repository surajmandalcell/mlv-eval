package harness

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

type Options struct {
	Concurrency int
	Timeout     time.Duration
	Retries     int
}

// Validate rejects flag values that would otherwise be silently ignored.
func (o Options) Validate() error {
	if o.Retries < 0 {
		return fmt.Errorf("-retries must be 0 or more, got %d", o.Retries)
	}
	return nil
}

func (o Options) withDefaults() Options {
	if o.Concurrency <= 0 {
		o.Concurrency = min(runtime.NumCPU(), 8)
	}
	if o.Timeout <= 0 {
		o.Timeout = 30 * time.Second
	}
	return o
}

// CaseResult is one case after the target has answered. Err is kept rather than
// aborting the run: one broken case should not hide the score of the other 199.
type CaseResult struct {
	Case     Case
	Output   map[string]any
	Err      error
	Duration time.Duration

	Scores  map[string]float64
	Reasons map[string]string
}

// Run sends every case to the target, at most Concurrency at a time, and returns
// the results in dataset order.
func Run(ctx context.Context, caller Caller, cases []Case, opt Options) []CaseResult {
	opt = opt.withDefaults()
	results := make([]CaseResult, len(cases))

	var wg sync.WaitGroup
	slots := make(chan struct{}, opt.Concurrency)
	for i, c := range cases {
		wg.Add(1)
		go func(i int, c Case) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			results[i] = callOnce(ctx, caller, c, opt)
		}(i, c)
	}
	wg.Wait()
	return results
}

func callOnce(ctx context.Context, caller Caller, c Case, opt Options) CaseResult {
	start := time.Now()
	var out map[string]any
	var err error
	for attempt := 0; attempt <= opt.Retries; attempt++ {
		cctx, cancel := context.WithTimeout(ctx, opt.Timeout)
		out, err = caller.Call(cctx, c)
		cancel()
		if err == nil || ctx.Err() != nil {
			break
		}
	}
	return CaseResult{Case: c, Output: out, Err: err, Duration: time.Since(start)}
}
