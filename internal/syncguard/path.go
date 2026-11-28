// Package syncguard constrains cloud sync to one user's data tree. System
// images, system configuration, boot and recovery files are never sync targets.
package syncguard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func inside(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
func ValidateLocal(home, source string, mustExist bool) (string, error) {
	if home == "" || source == "" {
		return "", errors.New("home and source paths are required")
	}
	h, err := filepath.Abs(home)
	if err != nil {
		return "", err
	}
	h, err = filepath.EvalSymlinks(h)
	if err != nil {
		return "", err
	}
	p, err := filepath.Abs(source)
	if err != nil {
		return "", err
	}
	if mustExist {
		p, err = filepath.EvalSymlinks(p)
		if err != nil {
			return "", err
		}
	} else {
		parent, err2 := filepath.EvalSymlinks(filepath.Dir(p))
		if err2 != nil {
			return "", err2
		}
		p = filepath.Join(parent, filepath.Base(p))
	}
	shared := filepath.Join("/data", "shared", filepath.Base(h))
	allowedShared := false
	if p == shared || inside(p, shared) {
		allowedShared = true
	}
	if !inside(p, h) && !allowedShared {
		return "", fmt.Errorf("cloud sync is restricted to this account's home or private shared-data folder")
	}
	if strings.HasPrefix(p, "/etc/") || strings.HasPrefix(p, "/usr/") || strings.HasPrefix(p, "/boot/") || strings.HasPrefix(p, "/recovery/") || strings.HasPrefix(p, "/var/lib/olfoxos/") {
		return "", errors.New("system paths cannot be synchronized")
	}
	if mustExist {
		st, err := os.Stat(p)
		if err != nil {
			return "", err
		}
		if !st.IsDir() {
			return "", errors.New("sync source must be a directory")
		}
	}
	return p, nil
}
func ValidateRemote(remote string) error {
	if remote == "" || strings.HasPrefix(remote, "-") || strings.ContainsAny(remote, " \t\r\n") {
		return errors.New("remote must be a configured rclone remote path")
	}
	colon := strings.IndexByte(remote, ':')
	if colon < 1 {
		return errors.New("remote path must use the encrypted rclone remote syntax name:path")
	}
	name := remote[:colon]
	if !strings.Contains(strings.ToLower(name), "crypt") {
		return errors.New("cloud sync requires an rclone crypt remote so data is encrypted before leaving the device")
	}
	rest := remote[colon+1:]
	for _, part := range strings.Split(strings.ReplaceAll(rest, "\\", "/"), "/") {
		if part == ".." {
			return errors.New("remote path traversal is not allowed")
		}
	}
	return nil
}
