package mock

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func run(t *testing.T, preset, request string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := Run(preset, strings.NewReader(request), &out); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestDetectFindsTheShapesInTheDemoImage(t *testing.T) {
	path, err := filepath.Abs("../../examples/image2meta/imgs/shelf_01.png")
	if err != nil {
		t.Fatal(err)
	}
	got := run(t, "image2meta", `{"case_id":"x","input":{"image":"`+path+`"}}`)
	items := got["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("found %d items, want 2", len(items))
	}
	first := items[0].(map[string]any)
	if first["label"] != "cereal box" {
		t.Fatalf("first label = %v", first["label"])
	}
	if bbox := first["bbox"].([]any); bbox[0].(float64) != 24 {
		t.Fatalf("bbox = %v, want the drawn rectangle", bbox)
	}
}

func TestSearchRanksTheObviousHitFirst(t *testing.T) {
	got := run(t, "query2rank", `{"case_id":"x","input":{"q":"granola"}}`)
	ids := got["ids"].([]any)
	if len(ids) == 0 || ids[0] != "p_303" {
		t.Fatalf("ids = %v, want p_303 first", ids)
	}
}

func TestExtractReadsAReceipt(t *testing.T) {
	got := run(t, "text2json", `{"case_id":"x","input":{"text":"CORNER PANTRY\nGranola Maple 400g  4.25\nTOTAL  4.25"}}`)
	if got["merchant"] != "Corner Pantry" {
		t.Fatalf("merchant = %v", got["merchant"])
	}
	if got["total"] != 4.25 {
		t.Fatalf("total = %v", got["total"])
	}
}

func TestUnknownPresetIsAnError(t *testing.T) {
	if err := Run("nope", strings.NewReader(`{"input":{}}`), &bytes.Buffer{}); err == nil {
		t.Fatal("expected an error")
	}
}
