package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/olliee2121/olfoxos/internal/config"
)

func TestListenAddressLoopbackOnly(t *testing.T) {
	if err := ListenAddress("127.0.0.1:8765"); err != nil {
		t.Fatal(err)
	}
	if err := ListenAddress("0.0.0.0:8765"); err == nil {
		t.Fatal("expected public bind rejection")
	}
}
func TestPagesAndCSRF(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := New(config.Defaults(), nil)
	defer a.Close()
	h := a.Handler()
	page := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/ai/", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	h.ServeHTTP(page, req)
	if page.Code != 200 || !strings.Contains(page.Body.String(), "Your assistant") {
		t.Fatalf("page status=%d body=%s", page.Code, page.Body.String())
	}
	for path, marker := range map[string]string{
		"/settings/": "Assistant settings",
		"/mcp/": "Local connections",
		"/models/": "Model library",
		"/privacy/": "Privacy centre",
		"/help/": "Help centre",
		"/about/": "About olfoxOS AI",
	} {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "http://127.0.0.1:8765"+path, nil)
		r.RemoteAddr = "127.0.0.1:12345"
		h.ServeHTTP(rec, r)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), marker) {
			t.Errorf("page %s status=%d; expected marker %q", path, rec.Code, marker)
		}
	}
	body := `{"schema_version":1,"default_provider":"local","default_model":"","ollama_url":"http://127.0.0.1:11434","theme":"system","mcp_servers":[]}`
	denied := httptest.NewRecorder()
	bad := httptest.NewRequest("PUT", "http://127.0.0.1:8765/api/v1/settings", strings.NewReader(body))
	bad.Header.Set("Content-Type", "application/json")
	bad.RemoteAddr = "127.0.0.1:12345"
	h.ServeHTTP(denied, bad)
	if denied.Code != 403 {
		t.Fatalf("missing token status %d", denied.Code)
	}
	session := httptest.NewRecorder()
	sessionReq := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/session", nil)
	sessionReq.RemoteAddr = "127.0.0.1:12345"
	h.ServeHTTP(session, sessionReq)
	var payload struct {
		Token string `json:"request_token"`
	}
	if err := json.Unmarshal(session.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Token == "" {
		t.Fatal("empty CSRF token")
	}
	ok := httptest.NewRecorder()
	good := httptest.NewRequest("PUT", "http://127.0.0.1:8765/api/v1/settings", strings.NewReader(body))
	good.Header.Set("Content-Type", "application/json")
	good.Header.Set("X-Olfox-Request", payload.Token)
	good.RemoteAddr = "127.0.0.1:12345"
	h.ServeHTTP(ok, good)
	if ok.Code != 200 {
		t.Fatalf("valid request status %d: %s", ok.Code, ok.Body.String())
	}
}
func TestRejectsForeignOrigin(t *testing.T) {
	a := New(config.Defaults(), nil)
	defer a.Close()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/status", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.RemoteAddr = "127.0.0.1:12345"
	a.Handler().ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("got %d", rec.Code)
	}
}


func TestStatusReportsBuildVersion(t *testing.T) {
	previous := Version
	Version = "test-build-1.5.0"
	t.Cleanup(func() { Version = previous })

	a := New(config.Defaults(), nil)
	defer a.Close()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/status", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	a.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status endpoint returned %d: %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if got, _ := payload["version"].(string); got != Version {
		t.Fatalf("version=%q, want %q", got, Version)
	}
}
