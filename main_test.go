package main

import (
	"net/http"
	"net/http/httptest"
	"runtime/debug"
	"strings"
	"testing"

	"sarak.sh/mikluko/jmap-mcp/internal/server"
)

func TestReportedVersion(t *testing.T) {
	module := func(v string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Path: "sarak.sh/mikluko/jmap-mcp", Version: v}}
	}
	tests := []struct {
		name   string
		linked string
		info   *debug.BuildInfo
		want   string
	}{
		{"a release build keeps its linked version", "0.15.1", module("v0.16.0"), "0.15.1"},
		{"a module build reports the module version as a release does", "0.0.0", module("v0.15.1"), "0.15.1"},
		{"a pseudo-version loses only its v", "0.0.0", module("v0.15.2-0.20261113120000-9778d70d1a2b+dirty"), "0.15.2-0.20261113120000-9778d70d1a2b+dirty"},
		{"a build without a module version says so", "0.0.0", module("(devel)"), "(devel)"},
		{"an empty module version leaves the placeholder", "0.0.0", module(""), "0.0.0"},
		{"no build info leaves the placeholder", "0.0.0", nil, "0.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := reportedVersion(tt.linked, tt.info); got != tt.want {
				t.Errorf("reportedVersion(%q, %v) = %q, want %q", tt.linked, tt.info, got, tt.want)
			}
		})
	}
}

func TestHTTPHandlerOverLoopback(t *testing.T) {
	srv := server.NewServer("test", "https://jmap.example.invalid/session")
	ts := httptest.NewServer(newHTTPHandler(srv))
	t.Cleanup(ts.Close)

	tests := []struct {
		name          string
		host          string
		forwardedHost string
		contentType   string
		want          int
	}{
		{"localhost", "", "", "application/json", http.StatusOK},
		{"a content type with a charset", "", "", "application/json; charset=utf-8", http.StatusOK},
		{"a proxy passing the original host as X-Forwarded-Host", "", "mcp.example.com", "application/json", http.StatusOK},
		{"a foreign host", "mcp.example.com", "", "application/json", http.StatusForbidden},
		{"a body a cross-site form can send", "", "", "text/plain", http.StatusUnsupportedMediaType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL, strings.NewReader(initialize))
			if err != nil {
				t.Fatal(err)
			}
			if tt.host != "" {
				req.Host = tt.host
			}
			if tt.forwardedHost != "" {
				req.Header.Set("X-Forwarded-Host", tt.forwardedHost)
			}
			req.Header.Set("Content-Type", tt.contentType)
			req.Header.Set("Accept", "application/json, text/event-stream")
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != tt.want {
				t.Errorf("got %d, want %d", resp.StatusCode, tt.want)
			}
		})
	}
}
