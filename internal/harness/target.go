package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Caller sends one case to the system under evaluation and returns its output.
// Everything mlv-eval knows about your system is behind this interface, which is
// why there is no SDK to install on your side.
type Caller interface {
	Call(ctx context.Context, c Case) (map[string]any, error)
}

// CaseHeader carries the case id so traces emitted by your system can be
// matched back to the case that caused them.
const CaseHeader = "X-Mlv-Case"

type request struct {
	CaseID string         `json:"case_id"`
	Input  map[string]any `json:"input"`
}

type httpCaller struct {
	url    string
	dir    string
	client *http.Client
}

func (h *httpCaller) Call(ctx context.Context, c Case) (map[string]any, error) {
	input, err := resolveImage(c.Input, h.dir, true)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(request{CaseID: c.ID, Input: input})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(CaseHeader, c.ID)

	resp, err := h.client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			ue.URL = redact(ue.URL)
		}
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("target returned %s: %s", resp.Status, snippet(raw))
	}
	return decodeOutput("target", raw)
}

// decodeOutput wants a json object. A bare null decodes into a nil map without
// error, which would otherwise score as an empty answer instead of a failure.
func decodeOutput(who string, raw []byte) (map[string]any, error) {
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return nil, fmt.Errorf("%s returned invalid json, want an object: %s", who, snippet(raw))
	}
	return out, nil
}

// redact drops userinfo, query and fragment, where tokens tend to live.
func redact(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "(unparseable url)"
	}
	u.User, u.RawQuery, u.Fragment = nil, "", ""
	return u.String()
}

func NewCaller(t Target, dir string) (Caller, error) {
	switch {
	case t.HTTP != "":
		// no client timeout: the per-case context carries -timeout
		return &httpCaller{url: t.HTTP, dir: dir, client: &http.Client{}}, nil
	case t.Command != "":
		return &commandCaller{command: t.Command, dir: dir}, nil
	}
	return nil, fmt.Errorf("target: no http url or command configured")
}

func snippet(b []byte) string {
	const max = 160
	s := string(bytes.TrimSpace(b))
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}
