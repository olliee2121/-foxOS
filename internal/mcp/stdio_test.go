package mcp

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestModernRequestIncludesMetadata(t *testing.T) {
	clientRead, serverWrite := io.Pipe()
	serverRead, clientWrite := io.Pipe()
	c := &Connector{stdin: clientWrite, lines: make(chan []byte, 2), done: make(chan struct{}), next: 1, protocol: currentProtocol}
	go func() {
		defer serverWrite.Close()
		buf := make([]byte, 8192)
		n, _ := serverRead.Read(buf)
		var req map[string]any
		if err := json.Unmarshal(buf[:n], &req); err != nil {
			return
		}
		meta, ok := req["_meta"].(map[string]any)
		if !ok {
			return
		}
		if meta["io.modelcontextprotocol/protocolVersion"] != currentProtocol {
			return
		}
		id := req["id"]
		response, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"supportedVersions": []string{currentProtocol}}})
		_, _ = serverWrite.Write(append(response, '\n'))
	}()
	go func() {
		reader := make([]byte, 4096)
		n, _ := clientRead.Read(reader)
		if n > 0 {
			c.lines <- append([]byte(nil), reader[:n]...)
		}
	}()
	ctx := context.Background()
	result, err := c.request(ctx, "server/discover", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(result), currentProtocol) {
		t.Fatalf("unexpected discovery %s", result)
	}
}
func TestToolCallNeedsApproval(t *testing.T) {
	c := &Connector{}
	if _, err := c.Call(context.Background(), "delete", nil, false); err == nil || !strings.Contains(err.Error(), "approval") {
		t.Fatalf("expected approval error, got %v", err)
	}
}
