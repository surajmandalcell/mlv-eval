package harness

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPCallerSendsCaseAndParsesOutput(t *testing.T) {
	var gotHeader string
	var got request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get(CaseHeader)
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"ids": ["p_203"]}`))
	}))
	defer srv.Close()

	caller, err := NewCaller(Target{HTTP: srv.URL}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := Case{ID: "abc123", Input: map[string]any{"q": "oat milk"}}
	out, err := caller.Call(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if gotHeader != "abc123" || got.CaseID != "abc123" {
		t.Fatalf("case id not forwarded: header=%q body=%q", gotHeader, got.CaseID)
	}
	if got.Input["q"] != "oat milk" {
		t.Fatalf("input = %v", got.Input)
	}
	if ids := out["ids"].([]any); ids[0] != "p_203" {
		t.Fatalf("output = %v", out)
	}
}

func TestHTTPCallerReportsStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	caller, _ := NewCaller(Target{HTTP: srv.URL}, t.TempDir())
	if _, err := caller.Call(context.Background(), Case{ID: "x"}); err == nil {
		t.Fatal("expected an error for a 500")
	}
}
