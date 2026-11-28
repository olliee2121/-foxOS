// olfox-mcp-echo is a deliberately small local MCP server for testing the
// olfoxOS connector. It exposes one harmless echo tool over stdio.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

func respond(id json.RawMessage, result any) error {
	payload := map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(id), "result": result}
	return json.NewEncoder(os.Stdout).Encode(payload)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4096), 2<<20)
	for scanner.Scan() {
		var req request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			continue
		}
		if req.ID == nil {
			continue
		} // notifications have no response
		switch req.Method {
		case "server/discover":
			_ = respond(req.ID, map[string]any{"supportedVersions": []string{"2026-07-28"}, "capabilities": map[string]any{"tools": map[string]any{"listChanged": false}}, "instructions": "This is a local echo-only demonstration server."})
		case "tools/list":
			_ = respond(req.ID, map[string]any{"resultType": "complete", "tools": []any{map[string]any{"name": "echo_text", "title": "Echo text", "description": "Return the supplied text unchanged. Does not access files, network or system settings.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string", "description": "Text to echo"}}, "required": []string{"text"}}}}})
		case "tools/call":
			var params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			if json.Unmarshal(req.Params, &params) != nil || params.Name != "echo_text" {
				_ = respond(req.ID, map[string]any{"isError": true, "content": []any{map[string]string{"type": "text", "text": "Unknown tool or invalid arguments"}}})
				continue
			}
			text, _ := params.Arguments["text"].(string)
			if len(text) > 4000 {
				text = text[:4000]
			}
			_ = respond(req.ID, map[string]any{"resultType": "complete", "isError": false, "content": []any{map[string]string{"type": "text", "text": fmt.Sprintf("Echo: %s", text)}}})
		default:
			_ = respond(req.ID, map[string]any{"error": map[string]any{"code": -32601, "message": "Method not found"}})
		}
	}
}
