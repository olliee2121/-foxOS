package nasagent

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testAgent(t *testing.T) (*Agent, string, string) {
	t.Helper()
	root := t.TempDir()
	token := "unit-test-token-which-is-never-written-to-the-project"
	sum := sha256.Sum256([]byte(token))
	cfg := Config{NASID: strings.Repeat("a", 32), Name: "test-nas", AllowedOrigin: "https://olfox.example", TokenSHA256: hex.EncodeToString(sum[:]), Shares: map[string]string{"media": root}, Services: map[string]string{"sync": "syncthing.service"}}
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return a, token, root
}

func request(t *testing.T, h http.Handler, method, path, token string, body io.Reader, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, body)
	r.Header.Set("Origin", "https://olfox.example")
	r.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestInfoRequiresPairingToken(t *testing.T) {
	a, token, _ := testAgent(t)
	if got := request(t, a.Handler(), "GET", "/v1/info", "wrong", nil, "").Code; got != http.StatusUnauthorized {
		t.Fatalf("wrong token status = %d", got)
	}
	w := request(t, a.Handler(), "GET", "/v1/info", token, nil, "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), strings.Repeat("a", 32)) {
		t.Fatalf("unexpected info response: %d %s", w.Code, w.Body.String())
	}
}

func TestOriginAndSymlinkBoundaries(t *testing.T) {
	a, token, root := testAgent(t)
	r := httptest.NewRequest("GET", "/v1/shares", nil)
	r.Header.Set("Origin", "https://attacker.example")
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("foreign origin status = %d", w.Code)
	}
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("not for NAS browsing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "secret-link")); err != nil {
		t.Skip(err)
	}
	w = request(t, a.Handler(), "GET", "/v1/shares/media/files", token, nil, "")
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "secret-link") {
		t.Fatalf("symlink was exposed: %d %s", w.Code, w.Body.String())
	}
	if _, err := resolvePath(root, "../outside", false); err == nil {
		t.Fatal("path traversal accepted")
	}
	if _, err := resolvePath(root, "secret-link", false); err == nil {
		t.Fatal("symlink traversal accepted")
	}
}

func TestUploadAndNoOverwrite(t *testing.T) {
	a, token, root := testAgent(t)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("hello NAS"))
	_ = mw.WriteField("path", "")
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	w := request(t, a.Handler(), "POST", "/v1/shares/media/upload", token, &body, mw.FormDataContentType())
	if w.Code != http.StatusCreated {
		t.Fatalf("upload failed: %d %s", w.Code, w.Body.String())
	}
	b, err := os.ReadFile(filepath.Join(root, "hello.txt"))
	if err != nil || string(b) != "hello NAS" {
		t.Fatalf("uploaded file mismatch: %q %v", b, err)
	}
	body.Reset()
	mw = multipart.NewWriter(&body)
	part, _ = mw.CreateFormFile("file", "hello.txt")
	_, _ = part.Write([]byte("overwrite"))
	_ = mw.Close()
	w = request(t, a.Handler(), "POST", "/v1/shares/media/upload", token, &body, mw.FormDataContentType())
	if w.Code != http.StatusConflict {
		t.Fatalf("overwrite should be rejected, got %d", w.Code)
	}
}

func TestConfigRejectsUnsafeServicesAndOrigins(t *testing.T) {
	_, _, root := testAgent(t)
	cfg := Config{NASID: strings.Repeat("b", 32), Name: "nas-test", AllowedOrigin: "*", TokenSHA256: strings.Repeat("a", 64), Shares: map[string]string{"media": root}, Services: map[string]string{"any": "/bin/sh"}}
	if err := ValidateConfig(cfg); err == nil {
		t.Fatal("wildcard origin and arbitrary service command accepted")
	}
}

func TestPreflightAllowsPrivateNetworkForConfiguredWebsite(t *testing.T) {
	a, _, _ := testAgent(t)
	r := httptest.NewRequest(http.MethodOptions, "/v1/info", nil)
	r.Header.Set("Origin", "https://olfox.example")
	r.Header.Set("Access-Control-Request-Method", "GET")
	r.Header.Set("Access-Control-Request-Private-Network", "true")
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Private-Network") != "true" {
		t.Fatalf("private-network preflight failed: %d %#v", w.Code, w.Header())
	}
}

func TestConfigRejectsNonAllowlistedServiceCommand(t *testing.T) {
	_, _, root := testAgent(t)
	cfg := Config{NASID: strings.Repeat("b", 32), Name: "nas-test", AllowedOrigin: "https://olfox.example", TokenSHA256: strings.Repeat("a", 64), Shares: map[string]string{"media": root}, Services: map[string]string{"danger": "/bin/sh"}}
	if err := ValidateConfig(cfg); err == nil {
		t.Fatal("arbitrary service command accepted")
	}
}
