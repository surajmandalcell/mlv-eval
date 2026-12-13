package harness

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeCaller struct {
	mu      sync.Mutex
	live    int
	maxLive int
	calls   atomic.Int32
	fail    int
	delay   time.Duration
}

func (f *fakeCaller) Call(ctx context.Context, c Case) (map[string]any, error) {
	f.mu.Lock()
	f.live++
	if f.live > f.maxLive {
		f.maxLive = f.live
	}
	f.mu.Unlock()
	defer func() { f.mu.Lock(); f.live--; f.mu.Unlock() }()

	f.calls.Add(1)
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if f.fail > 0 {
		f.fail--
		return nil, fmt.Errorf("transient")
	}
	return map[string]any{"q": c.Input["q"]}, nil
}

func cases(n int) []Case {
	out := make([]Case, n)
	for i := range out {
		out[i] = Case{ID: fmt.Sprint(i), Input: map[string]any{"q": i}}
	}
	return out
}

func TestRunKeepsOrderAndRespectsConcurrency(t *testing.T) {
	f := &fakeCaller{delay: 5 * time.Millisecond}
	got := Run(context.Background(), f, cases(20), Options{Concurrency: 4})
	if len(got) != 20 {
		t.Fatalf("got %d results", len(got))
	}
	for i, r := range got {
		if r.Output["q"] != i {
			t.Fatalf("result %d out of order: %v", i, r.Output)
		}
	}
	if f.maxLive > 4 {
		t.Fatalf("ran %d calls at once, limit was 4", f.maxLive)
	}
}

func TestRunRetriesThenSucceeds(t *testing.T) {
	f := &fakeCaller{fail: 2}
	got := Run(context.Background(), f, cases(1), Options{Retries: 2})
	if got[0].Err != nil {
		t.Fatalf("expected the retry to recover, got %v", got[0].Err)
	}
	if n := f.calls.Load(); n != 3 {
		t.Fatalf("made %d calls, want 3", n)
	}
}

func TestOptionsRejectNegativeRetries(t *testing.T) {
	if err := (Options{Retries: -1}).Validate(); err == nil {
		t.Fatal("expected -retries -1 to be rejected")
	}
	if err := (Options{Retries: 0}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestRunRecordsErrorInsteadOfAborting(t *testing.T) {
	f := &fakeCaller{delay: 50 * time.Millisecond}
	got := Run(context.Background(), f, cases(2), Options{Timeout: 5 * time.Millisecond})
	for i, r := range got {
		if r.Err == nil {
			t.Fatalf("case %d should have timed out", i)
		}
	}
}
