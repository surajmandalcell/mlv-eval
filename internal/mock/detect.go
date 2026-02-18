package mock

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
	"sort"
)

// detect finds coloured blocks in the demo images. The scaffold images are flat
// shapes on a flat background, so a nearest colour pass plus connected
// components is a real detector for them, not a lookup table.
func detect(input map[string]any) (map[string]any, error) {
	path, _ := input["image"].(string)
	if path == "" {
		return nil, fmt.Errorf("mock: case has no image")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	boxes := blobs(img)
	items := make([]any, 0, len(boxes))
	for _, b := range boxes {
		items = append(items, map[string]any{
			"label": b.label,
			"bbox":  []any{b.x1, b.y1, b.x2, b.y2},
		})
	}
	return map[string]any{"items": items}, nil
}

type palette struct {
	label   int
	r, g, b int
}

var labels = []string{"cereal box", "milk carton", "apple"}

// The demo shapes are drawn in a flat colour with a darker border, so each
// label needs both tones as references. Both map to the same label, otherwise
// the border floods as a second blob around every shape.
var refs = []palette{
	{1, 196, 108, 62}, {1, 127, 70, 40},
	{2, 96, 140, 188}, {2, 62, 91, 122},
	{3, 168, 62, 58}, {3, 109, 40, 37},
}

const background = 0
const minBlobPixels = 400

type blob struct {
	label                  string
	x1, y1, x2, y2, pixels int
}

func blobs(img image.Image) []blob {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	labelAt := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			labelAt[y*w+x] = classify(img.At(b.Min.X+x, b.Min.Y+y).RGBA())
		}
	}

	seen := make([]bool, w*h)
	var out []blob
	for i := range labelAt {
		if seen[i] || labelAt[i] == background {
			continue
		}
		out = append(out, grow(labelAt, seen, w, h, i))
	}

	kept := out[:0]
	for _, s := range out {
		if s.pixels >= minBlobPixels {
			kept = append(kept, s)
		}
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].x1 < kept[j].x1 })
	return kept
}

// grow is a flood fill over one connected run of the same label.
func grow(labelAt []int, seen []bool, w, h, start int) blob {
	id := labelAt[start]
	s := blob{label: labels[id-1], x1: w, y1: h}
	stack := []int{start}
	seen[start] = true
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := i%w, i/w
		s.pixels++
		s.x1, s.y1 = min(s.x1, x), min(s.y1, y)
		s.x2, s.y2 = max(s.x2, x+1), max(s.y2, y+1)

		for _, n := range [4]int{i - 1, i + 1, i - w, i + w} {
			if n < 0 || n >= len(labelAt) || seen[n] || labelAt[n] != id {
				continue
			}
			if (n == i-1 && x == 0) || (n == i+1 && x == w-1) {
				continue
			}
			seen[n] = true
			stack = append(stack, n)
		}
	}
	return s
}

// classify returns a 1 based index into labels, or background.
func classify(r32, g32, b32, _ uint32) int {
	r, g, b := int(r32>>8), int(g32>>8), int(b32>>8)
	best, bestDist := background, 1<<30
	for _, p := range refs {
		d := sq(r-p.r) + sq(g-p.g) + sq(b-p.b)
		if d < bestDist {
			best, bestDist = p.label, d
		}
	}
	if bestDist > 40*40 {
		return background
	}
	return best
}

func sq(v int) int { return v * v }
