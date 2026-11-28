// Package greetd implements the greetd greeter IPC framing and a small session bridge.
package greetd

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"
)

const MaxFrame = 1 << 20

type frame struct {
	Type            string   `json:"type"`
	Username        string   `json:"username,omitempty"`
	Response        *string  `json:"response,omitempty"`
	Cmd             []string `json:"cmd,omitempty"`
	Env             []string `json:"env,omitempty"`
	AuthMessageType string   `json:"auth_message_type,omitempty"`
	AuthMessage     string   `json:"auth_message,omitempty"`
	ErrorType       string   `json:"error_type,omitempty"`
	Description     string   `json:"description,omitempty"`
}

func WriteFrame(w io.Writer, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(b) == 0 || len(b) > MaxFrame {
		return fmt.Errorf("greetd frame size outside allowed range")
	}
	var size [4]byte
	binary.LittleEndian.PutUint32(size[:], uint32(len(b)))
	if err := writeAll(w, size[:]); err != nil {
		return err
	}
	return writeAll(w, b)
}

func writeAll(w io.Writer, b []byte) error {
	for len(b) > 0 {
		n, err := w.Write(b)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		b = b[n:]
	}
	return nil
}

func ReadFrame(r io.Reader) (frame, error) {
	var size [4]byte
	if _, err := io.ReadFull(r, size[:]); err != nil {
		return frame{}, err
	}
	n := binary.LittleEndian.Uint32(size[:])
	if n == 0 || n > MaxFrame {
		return frame{}, fmt.Errorf("invalid greetd frame size %d", n)
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return frame{}, err
	}
	var v frame
	if err := json.Unmarshal(b, &v); err != nil {
		return frame{}, err
	}
	return v, nil
}

func emit(w io.Writer, kind, subtype, message string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(message))
	line := kind
	if subtype != "" {
		line += "\t" + subtype
	}
	line += "\t" + encoded + "\n"
	_, err := io.WriteString(w, line)
	return err
}

// Run keeps the greetd socket alive for the complete PAM exchange. The greeter
// protocol is line-oriented: the UI sends the username as the first line and
// base64-encoded prompt responses thereafter. Passwords are never command args.
func Run(socketPath, username string, input io.Reader, output io.Writer) error {
	if strings.TrimSpace(username) == "" {
		return errors.New("username is required")
	}
	if socketPath == "" {
		socketPath = os.Getenv("GREETD_SOCK")
	}
	if socketPath == "" {
		return errors.New("GREETD_SOCK is not set")
	}
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.Dial("unix", socketPath)
	if err != nil {
		return fmt.Errorf("connect to greetd: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Minute))
	if err := WriteFrame(conn, frame{Type: "create_session", Username: username}); err != nil {
		return err
	}
	responses := bufio.NewReaderSize(input, 64*1024)
	for {
		reply, err := ReadFrame(conn)
		if err != nil {
			return fmt.Errorf("read greetd response: %w", err)
		}
		switch reply.Type {
		case "auth_message":
			t := reply.AuthMessageType
			if t != "visible" && t != "secret" && t != "info" && t != "error" {
				return fmt.Errorf("unknown PAM prompt type %q", t)
			}
			if err := emit(output, "PROMPT", t, reply.AuthMessage); err != nil {
				return err
			}
			var response *string
			if t == "info" || t == "error" {
				blank := ""
				response = &blank
			} else {
				line, err := responses.ReadString('\n')
				if err != nil {
					return fmt.Errorf("read greeter response: %w", err)
				}
				b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(line))
				if err != nil {
					return errors.New("greeter response is not valid base64")
				}
				text := string(b)
				for i := range b {
					b[i] = 0
				}
				response = &text
			}
			if err := WriteFrame(conn, frame{Type: "post_auth_message_response", Response: response}); err != nil {
				return err
			}
		case "success":
			err := WriteFrame(conn, frame{Type: "start_session", Cmd: []string{"/usr/bin/labwc"}, Env: []string{"XDG_SESSION_TYPE=wayland", "XDG_SESSION_DESKTOP=olfoxos", "XDG_CURRENT_DESKTOP=olfoxOS"}})
			if err != nil {
				return err
			}
			if err := emit(output, "DONE", "", ""); err != nil {
				return err
			}
			return nil
		case "error":
			msg := reply.Description
			if reply.ErrorType != "" {
				msg = reply.ErrorType + ": " + msg
			}
			_ = emit(output, "ERROR", reply.ErrorType, msg)
			return fmt.Errorf("greetd: %s", msg)
		default:
			return fmt.Errorf("unexpected greetd response type %q", reply.Type)
		}
	}
}
