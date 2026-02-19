package mock

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/surajmandalcell/mlv-eval/examples"
)

type product struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// search ranks the demo catalogue by shared word prefixes. It is a toy, and it
// gets some queries wrong, which is the point: a demo where everything scores
// 1.00 teaches you nothing about reading the report.
func search(input map[string]any) (map[string]any, error) {
	q, _ := input["q"].(string)
	if q == "" {
		return nil, fmt.Errorf("mock: case has no q")
	}
	raw, err := examples.FS.ReadFile("query2rank/catalog.json")
	if err != nil {
		return nil, err
	}
	var catalog []product
	if err := json.Unmarshal(raw, &catalog); err != nil {
		return nil, err
	}

	terms := strings.Fields(strings.ToLower(q))
	type hit struct {
		id    string
		score float64
	}
	var hits []hit
	for _, p := range catalog {
		words := strings.Fields(strings.ToLower(p.Title))
		score := 0.0
		for _, t := range terms {
			for _, w := range words {
				switch {
				case w == t:
					score += 1
				case strings.HasPrefix(w, t) && len(t) > 2:
					score += 0.6
				}
			}
		}
		if score > 0 {
			hits = append(hits, hit{p.ID, score / float64(len(words))})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })

	ids := make([]any, 0, len(hits))
	for i, h := range hits {
		if i == 10 {
			break
		}
		ids = append(ids, h.id)
	}
	return map[string]any{"ids": ids}, nil
}
