package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const currentProtocol = "2026-07-28"
const legacyProtocol = "2025-11-25"

type ServerConfig struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	Enabled bool     `json:"enabled"`
}
type Tool struct {
	Name        string          `json:"name"`
	Title       string          `json:"title,omitempty"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"inputSchema,omitempty"`
}
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string { return fmt.Sprintf("MCP error %d: %s", e.Code, e.Message) }

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}
type Connector struct {
	cfg      ServerConfig
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	lines    chan []byte
	done     chan struct{}
	mu       sync.Mutex
	next     int
	protocol string
	legacy   bool
}

func New(cfg ServerConfig) (*Connector, error) {
	if !cfg.Enabled {
		return nil, fmt.Errorf("MCP server is disabled")
	}
	if os.Geteuid() == 0 {
		return nil, fmt.Errorf("MCP servers must never be launched from a root session")
	}
	if !filepath.IsAbs(cfg.Command) {
		return nil, fmt.Errorf("MCP command must be an absolute path")
	}
	base := strings.ToLower(filepath.Base(cfg.Command))
	for _, bad := range []string{"sudo", "su", "doas", "pkexec", "runuser", "systemd-run"} {
		if base == bad {
			return nil, fmt.Errorf("privilege-management commands cannot be MCP servers")
		}
	}
	st, err := os.Stat(cfg.Command)
	if err != nil {
		return nil, err
	}
	if st.IsDir() || st.Mode()&0111 == 0 {
		return nil, fmt.Errorf("MCP command is not an executable file")
	}
	resolved, err := filepath.EvalSymlinks(cfg.Command)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(resolved, cfg.Args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + homeDir(), "LANG=C.UTF-8"}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := &Connector{cfg: cfg, cmd: cmd, stdin: in, lines: make(chan []byte, 128), done: make(chan struct{}), next: 1, protocol: currentProtocol}
	go c.readLoop(out)
	// Modern MCP is stateless and uses server/discover instead of initialize.
	probeCtx, probeCancel := context.WithTimeout(context.Background(), 3*time.Second)
	discovery, err := c.request(probeCtx, "server/discover", map[string]any{})
	probeCancel()
	if err == nil {
		var d struct {
			SupportedVersions []string `json:"supportedVersions"`
		}
		if json.Unmarshal(discovery, &d) == nil {
			for _, v := range d.SupportedVersions {
				if v == currentProtocol {
					c.protocol = currentProtocol
					return c, nil
				}
			}
		}
		err = fmt.Errorf("MCP server does not advertise a supported modern protocol version")
	}
	// A failed discovery probe is how modern-aware clients detect legacy servers.
	c.legacy = true
	c.protocol = legacyProtocol
	legacyCtx, legacyCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer legacyCancel()
	_, err = c.request(legacyCtx, "initialize", map[string]any{"protocolVersion": legacyProtocol, "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "olfoxOS", "version": "1.2.0-dev"}})
	if err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("MCP discovery/initialization failed: %w", err)
	}
	if err := c.notify("notifications/initialized", map[string]any{}); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func homeDir() string { h, _ := os.UserHomeDir(); return h }
func metadata(version string) map[string]any {
	return map[string]any{"io.modelcontextprotocol/protocolVersion": version, "io.modelcontextprotocol/clientInfo": map[string]any{"name": "olfoxOS", "version": "1.2.0-dev"}, "io.modelcontextprotocol/clientCapabilities": map[string]any{}}
}
func (c *Connector) readLoop(r io.Reader) {
	defer close(c.done)
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for s.Scan() {
		line := append([]byte(nil), s.Bytes()...)
		select {
		case c.lines <- line:
		case <-c.done:
			return
		}
	}
}
func (c *Connector) rpc(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.next
	c.next++
	p := map[string]any{}
	if params != nil {
		if b, e := json.Marshal(params); e == nil {
			_ = json.Unmarshal(b, &p)
		}
	}
	msg := map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": p}
	if !c.legacy {
		msg["_meta"] = metadata(c.protocol)
	}
	b, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	if _, err = c.stdin.Write(append(b, '\n')); err != nil {
		return nil, err
	}
	for {
		select {
		case line, ok := <-c.lines:
			if !ok {
				return nil, fmt.Errorf("MCP server closed stdout")
			}
			var res rpcMessage
			if err := json.Unmarshal(line, &res); err != nil {
				continue
			}
			if string(res.ID) != fmt.Sprint(id) {
				continue
			}
			if res.Error != nil {
				return nil, res.Error
			}
			return res.Result, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-c.done:
			return nil, fmt.Errorf("MCP server exited")
		}
	}
}
func (c *Connector) request(ctx context.Context, method string, params any) (json.RawMessage, error) {
	return c.rpc(ctx, method, params)
}
func (c *Connector) notify(method string, params any) error {
	msg := map[string]any{"jsonrpc": "2.0", "method": method, "params": params}
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = c.stdin.Write(append(b, '\n'))
	return err
}
func (c *Connector) Tools(ctx context.Context) ([]Tool, error) {
	raw, err := c.request(ctx, "tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out struct {
		Tools []Tool `json:"tools"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if len(out.Tools) > 256 {
		return nil, fmt.Errorf("MCP server returned too many tools")
	}
	seen := map[string]bool{}
	for _, t := range out.Tools {
		if t.Name == "" || len(t.Name) > 128 || seen[t.Name] {
			return nil, fmt.Errorf("MCP server returned invalid or duplicate tool name")
		}
		seen[t.Name] = true
	}
	return out.Tools, nil
}
func (c *Connector) Call(ctx context.Context, name string, args map[string]any, approved bool) (json.RawMessage, error) {
	if !approved {
		return nil, fmt.Errorf("tool call requires explicit user approval")
	}
	if name == "" || len(name) > 128 {
		return nil, fmt.Errorf("invalid tool name")
	}
	if len(args) > 64 {
		return nil, fmt.Errorf("too many tool arguments")
	}
	return c.request(ctx, "tools/call", map[string]any{"name": name, "arguments": args})
}
func (c *Connector) Close() error {
	if c == nil {
		return nil
	}
	_ = c.stdin.Close()
	if c.cmd != nil && c.cmd.Process != nil {
		done := make(chan error, 1)
		go func() { done <- c.cmd.Wait() }()
		select {
		case err := <-done:
			return err
		case <-time.After(2 * time.Second):
			_ = c.cmd.Process.Kill()
			return <-done
		}
	}
	return nil
}

type Manager struct {
	mu    sync.Mutex
	items map[string]*Connector
}

func NewManager() *Manager { return &Manager{items: map[string]*Connector{}} }
func (m *Manager) Connect(cfg ServerConfig) ([]Tool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if old := m.items[cfg.ID]; old != nil {
		_ = old.Close()
		delete(m.items, cfg.ID)
	}
	c, err := New(cfg)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tools, err := c.Tools(ctx)
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	m.items[cfg.ID] = c
	return tools, nil
}
func (m *Manager) Call(id, name string, args map[string]any, approved bool) (json.RawMessage, error) {
	m.mu.Lock()
	c := m.items[id]
	m.mu.Unlock()
	if c == nil {
		return nil, fmt.Errorf("MCP server is not connected")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return c.Call(ctx, name, args, approved)
}
func (m *Manager) Disconnect(id string) error {
	m.mu.Lock()
	c := m.items[id]
	delete(m.items, id)
	m.mu.Unlock()
	if c == nil {
		return nil
	}
	return c.Close()
}
func (m *Manager) Close() {
	m.mu.Lock()
	items := m.items
	m.items = map[string]*Connector{}
	m.mu.Unlock()
	for _, c := range items {
		_ = c.Close()
	}
}
