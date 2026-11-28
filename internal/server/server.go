package server

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/olliee2121/olfoxos/internal/ai"
	"github.com/olliee2121/olfoxos/internal/config"
	"github.com/olliee2121/olfoxos/internal/mcp"
)

// Version is set by release builds with -ldflags. Local builds report "development".
var Version = "development"

//go:embed web/*
var web embed.FS

type KeyStore interface {
	Store(string, string) error
	Get(string) (string, error)
	Delete(string) error
	Has(string) bool
}
type API struct {
	mu             sync.RWMutex
	settings       config.Settings
	keys           KeyStore
	mcp            *mcp.Manager
	connectedTools map[string][]mcp.Tool
	csrf           string
}

func New(settings config.Settings, keys KeyStore) *API {
	if settings.SchemaVersion == 0 {
		settings = config.Defaults()
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("secure random source unavailable: " + err.Error())
	}
	return &API{settings: settings, keys: keys, mcp: mcp.NewManager(), connectedTools: map[string][]mcp.Tool{}, csrf: hex.EncodeToString(b)}
}
func (a *API) Close() { a.mcp.Close() }

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ai/", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("GET /ai/", a.page("web/ai.html"))
	mux.HandleFunc("GET /settings/", a.page("web/settings.html"))
	mux.HandleFunc("GET /mcp/", a.page("web/mcp.html"))
	mux.HandleFunc("GET /models/", a.page("web/models.html"))
	mux.HandleFunc("GET /privacy/", a.page("web/privacy.html"))
	mux.HandleFunc("GET /help/", a.page("web/help.html"))
	mux.HandleFunc("GET /about/", a.page("web/about.html"))
	mux.HandleFunc("GET /app.js", a.asset("web/app.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /styles.css", a.asset("web/styles.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /api/v1/session", a.session)
	mux.HandleFunc("GET /api/v1/status", a.status)
	mux.HandleFunc("GET /api/v1/settings", a.getSettings)
	mux.HandleFunc("PUT /api/v1/settings", a.putSettings)
	mux.HandleFunc("GET /api/v1/models", a.models)
	mux.HandleFunc("POST /api/v1/models/pull", a.pullModel)
	mux.HandleFunc("POST /api/v1/chat", a.chat)
	mux.HandleFunc("GET /api/v1/providers", a.providers)
	mux.HandleFunc("PUT /api/v1/keys/{provider}", a.putKey)
	mux.HandleFunc("DELETE /api/v1/keys/{provider}", a.deleteKey)
	mux.HandleFunc("GET /api/v1/mcp/servers", a.listMCP)
	mux.HandleFunc("POST /api/v1/mcp/servers", a.addMCP)
	mux.HandleFunc("POST /api/v1/mcp/servers/{id}/connect", a.connectMCP)
	mux.HandleFunc("GET /api/v1/mcp/servers/{id}/tools", a.mcpTools)
	mux.HandleFunc("POST /api/v1/mcp/servers/{id}/tools/{name}/call", a.callMCP)
	mux.HandleFunc("DELETE /api/v1/mcp/servers/{id}", a.deleteMCP)
	return a.securityHeaders(a.loopbackOnly(a.csrfGuard(mux)))
}

func (a *API) page(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := web.ReadFile(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	}
}
func (a *API) asset(path, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := web.ReadFile(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	}
}
func (a *API) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
func isLoopbackHost(value string) bool {
	host := value
	if h, _, err := net.SplitHostPort(value); err == nil {
		host = h
	} else {
		host = strings.Trim(value, "[]")
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
func (a *API) loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
			http.Error(w, "olfoxOS AI accepts loopback connections only", http.StatusForbidden)
			return
		}
		if r.Host != "" && !isLoopbackHost(r.Host) {
			http.Error(w, "loopback Host header required", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, e := url.Parse(origin)
			if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host != r.Host {
				http.Error(w, "cross-origin request blocked", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
func (a *API) csrfGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1/") && r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
			if r.Header.Get("X-Olfox-Request") != a.csrf {
				http.Error(w, "missing or invalid local request token", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
func decode(w http.ResponseWriter, r *http.Request, out any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return fmt.Errorf("Content-Type must be application/json")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("request must contain one JSON value")
	}
	return nil
}
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, err error) {
	jsonOut(w, status, map[string]string{"error": err.Error()})
}
func (a *API) current() config.Settings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	s := a.settings
	s.MCPServers = append([]config.MCPServer(nil), a.settings.MCPServers...)
	for i := range s.MCPServers {
		s.MCPServers[i].Args = append([]string(nil), s.MCPServers[i].Args...)
	}
	return s
}
func (a *API) session(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, 200, map[string]string{"request_token": a.csrf})
}
func (a *API) status(w http.ResponseWriter, r *http.Request) {
	s := a.current()
	c, err := ai.NewClient(s.OllamaURL)
	ollama := map[string]any{"available": false, "url": s.OllamaURL, "models": 0}
	if err == nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		models, e := c.Models(ctx)
		cancel()
		if e == nil {
			ollama["available"] = true
			ollama["models"] = len(models)
		} else {
			ollama["message"] = "Ollama is not responding. Start the local Ollama service."
		}
	}
	jsonOut(w, 200, map[string]any{"app": "olfoxOS AI", "version": Version, "ollama": ollama, "secret_service_available": a.keys != nil, "mcp_configured": len(s.MCPServers), "default_provider": s.DefaultProvider, "permissions": "unprivileged user session; MCP tool calls require per-call user confirmation"})
}
func (a *API) getSettings(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, a.current()) }
func (a *API) putSettings(w http.ResponseWriter, r *http.Request) {
	var s config.Settings
	if err := decode(w, r, &s); err != nil {
		fail(w, 400, err)
		return
	}
	if s.OllamaURL == "" {
		s.OllamaURL = "http://127.0.0.1:11434"
	}
	if err := config.Validate(s); err != nil {
		fail(w, 400, err)
		return
	}
	if err := config.Save(s); err != nil {
		fail(w, 500, err)
		return
	}
	a.mu.Lock()
	a.settings = s
	a.mu.Unlock()
	jsonOut(w, 200, map[string]any{"saved": true, "settings": s})
}
func (a *API) models(w http.ResponseWriter, r *http.Request) {
	s := a.current()
	if p := r.URL.Query().Get("provider"); p != "" && p != "local" {
		fail(w, 400, fmt.Errorf("cloud model discovery is unavailable; enter the provider's model ID manually"))
		return
	}
	c, err := ai.NewClient(s.OllamaURL)
	if err != nil {
		fail(w, 400, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	models, err := c.Models(ctx)
	if err != nil {
		fail(w, 503, fmt.Errorf("local Ollama is unavailable: %w", err))
		return
	}
	jsonOut(w, 200, map[string]any{"models": models})
}
func (a *API) pullModel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model string `json:"model"`
	}
	if err := decode(w, r, &req); err != nil {
		fail(w, 400, err)
		return
	}
	s := a.current()
	c, err := ai.NewClient(s.OllamaURL)
	if err != nil {
		fail(w, 400, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Hour)
	defer cancel()
	var latest ai.PullProgress
	err = c.Pull(ctx, req.Model, func(p ai.PullProgress) { latest = p })
	if err != nil {
		fail(w, 502, err)
		return
	}
	jsonOut(w, 200, map[string]any{"pulled": true, "model": req.Model, "last_progress": latest})
}
func (a *API) chat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string       `json:"provider"`
		Model    string       `json:"model"`
		Messages []ai.Message `json:"messages"`
	}
	if err := decode(w, r, &req); err != nil {
		fail(w, 400, err)
		return
	}
	s := a.current()
	if req.Provider == "" {
		req.Provider = s.DefaultProvider
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Minute)
	defer cancel()
	var result ai.ChatResult
	var err error
	if req.Provider == "local" {
		c, e := ai.NewClient(s.OllamaURL)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, err = c.Chat(ctx, req.Model, req.Messages)
	} else {
		if a.keys == nil {
			fail(w, 503, errors.New("desktop Secret Service is unavailable; cloud keys cannot be stored safely"))
			return
		}
		result, err = ai.NewCloudClient(a.keys).Chat(ctx, req.Provider, req.Model, req.Messages)
	}
	if err != nil {
		fail(w, 502, err)
		return
	}
	jsonOut(w, 200, result)
}
func (a *API) providers(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"local": map[string]any{"available": true, "key_saved": false}, "openai": map[string]any{"key_saved": false}, "anthropic": map[string]any{"key_saved": false}, "ollama-cloud": map[string]any{"key_saved": false}}
	for _, p := range []string{"openai", "anthropic", "ollama-cloud"} {
		saved := a.keys != nil && a.keys.Has(p)
		out[p] = map[string]any{"key_saved": saved}
	}
	jsonOut(w, 200, out)
}
func (a *API) putKey(w http.ResponseWriter, r *http.Request) {
	if a.keys == nil {
		fail(w, 503, errors.New("desktop Secret Service unavailable; keys are not written to ordinary files"))
		return
	}
	var req struct {
		Key string `json:"key"`
	}
	if err := decode(w, r, &req); err != nil {
		fail(w, 400, err)
		return
	}
	p := r.PathValue("provider")
	if err := a.keys.Store(p, req.Key); err != nil {
		fail(w, 400, err)
		return
	}
	jsonOut(w, 200, map[string]bool{"saved": true})
}
func (a *API) deleteKey(w http.ResponseWriter, r *http.Request) {
	if a.keys == nil {
		fail(w, 503, errors.New("desktop Secret Service unavailable"))
		return
	}
	if err := a.keys.Delete(r.PathValue("provider")); err != nil {
		fail(w, 400, err)
		return
	}
	jsonOut(w, 200, map[string]bool{"deleted": true})
}
func (a *API) listMCP(w http.ResponseWriter, r *http.Request) {
	s := a.current()
	jsonOut(w, 200, map[string]any{"servers": s.MCPServers})
}
func (a *API) addMCP(w http.ResponseWriter, r *http.Request) {
	var m config.MCPServer
	if err := decode(w, r, &m); err != nil {
		fail(w, 400, err)
		return
	}
	if m.ID == "" {
		fail(w, 400, fmt.Errorf("server id is required"))
		return
	}
	s := a.current()
	found := false
	for i := range s.MCPServers {
		if s.MCPServers[i].ID == m.ID {
			s.MCPServers[i] = m
			found = true
			break
		}
	}
	if !found {
		s.MCPServers = append(s.MCPServers, m)
	}
	if err := config.Validate(s); err != nil {
		fail(w, 400, err)
		return
	}
	if err := config.Save(s); err != nil {
		fail(w, 500, err)
		return
	}
	a.mu.Lock()
	a.settings = s
	a.mu.Unlock()
	jsonOut(w, 201, map[string]any{"saved": true, "server": m})
}
func (a *API) findMCP(id string) (config.MCPServer, bool) {
	s := a.current()
	for _, m := range s.MCPServers {
		if m.ID == id {
			return m, true
		}
	}
	return config.MCPServer{}, false
}
func (a *API) connectMCP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	m, ok := a.findMCP(id)
	if !ok {
		fail(w, 404, fmt.Errorf("MCP server not configured"))
		return
	}
	tools, err := a.mcp.Connect(mcp.ServerConfig{ID: m.ID, Name: m.Name, Command: m.Command, Args: m.Args, Enabled: m.Enabled})
	if err != nil {
		fail(w, 502, err)
		return
	}
	a.mu.Lock()
	a.connectedTools[id] = tools
	a.mu.Unlock()
	jsonOut(w, 200, map[string]any{"connected": true, "tools": tools, "notice": "Review each tool and its arguments. Every tool call requires a separate confirmation. The server runs as your normal user, not root."})
}
func (a *API) mcpTools(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a.mu.RLock()
	tools, ok := a.connectedTools[id]
	a.mu.RUnlock()
	if !ok {
		fail(w, 404, fmt.Errorf("MCP server is not connected"))
		return
	}
	jsonOut(w, 200, map[string]any{"tools": tools})
}
func (a *API) callMCP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Arguments map[string]any `json:"arguments"`
		Approved  bool           `json:"approved"`
	}
	if err := decode(w, r, &req); err != nil {
		fail(w, 400, err)
		return
	}
	if !req.Approved {
		fail(w, 403, fmt.Errorf("the user must approve this tool call"))
		return
	}
	id, name := r.PathValue("id"), r.PathValue("name")
	a.mu.RLock()
	tools := a.connectedTools[id]
	a.mu.RUnlock()
	found := false
	for _, t := range tools {
		if t.Name == name {
			found = true
			break
		}
	}
	if !found {
		fail(w, 404, fmt.Errorf("tool is not in the server's advertised tool list"))
		return
	}
	result, err := a.mcp.Call(id, name, req.Arguments, true)
	if err != nil {
		fail(w, 502, err)
		return
	}
	jsonOut(w, 200, map[string]any{"result": json.RawMessage(result)})
}
func (a *API) deleteMCP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = a.mcp.Disconnect(id)
	a.mu.Lock()
	s := a.settings
	out := s.MCPServers[:0]
	for _, m := range s.MCPServers {
		if m.ID != id {
			out = append(out, m)
		}
	}
	s.MCPServers = out
	delete(a.connectedTools, id)
	a.mu.Unlock()
	if err := config.Save(s); err != nil {
		fail(w, 500, err)
		return
	}
	jsonOut(w, 200, map[string]bool{"deleted": true})
}

func ListenAddress(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("olfoxOS AI must bind to loopback only")
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("invalid TCP port")
	}
	return nil
}
