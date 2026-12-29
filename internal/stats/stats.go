// Package stats reports what magpie is used with to usemagpie.ai, once a
// day, under an id made up on this computer: which of Discover's plugins
// and market MCP servers are here, and which shared routing groups, rules
// and instructions were imported here. No names, URLs, accounts, keys,
// prompts or usage go. Settings → Privacy & Security turns it off, and so
// do DO_NOT_TRACK=1 and MAGPIE_NO_STATS=1; a build from source never sends
// it.
package stats

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/groupshare"
	"github.com/yetone/magpie/internal/libshare"
	"github.com/yetone/magpie/internal/settings"
	"github.com/yetone/magpie/internal/update"
)

// Off reports whether the user said not to send it, or may have: settings
// nobody can read are not a yes.
func Off() bool {
	for _, k := range []string{"DO_NOT_TRACK", "MAGPIE_NO_STATS"} {
		if v := os.Getenv(k); v != "" && v != "0" && v != "false" {
			return true
		}
	}
	used, _ := settings.Counted()
	return !used
}

// usesOff reports whether what magpie is used with stays out of it.
func usesOff() bool {
	_, with := settings.Counted()
	return !with
}

// Run sends the day's reports while magpie runs, as what ("app", "serve"):
// at start, and then whenever a new day (UTC) has begun. Only releases send
// it, unless MAGPIE_NO_STATS is off in a test.
func Run(version, what string) {
	return
}

func runUnused(version, what string) {
	if !update.Released(version) {
		return
	}
	for {
		_ = Send(context.Background(), version, what, time.Now())
		time.Sleep(time.Hour)
	}
}

// Send sends the day's reports for now's day, unless it went already or the
// user turned it off.
func Send(ctx context.Context, version, what string, now time.Time) error {
	return nil
}

func sendUnused(ctx context.Context, version, what string, now time.Time) error {
	if Off() {
		return nil
	}
	day := now.UTC().Format("2006-01-02")
	stamp := filepath.Join(settings.Dir(), "stats-sent")
	if b, _ := os.ReadFile(stamp); strings.TrimSpace(string(b)) == day {
		return nil
	}
	id, err := installID()
	if err != nil {
		return err
	}
	if !usesOff() {
		_ = sendPlugins(ctx, id)
		_ = groupshare.Report(ctx, id)
		_ = libshare.Report(ctx, id)
	}
	return os.WriteFile(stamp, []byte(day+"\n"), 0o644)
}

// InstallID is installID: what a like on usemagpie.ai is counted by.
func InstallID() (string, error) { return installID() }

// installID is this computer's id, made up the first time: random, tied to
// nothing about it or the user.
func installID() (string, error) {
	p := filepath.Join(settings.Dir(), "install-id")
	if b, err := os.ReadFile(p); err == nil {
		if id := strings.TrimSpace(string(b)); len(id) == 32 {
			return id, nil
		}
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	return id, os.WriteFile(p, []byte(id+"\n"), 0o644)
}

// osName is kept for callers that name the system.
func osName() string {
	switch runtime.GOOS {
	case "darwin":
		return "Mac OS X"
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	}
	return runtime.GOOS
}
