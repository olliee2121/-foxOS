// Package capture provides the small, explicit command adapter used by OM Shell.
package capture

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func outputDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(home, "Pictures", "Screenshots")
	if err := os.MkdirAll(p, 0750); err != nil {
		return "", err
	}
	return p, nil
}

func Screenshot() (string, error) {
	grim, err := exec.LookPath("grim")
	if err != nil {
		return "", errors.New("screenshot backend 'grim' is not installed")
	}
	dir, err := outputDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "OM-Screenshot-"+time.Now().Format("20060102-150405")+".png")
	cmd := exec.Command(grim, path)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("screenshot failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return path, nil
}

func stateDir() (string, error) {
	p := os.Getenv("XDG_RUNTIME_DIR")
	if p == "" {
		return "", errors.New("XDG_RUNTIME_DIR is not set; a logged-in Wayland session is required")
	}
	st, err := os.Stat(p)
	if err != nil || !st.IsDir() {
		return "", errors.New("XDG_RUNTIME_DIR is not a valid directory")
	}
	return filepath.Join(p, "olfoxos"), nil
}

func StartRecording() (string, error) {
	wf, err := exec.LookPath("wf-recorder")
	if err != nil {
		return "", errors.New("screen recording backend 'wf-recorder' is not installed")
	}
	dir, err := outputDir()
	if err != nil {
		return "", err
	}
	runtime, err := stateDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(runtime, 0700); err != nil {
		return "", err
	}
	pidFile := filepath.Join(runtime, "recording.pid")
	if _, err := os.Stat(pidFile); err == nil {
		return "", errors.New("a screen recording is already marked as active; run 'fox-capture stop' first")
	}
	path := filepath.Join(dir, "OM-Recording-"+time.Now().Format("20060102-150405")+".mp4")
	logPath := filepath.Join(runtime, "recording.log")
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	cmd := exec.Command(wf, "--file", path)
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		log.Close()
		return "", err
	}
	_ = log.Close()
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0600); err != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGINT)
		_ = cmd.Process.Release()
		return "", err
	}
	_ = cmd.Process.Release()
	return path, nil
}

func StopRecording() error {
	runtime, err := stateDir()
	if err != nil {
		return err
	}
	pidFile := filepath.Join(runtime, "recording.pid")
	b, err := os.ReadFile(pidFile)
	if err != nil {
		return errors.New("no olfoxOS recording is marked as active")
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 1 {
		return errors.New("recording PID file is invalid; inspect the session log")
	}
	cmdline, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cmdline"))
	if err != nil {
		_ = os.Remove(pidFile)
		return errors.New("recording process is no longer running; stale state cleared")
	}
	if !strings.Contains(strings.ToLower(string(cmdline)), "wf-recorder") {
		return errors.New("refusing to signal a process that is not wf-recorder")
	}
	if err := syscall.Kill(pid, syscall.SIGINT); err != nil {
		return fmt.Errorf("could not stop screen recorder: %w", err)
	}
	_ = os.Remove(pidFile)
	return nil
}
