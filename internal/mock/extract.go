package mock

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	totalLine = regexp.MustCompile(`(?im)^\s*TOTAL\s+([0-9]+\.[0-9]{2})\s*$`)
	priceLine = regexp.MustCompile(`^\s*(.+?)\s{2,}([0-9]+\.[0-9]{2})\s*$`)
)

// extract pulls fields out of the demo receipts with plain regexes.
func extract(input map[string]any) (map[string]any, error) {
	text, _ := input["text"].(string)
	if text == "" {
		return nil, fmt.Errorf("mock: case has no text")
	}
	lines := strings.Split(text, "\n")

	merchant := ""
	for _, l := range lines {
		if l = strings.TrimSpace(l); l != "" {
			merchant = title(l)
			break
		}
	}

	total := 0.0
	if m := totalLine.FindStringSubmatch(text); m != nil {
		total, _ = strconv.ParseFloat(m[1], 64)
	}

	count := 0
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(strings.ToUpper(l)), "TOTAL") {
			continue
		}
		if priceLine.MatchString(l) {
			count++
		}
	}
	return map[string]any{
		"merchant":   merchant,
		"total":      total,
		"currency":   "GBP",
		"line_count": count,
	}, nil
}

// title lowercases a shouted receipt header and capitalises each word.
func title(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		r := []rune(w)
		r[0] = []rune(strings.ToUpper(string(r[0])))[0]
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}
