package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type profile struct {
	DisplayName        string    `json:"displayName"`
	RequestedUsername  string    `json:"requestedUsername"`
	Theme              string    `json:"theme"`
	Telemetry          bool      `json:"telemetry"`
	PersonalizedAds    bool      `json:"personalizedAds"`
	AutoUpdate         bool      `json:"autoUpdate"`
	TaskbarAutoHide    bool      `json:"taskbarAutoHide"`
	CloudSync          bool      `json:"cloudSync"`
	SyncSystem         bool      `json:"syncSystem"`
	AutoLockMinutes    int       `json:"autoLockMinutes"`
	Locale             string    `json:"locale"`
	Keyboard           string    `json:"keyboard"`
	TouchMode          string    `json:"touchMode"`
	ReducedMotion      bool      `json:"reducedMotion"`
	BackupReminderDays int       `json:"backupReminderDays"`
	CreatedAt          time.Time `json:"createdAt"`
}

var usernameRE = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

func main() {
	name := flag.String("name", "", "display name")
	username := flag.String("username", "", "preferred username")
	theme := flag.String("theme", "dark", "dark, light or system")
	telemetry := flag.Bool("telemetry", false, "allow optional diagnostic upload")
	ads := flag.Bool("personalized-ads", false, "allow personalized recommendations")
	auto := flag.Bool("auto-update", true, "download signed system updates automatically")
	taskbarAutoHide := flag.Bool("taskbar-auto-hide", true, "automatically hide the taskbar")
	cloudSync := flag.Bool("cloud-sync", false, "opt in to encrypted user-data sync")
	autoLock := flag.Int("auto-lock-minutes", 5, "automatic session lock delay")
	locale := flag.String("locale", "nl_BE.UTF-8", "preferred locale")
	keyboard := flag.String("keyboard", "be", "keyboard layout: be or us")
	touchMode := flag.String("touch-mode", "auto", "touch UI mode: auto, desktop or tablet")
	reducedMotion := flag.Bool("reduced-motion", true, "reduce nonessential animation")
	backupReminderDays := flag.Int("backup-reminder-days", 7, "backup reminder interval: 0 to disable or 1-90 days")
	out := flag.String("out", "", "output profile path")
	flag.Parse()
	u := strings.ToLower(strings.TrimSpace(*username))
	if !usernameRE.MatchString(u) {
		fatal("username must be 1-32 lowercase letters, digits, _ or -, and start with a letter or _")
	}
	if *theme != "dark" && *theme != "light" && *theme != "system" {
		fatal("theme must be dark, light or system")
	}
	if *autoLock < 1 || *autoLock > 60 {
		fatal("auto-lock-minutes must be between 1 and 60")
	}
	if *locale != "nl_BE.UTF-8" && *locale != "en_US.UTF-8" && *locale != "fr_BE.UTF-8" {
		fatal("locale must be nl_BE.UTF-8, en_US.UTF-8 or fr_BE.UTF-8")
	}
	if *keyboard != "be" && *keyboard != "us" {
		fatal("keyboard must be be or us")
	}
	if *touchMode != "auto" && *touchMode != "desktop" && *touchMode != "tablet" {
		fatal("touch-mode must be auto, desktop or tablet")
	}
	if *backupReminderDays < 0 || *backupReminderDays > 90 {
		fatal("backup-reminder-days must be 0 to 90")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fatal(err.Error())
	}
	p := *out
	if p == "" {
		p = filepath.Join(home, ".config", "olfoxos", "profile.json")
	}
	v := profile{DisplayName: strings.TrimSpace(*name), RequestedUsername: u, Theme: *theme, Telemetry: *telemetry, PersonalizedAds: *ads, AutoUpdate: *auto, TaskbarAutoHide: *taskbarAutoHide, CloudSync: *cloudSync, SyncSystem: false, AutoLockMinutes: *autoLock, Locale: *locale, Keyboard: *keyboard, TouchMode: *touchMode, ReducedMotion: *reducedMotion, BackupReminderDays: *backupReminderDays, CreatedAt: time.Now().UTC()}
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		fatal(err.Error())
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fatal(err.Error())
	}
	tmp := p + ".new"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		fatal(err.Error())
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		fatal(err.Error())
	}
	if *out == "" {
		// Create a private shared-folder entry for the account already authenticated
		// by greetd. The preferred username above is metadata, not an account-creation API.
		if current, userErr := user.Current(); userErr == nil {
			sharedRoot := "/data/shared"
			if rootInfo, statErr := os.Stat(sharedRoot); statErr == nil && rootInfo.IsDir() {
				sharedDir := filepath.Join(sharedRoot, current.Username)
				if info, statErr := os.Lstat(sharedDir); os.IsNotExist(statErr) {
					if mkdirErr := os.Mkdir(sharedDir, 0700); mkdirErr != nil {
						fmt.Fprintln(os.Stderr, "fox-firstboot: could not create private shared folder:", mkdirErr)
					}
				} else if statErr == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
					fmt.Fprintln(os.Stderr, "fox-firstboot: private shared-folder path exists but is not a real directory")
				} else if statErr != nil {
					fmt.Fprintln(os.Stderr, "fox-firstboot: inspect private shared folder:", statErr)
				} else if chmodErr := os.Chmod(sharedDir, 0700); chmodErr != nil {
					fmt.Fprintln(os.Stderr, "fox-firstboot: protect private shared folder:", chmodErr)
				}
			}
		}
		marker := filepath.Join(home, ".config", "olfoxos", "setup-complete")
		if err := os.WriteFile(marker, []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0600); err != nil {
			fatal("preferences saved but setup marker could not be written: " + err.Error())
		}
	}
	fmt.Println("First-run preferences saved:", p)
	fmt.Println("Account creation is handled by the system account service, not by this profile helper.")
	fmt.Println("Cloud sync preference is opt-in and applies to user data only; system images are never synchronized.")
}
func fatal(s string) { fmt.Fprintln(os.Stderr, "fox-firstboot:", s); os.Exit(1) }
