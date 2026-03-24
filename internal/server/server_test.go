package server

import (
	"encoding/json"
	"io"
	buildmeta "memory_profiler/internal/buildinfo"
	"memory_profiler/internal/config"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer() *Server {
	return New(config.DefaultAppConfig())
}

func TestHealthEndpoint(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()
	s.handleHealth(w, req)

	resp := w.Result()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var result map[string]string
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("json decode: %v", err)
	}
	if result["status"] != "ok" {
		t.Fatalf("status = %q, want ok", result["status"])
	}
}

func TestVersionEndpoint(t *testing.T) {
	oldVersion, oldCommit, oldDate := buildmeta.Version, buildmeta.Commit, buildmeta.Date
	t.Cleanup(func() {
		buildmeta.Version = oldVersion
		buildmeta.Commit = oldCommit
		buildmeta.Date = oldDate
	})
	buildmeta.Version = "v1.2.3"
	buildmeta.Commit = "abcdef0"
	buildmeta.Date = "2026-03-10T12:00:00Z"

	s := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/version", nil)
	w := httptest.NewRecorder()
	s.handleVersion(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var payload map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json decode: %v", err)
	}
	if payload["version"] != "v1.2.3" {
		t.Fatalf("version = %q, want v1.2.3", payload["version"])
	}
	if payload["commit"] != "abcdef0" {
		t.Fatalf("commit = %q, want abcdef0", payload["commit"])
	}
	if payload["date"] != "2026-03-10T12:00:00Z" {
		t.Fatalf("date = %q, want 2026-03-10T12:00:00Z", payload["date"])
	}
}

func TestAnalyzeRequiresPost(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/analyze", nil)
	w := httptest.NewRecorder()
	s.handleAnalyze(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", w.Code)
	}
}

func TestAnalyzeRequiresLogPath(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", nil)
	w := httptest.NewRecorder()
	s.handleAnalyze(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestAnalyzeWithTestdata(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/analyze?inputPath=../../testdata/analyzer_test.log", nil)
	w := httptest.NewRecorder()
	s.handleAnalyze(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json decode: %v", err)
	}
	result, ok := payload["result"].(map[string]interface{})
	if !ok {
		t.Fatal("expected result in payload")
	}
	events, ok := result["events"].([]interface{})
	if !ok {
		t.Fatal("expected events array")
	}
	if len(events) != 4 {
		t.Fatalf("events = %d, want 4", len(events))
	}

	cs, ok := result["counterSeries"].([]interface{})
	if !ok {
		t.Fatal("expected counterSeries array")
	}
	if len(cs) != 4 {
		t.Fatalf("counterSeries = %d, want 4", len(cs))
	}
}
