package harness

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

// maxFailureLines keeps a red CI log readable. The full detail is in the run
// record, not in the terminal.
const maxFailureLines = 8

type palette struct{ dim, green, red, bold, reset string }

func colors(w io.Writer) palette {
	f, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" {
		return palette{}
	}
	if info, err := f.Stat(); err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return palette{}
	}
	return palette{dim: "\033[2m", green: "\033[32m", red: "\033[31m", bold: "\033[1m", reset: "\033[0m"}
}

// Report prints the score table and returns the process exit code: 0 pass,
// 1 gate broken, 2 when any case could not get an answer from the target.
func Report(w io.Writer, suites []SuiteResult) int {
	c := colors(w)
	pass := true
	for _, s := range suites {
		if !s.Pass() {
			pass = false
		}
		printSuite(w, c, s)
	}
	if n := targetErrors(suites); n > 0 {
		fmt.Fprintf(w, "%s%sRUN ERROR%s %d case(s) got no answer from the target\n", c.bold, c.red, c.reset, n)
		return 2
	}
	if pass {
		fmt.Fprintf(w, "%s%sGATE PASS%s\n", c.bold, c.green, c.reset)
		return 0
	}
	fmt.Fprintf(w, "%s%sGATE FAIL%s\n", c.bold, c.red, c.reset)
	return 1
}

// targetErrors counts cases the target failed on. A broken target is a runtime
// error whatever the gates say, so it must not pass as a low score.
func targetErrors(suites []SuiteResult) int {
	n := 0
	for _, s := range suites {
		n += s.Errors
	}
	return n
}

func printSuite(w io.Writer, c palette, s SuiteResult) {
	label := s.Name
	for _, m := range s.Metrics {
		mark, color := "  ", c.dim
		if m.Gated {
			mark, color = "OK", c.green
			if !m.Pass() {
				mark, color = "XX", c.red
			}
		}
		gate := "-"
		if m.Gated {
			gate = fmt.Sprintf("%.2f", m.Threshold)
		}
		fmt.Fprintf(w, "%-14s %-10s %s%.3f%s  gate %-5s %s%s%s\n",
			label, m.Name, color, m.Mean, c.reset, gate, color, mark, c.reset)
		label = ""
	}
	fmt.Fprintf(w, "%s%-14s %d cases, %d errors, %s%s\n\n",
		c.dim, "", len(s.Cases), s.Errors, s.Elapsed.Round(time.Millisecond), c.reset)
	printFailures(w, c, s)
}

func printFailures(w io.Writer, c palette, s SuiteResult) {
	type failure struct {
		id, metric, text string
		score            float64
	}
	var failures []failure
	for _, r := range s.Cases {
		if r.Err != nil {
			failures = append(failures, failure{r.Case.ID, "", r.Err.Error(), -1})
			continue
		}
		for _, name := range sortedKeys(r.Reasons) {
			failures = append(failures, failure{r.Case.ID, name, name + ": " + r.Reasons[name], r.Scores[name]})
		}
	}
	if len(failures) == 0 {
		return
	}
	// Worst first, then by case and metric. Map order would otherwise reshuffle
	// the log on every run and make ci output impossible to diff.
	sort.Slice(failures, func(i, j int) bool {
		a, b := failures[i], failures[j]
		if a.score != b.score {
			return a.score < b.score
		}
		if a.id != b.id {
			return a.id < b.id
		}
		return a.metric < b.metric
	})

	shown := min(len(failures), maxFailureLines)
	for _, f := range failures[:shown] {
		fmt.Fprintf(w, "  %s%s%s  %s\n", c.dim, f.id, c.reset, trim(f.text, 90))
	}
	if rest := len(failures) - shown; rest > 0 {
		fmt.Fprintf(w, "  %s...and %d more%s\n", c.dim, rest, c.reset)
	}
	fmt.Fprintln(w)
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func trim(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
