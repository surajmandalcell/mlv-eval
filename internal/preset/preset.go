// Package preset holds the bundled task types. A preset is only defaults:
// the case shape a task expects, the scorers that suit it, and a scaffold to
// copy. Nothing here is required to run mlv-eval.
package preset

import "sort"

type Preset struct {
	Name    string
	Summary string
	Scorers []string
	Gate    map[string]float64
	Schema  string
}

var presets = map[string]Preset{}

func register(p Preset) { presets[p.Name] = p }

func init() {
	register(Preset{
		Name:    "image2meta",
		Summary: "an image goes in, labelled items with boxes come out",
		Scorers: []string{"schema", "fields", "iou"},
		Schema:  "schema.json",
	})
	register(Preset{
		Name:    "query2rank",
		Summary: "a query goes in, a ranked list of ids comes out",
		Scorers: []string{"hit@5", "mrr"},
	})
	register(Preset{
		Name:    "text2json",
		Summary: "loose text goes in, structured fields come out",
		Scorers: []string{"schema", "fields", "fuzzy"},
		Schema:  "schema.json",
	})
}

func Get(name string) (Preset, bool) {
	p, ok := presets[name]
	return p, ok
}

// Names lists the presets, for the cli help and for error messages.
func Names() []string {
	out := make([]string, 0, len(presets))
	for n := range presets {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Defaults returns the scorers a suite gets when it names a type but no
// scorers of its own.
func Defaults(typeName string) []string {
	if p, ok := presets[typeName]; ok {
		return p.Scorers
	}
	return nil
}
