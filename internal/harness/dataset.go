package harness

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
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

	ID   string `json:"-"`
	Line int    `json:"-"`
}

// caseID is a content hash, so a case keeps the same id across runs and files.
// Reformatting the line or reordering its keys does not move it, which is what
// makes "mlv-eval diff" able to line two runs up.
func caseID(c Case) string {
	canonical, err := json.Marshal(struct {
		I map[string]any `json:"input"`
		E map[string]any `json:"expected"`
	}{c.Input, c.Expected})
	if err != nil {
		canonical = []byte(fmt.Sprint(c.Input, c.Expected))
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:])[:12]
}

// LoadDataset reads a JSONL file, one case per line. Blank lines and # comments
// are skipped so datasets stay hand-editable. With needExpected, a case without
// a non-empty "expected" is an error: there is nothing to score it against.
func LoadDataset(path string, needExpected bool) ([]Case, error) {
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
		if needExpected && len(c.Expected) == 0 {
			return nil, fmt.Errorf("%s:%d: case has no expected value, which this suite's scorers need", path, n)
		}
		c.Line = n
		c.ID = caseID(c)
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
