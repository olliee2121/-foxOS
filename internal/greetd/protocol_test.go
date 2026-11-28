package greetd

import (
	"bufio"
	"encoding/base64"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFrames(t *testing.T) {
	var b strings.Builder
	if err := WriteFrame(&b, frame{Type: "create_session", Username: "demo"}); err != nil {
		t.Fatal(err)
	}
	v, err := ReadFrame(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if v.Type != "create_session" || v.Username != "demo" {
		t.Fatalf("unexpected frame: %#v", v)
	}
}

func TestRunPAMExchange(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "greetd.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	serverErr := make(chan error, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer c.Close()
		first, err := ReadFrame(c)
		if err != nil {
			serverErr <- err
			return
		}
		if first.Type != "create_session" || first.Username != "demo" {
			serverErr <- os.ErrInvalid
			return
		}
		if err := WriteFrame(c, frame{Type: "auth_message", AuthMessageType: "secret", AuthMessage: "Password:"}); err != nil {
			serverErr <- err
			return
		}
		answer, err := ReadFrame(c)
		if err != nil {
			serverErr <- err
			return
		}
		if answer.Type != "post_auth_message_response" || answer.Response == nil || *answer.Response != "pw-value" {
			serverErr <- os.ErrInvalid
			return
		}
		if err := WriteFrame(c, frame{Type: "success"}); err != nil {
			serverErr <- err
			return
		}
		start, err := ReadFrame(c)
		if err != nil {
			serverErr <- err
			return
		}
		if start.Type != "start_session" || len(start.Cmd) == 0 || start.Cmd[0] != "/usr/bin/labwc" {
			serverErr <- os.ErrInvalid
			return
		}
		serverErr <- nil
	}()
	var output strings.Builder
	input := base64.StdEncoding.EncodeToString([]byte("pw-value")) + "\n"
	if err := Run(sock, "demo", bufio.NewReader(strings.NewReader(input)), &output); err != nil {
		t.Fatal(err)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "PROMPT\tsecret\t") || !strings.Contains(output.String(), "DONE") {
		t.Fatalf("unexpected bridge events: %q", output.String())
	}
}

func TestFrameRejectsOversize(t *testing.T) {
	var b strings.Builder
	if err := WriteFrame(&b, strings.Repeat("x", MaxFrame)); err == nil {
		t.Fatal("expected oversize frame rejection")
	}
}
