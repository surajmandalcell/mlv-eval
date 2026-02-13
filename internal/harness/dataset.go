package harness

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Case is one golden record: an input, and what a correct system returns for it.
type Case struct {
	Input    map[string]any `json:"input"`
	Expected map[string]any `json:"expected"`
	Tags     []string       `json:"tags,omitempty"`

	Line int `json:"-"`
}

// LoadDataset reads a JSONL file, one case per line. Blank lines and # comments
// are skipped so datasets stay hand-editable.
func LoadDataset(path string) ([]Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cases []Case
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var c Case
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		if len(c.Input) == 0 {
			return nil, fmt.Errorf("%s:%d: case has no input", path, n)
		}
		c.Line = n
		cases = append(cases, c)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("%s: no cases found", path)
	}
	return cases, nil
}
