package harness

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestHTTPNullBodyIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("null"))
	}))
	defer srv.Close()

	caller, _ := NewCaller(Target{HTTP: srv.URL}, t.TempDir())
	if _, err := caller.Call(context.Background(), Case{ID: "x"}); err == nil {
		t.Fatal("a 200 with a null body must be an error")
	}
}

func TestHTTPClientHasNoHardTimeout(t *testing.T) {
	// the per-case context carries -timeout; a client cap would override it
	caller, _ := NewCaller(Target{HTTP: "http://localhost:1"}, t.TempDir())
	if d := caller.(*httpCaller).client.Timeout; d != 0 {
		t.Fatalf("client timeout = %v, want none so -timeout decides", d)
	}
}

func TestHTTPErrorRedactsURL(t *testing.T) {
	caller, _ := NewCaller(Target{HTTP: "http://user:secret@127.0.0.1:1/eval?key=abc123"}, t.TempDir())
	_, err := caller.Call(context.Background(), Case{ID: "x"})
	if err == nil {
		t.Fatal("expected connection refused")
	}
	for _, leak := range []string{"user", "secret", "abc123", "key="} {
		if strings.Contains(err.Error(), leak) {
			t.Fatalf("error leaks %q: %v", leak, err)
		}
	}
}
