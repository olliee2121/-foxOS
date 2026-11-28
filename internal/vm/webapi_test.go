package vm

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func vmRequest(t *testing.T, h http.Handler, method, path, origin, token string, body *bytes.Buffer, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	var input *bytes.Reader
	if body == nil {
		input = bytes.NewReader(nil)
	} else {
		input = bytes.NewReader(body.Bytes())
	}
	r := httptest.NewRequest(method, path, input)
	r.RemoteAddr = "127.0.0.1:54321"
	r.Host = "127.0.0.1:9418"
	r.Header.Set("Origin", origin)
	if token != "" {
		r.Header.Set("X-Olfox-Request", token)
	}
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestWebAPISessionRequiresExactOriginAndLoopback(t *testing.T) {
	m, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewWebAPI(m, "https://olfox.example")
	if err != nil {
		t.Fatal(err)
	}
	h := a.Handler()
	w := vmRequest(t, h, "GET", "/api/v1/session", "https://evil.example", "", nil, "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("foreign origin status=%d", w.Code)
	}
	r := httptest.NewRequest("GET", "/api/v1/session", nil)
	r.RemoteAddr = "192.0.2.12:1000"
	r.Host = "127.0.0.1:9418"
	r.Header.Set("Origin", "https://olfox.example")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("non-loopback status=%d", w.Code)
	}
	w = vmRequest(t, h, "GET", "/api/v1/session", "https://olfox.example", "", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("session status=%d %s", w.Code, w.Body.String())
	}
	var session map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &session); err != nil || len(session["request_token"]) < 32 {
		t.Fatal("no session request token")
	}
}

func TestWebAPIAcceptsOnlySignedISOFile(t *testing.T) {
	m, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewWebAPI(m, "https://olfox.example")
	if err != nil {
		t.Fatal(err)
	}
	// The fixture includes the ISO-9660 primary volume descriptor signature.
	iso := make([]byte, 32774)
	copy(iso[32769:], []byte("CD001"))
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("kind", "installer")
	part, err := mw.CreateFormFile("file", "linux-installer.iso")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(iso)
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	w := vmRequest(t, a.Handler(), http.MethodPost, "/api/v1/media", "https://olfox.example", a.token, &body, mw.FormDataContentType())
	if w.Code != http.StatusCreated {
		t.Fatalf("import status=%d %s", w.Code, w.Body.String())
	}
	var media importedMedia
	if err := json.Unmarshal(w.Body.Bytes(), &media); err != nil {
		t.Fatal(err)
	}
	if media.Kind != "installer" || media.Format != "iso9660" || media.Size != int64(len(iso)) {
		t.Fatalf("unexpected metadata: %+v", media)
	}
	items, err := m.List()
	if err != nil || len(items) != 0 {
		t.Fatalf("import should not create a VM: %v %v", items, err)
	}
	entries, err := os.ReadDir(filepath.Join(m.Root, "media"))
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected data and metadata files: %v %v", entries, err)
	}
}

func TestWebAPIDeniesMissingCSRFAndBadISO(t *testing.T) {
	m, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewWebAPI(m, "https://olfox.example")
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("kind", "installer")
	part, _ := mw.CreateFormFile("file", "fake.iso")
	_, _ = part.Write([]byte("not an ISO"))
	_ = mw.Close()
	w := vmRequest(t, a.Handler(), http.MethodPost, "/api/v1/media", "https://olfox.example", "", &body, mw.FormDataContentType())
	if w.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF status=%d", w.Code)
	}
	body.Reset()
	mw = multipart.NewWriter(&body)
	_ = mw.WriteField("kind", "installer")
	part, _ = mw.CreateFormFile("file", "fake.iso")
	_, _ = part.Write([]byte("not an ISO"))
	_ = mw.Close()
	w = vmRequest(t, a.Handler(), http.MethodPost, "/api/v1/media", "https://olfox.example", a.token, &body, mw.FormDataContentType())
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "signature") {
		t.Fatalf("invalid ISO not rejected: %d %s", w.Code, w.Body.String())
	}
}

func TestWebAPICannotUseRemoteOriginOverPlainHTTP(t *testing.T) {
	m, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewWebAPI(m, "http://olfox.example"); err == nil {
		t.Fatal("non-loopback HTTP origin accepted")
	}
}

func TestWebAPIPreflightAllowsPrivateNetworkOnlyForConfiguredOrigin(t *testing.T) {
	m, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewWebAPI(m, "https://olfox.example")
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodOptions, "/api/v1/media", nil)
	r.RemoteAddr = "127.0.0.1:54321"
	r.Host = "127.0.0.1:9418"
	r.Header.Set("Origin", "https://olfox.example")
	r.Header.Set("Access-Control-Request-Method", "POST")
	r.Header.Set("Access-Control-Request-Private-Network", "true")
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Private-Network") != "true" {
		t.Fatalf("private-network preflight failed: %d %#v", w.Code, w.Header())
	}
}
