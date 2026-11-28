// olfox-mcp-notes is an optional MCP stdio server with a narrowly scoped
// Notes API. It can only create, list and read notes in the olfoxOS notes dir.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/olliee2121/olfoxos/internal/notes"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

func respond(id json.RawMessage, result any) error {
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(id), "result": result})
}

func toolError(id json.RawMessage, message string) {
	_ = respond(id, map[string]any{"resultType": "complete", "isError": true, "content": []any{map[string]string{"type": "text", "text": message}}})
}

func toolOK(id json.RawMessage, value any) {
	b, _ := json.MarshalIndent(value, "", "  ")
	_ = respond(id, map[string]any{"resultType": "complete", "isError": false, "content": []any{map[string]string{"type": "text", "text": string(b)}}})
}

func main() {
	store, err := notes.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "olfox-mcp-notes:", err)
		os.Exit(1)
	}
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4096), 2<<20)
	for scanner.Scan() {
		var req request
		if json.Unmarshal(scanner.Bytes(), &req) != nil || req.ID == nil {
			continue
		}
		switch req.Method {
		case "server/discover":
			_ = respond(req.ID, map[string]any{
				"supportedVersions": []string{"2026-07-28"},
				"capabilities":      map[string]any{"tools": map[string]any{"listChanged": false}},
				"instructions":      "Notes are stored only under the signed-in user's olfoxOS AI notes directory. No arbitrary path or system command tool is exposed.",
			})
		case "tools/list":
			_ = respond(req.ID, map[string]any{
				"resultType": "complete",
				"tools": []any{
					map[string]any{
						"name": "create_note", "title": "Create a note",
						"description": "Create a private note in the olfoxOS AI notes folder. Does not accept a filesystem path.",
						"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string", "maxLength": 120}, "content": map[string]any{"type": "string", "maxLength": 20480}}, "required": []string{"title", "content"}, "additionalProperties": false},
					},
					map[string]any{
						"name": "list_notes", "title": "List notes",
						"description": "List note titles and IDs in the olfoxOS AI notes folder. Note contents are not included.",
						"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false},
					},
					map[string]any{
						"name": "read_note", "title": "Read a note",
						"description": "Read one note previously listed from the olfoxOS AI notes folder. Accepts only a note ID, not a path.",
						"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"id": map[string]any{"type": "string", "maxLength": 120}}, "required": []string{"id"}, "additionalProperties": false},
					},
				},
			})
		case "tools/call":
			var params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			if json.Unmarshal(req.Params, &params) != nil {
				toolError(req.ID, "Invalid tool call arguments.")
				continue
			}
			switch params.Name {
			case "create_note":
				title, _ := params.Arguments["title"].(string)
				content, _ := params.Arguments["content"].(string)
				n, err := store.Create(title, content)
				if err != nil {
					toolError(req.ID, err.Error())
				} else {
					toolOK(req.ID, map[string]any{"created": true, "id": n.ID, "title": n.Title, "updated_at": n.UpdatedAt})
				}
			case "list_notes":
				list, err := store.List()
				if err != nil {
					toolError(req.ID, err.Error())
				} else {
					toolOK(req.ID, map[string]any{"notes": list})
				}
			case "read_note":
				id, _ := params.Arguments["id"].(string)
				n, err := store.Read(strings.TrimSpace(id))
				if err != nil {
					toolError(req.ID, "Note not found or note ID invalid.")
				} else {
					toolOK(req.ID, n)
				}
			default:
				toolError(req.ID, "Unknown notes tool.")
			}
		default:
			_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "error": map[string]any{"code": -32601, "message": "Method not found"}})
		}
	}
}
