package mcpendpoint

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpoint(t *testing.T) {
	token := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	handler, err := New(token, "test-node", nil)
	if err != nil {
		t.Fatal(err)
	}
	call := func(host, origin, auth, method, params string) *httptest.ResponseRecorder {
		t.Helper()
		body := `{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":` + params + `}`
		req := httptest.NewRequest(http.MethodPost, "http://"+host+Path, strings.NewReader(body))
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("MCP-Protocol-Version", "2025-11-25")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	for _, tc := range []struct {
		name, host, origin, auth string
		want                     int
	}{
		{"no bearer", "127.0.0.1:18672", "", "", http.StatusUnauthorized},
		{"wrong bearer", "127.0.0.1:18672", "", strings.Repeat("B", len(token)), http.StatusUnauthorized},
		{"browser origin", "127.0.0.1:18672", "https://example.test", token, http.StatusForbidden},
		{"non-loopback host", "example.test", "", token, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := call(tc.host, tc.origin, tc.auth, "tools/list", "{}").Code; got != tc.want {
				t.Fatalf("status = %d, want %d", got, tc.want)
			}
		})
	}
	list := call("127.0.0.1:18672", "", token, "tools/list", "{}")
	var listed struct {
		Result struct {
			Tools []struct{ Name string }
		}
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listed); err != nil || list.Code != http.StatusOK {
		t.Fatalf("tools/list response (%d): %s", list.Code, list.Body.String())
	}
	if tools := listed.Result.Tools; len(tools) != 1 || tools[0].Name != "node_status" {
		t.Fatalf("unexpected tools: %+v", tools)
	}
	result := call("127.0.0.1:18672", "", token, "tools/call", `{"name":"node_status","arguments":{}}`)
	var called struct {
		Result struct {
			IsError           bool
			StructuredContent nodeStatus
		}
	}
	if err := json.Unmarshal(result.Body.Bytes(), &called); err != nil || result.Code != http.StatusOK {
		t.Fatalf("tools/call response (%d): %s", result.Code, result.Body.String())
	}
	node := called.Result.StructuredContent
	if called.Result.IsError || node.Node != "test-node" || node.OS == "" || node.TimeUTC.IsZero() {
		t.Fatalf("unexpected tools/call result: %+v", called.Result)
	}
}

func TestInvalidTokenAndServiceName(t *testing.T) {
	if _, err := New("too-short", "test-node", nil); err == nil {
		t.Fatal("short token accepted")
	}
	token := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	for _, name := range []string{"--help.service", "*.service", "../other.service"} {
		if _, err := New(token, "test-node", []string{name}); err == nil {
			t.Errorf("invalid service name %q accepted", name)
		}
	}
}
