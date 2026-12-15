// Package scan identifies which OS is currently installed on the Nothing Phone (2a),
// persists/recalls workshop/phone-system.json, and flags install modes by fit.
package scan

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/phone"
)

// SystemOrder defines deterministic display order for system selection menus.
var SystemOrder = []string{
	"nothing-os",
	"android",
	"droidian",
	"sailfish",
	"ubuntu-touch",
	"furios",
	"arch",
}

// Systems maps canonical system IDs to human labels (matching Python scan.SYSTEMS).
var Systems = map[string]string{
	"nothing-os":   "Nothing OS (stock Android)",
	"android":      "another Android system",
	"droidian":     "Droidian",
	"sailfish":     "Sailfish OS",
	"ubuntu-touch": "Ubuntu Touch",
	"furios":       "FuriOS",
	"arch":         "Arch Linux ARM",
}

// Users maps non-default SSH login usernames by system ID.
var Users = map[string]string{
	"sailfish":     "defaultuser",
	"ubuntu-touch": "phablet",
	"arch":         "alarm",
	"furios":       "furios",
}

type markRule struct {
	mark   string
	system string
}

// marks are matched in /etc/os-release, most specific first.
var marks = []markRule{
	{"furios", "furios"},
	{"droidian", "droidian"},
	{"sailfish", "sailfish"},
	{"ubuntu", "ubuntu-touch"},
	{"arch", "arch"},
}

// Result records one read-only scan of the connected phone.
type Result struct {
	Mode   string
	System string
	Detail string
	Guess  []string
	Seen   string
}

type memoryPayload struct {
	System string `json:"system"`
	When   string `json:"when"`
}

// DefaultUser returns the default SSH username for a detected system ID.
func DefaultUser(system string) string {
	if u, ok := Users[system]; ok {
		return u
	}
	return "droidian"
}

// FromRelease identifies a Linux distro from /etc/os-release contents.
func FromRelease(text string) string {
	for _, line := range strings.Split(strings.ToLower(text), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "id=") || strings.HasPrefix(line, "name=") || strings.HasPrefix(line, "pretty_name=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				continue
			}
			val := parts[1]
			for _, rule := range marks {
				if strings.Contains(val, rule.mark) {
					return rule.system
				}
			}
		}
	}
	return ""
}

// FromBanner narrows candidate distros from an OpenSSH server greeting banner.
func FromBanner(banner string) []string {
	if strings.Contains(banner, "Ubuntu") {
		return []string{"ubuntu-touch"}
	}
	if strings.Contains(banner, "Debian") {
		return []string{"droidian", "furios"}
	}
	if strings.HasPrefix(banner, "SSH-") {
		return []string{"sailfish", "arch"}
	}
	return nil
}

// ReadBanner reads up to 200 bytes from the phone's USB SSH banner.
func ReadBanner() string {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(phone.PhoneIP, "22"), 3*time.Second)
	if err != nil {
		return ""
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 200)
	n, _ := conn.Read(buf)
	return strings.TrimSpace(string(buf[:n]))
}

// ReadRelease reads /etc/os-release over SSH using the installer key (never prompts).
func ReadRelease(keyPath string) string {
	if keyPath == "" {
		return ""
	}
	if info, err := os.Stat(keyPath); err != nil || info.IsDir() {
		return ""
	}
	for _, user := range []string{"droidian", "defaultuser", "phablet"} {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		cmd := exec.CommandContext(ctx, "ssh",
			"-i", keyPath,
			"-o", "BatchMode=yes",
			"-o", "ConnectTimeout=5",
			"-o", "StrictHostKeyChecking=no",
			"-o", "UserKnownHostsFile=/dev/null",
			"-o", "LogLevel=ERROR",
			fmt.Sprintf("%s@%s", user, phone.PhoneIP),
			"cat /etc/os-release",
		)
		out, err := cmd.Output()
		cancel()
		if err == nil && len(out) > 0 {
			return string(out)
		}
	}
	return ""
}

// AndroidSystem inspects a running Android system via adb getprop.
func AndroidSystem(run core.Runner) (string, string) {
	if run == nil {
		run = core.RunCmd
	}
	prop := func(name string) string {
		return strings.TrimSpace(run([]string{"adb", "shell", "getprop", name}))
	}
	build := prop("ro.build.display.id")
	release := prop("ro.build.version.release")
	sys := "android"
	if strings.HasPrefix(build, "Pacman-") {
		sys = "nothing-os"
	}
	detail := build
	if release != "" {
		detail = fmt.Sprintf("Android %s, build %s", release, build)
	}
	if release != "" && release != "13" {
		detail += ". Coming from a version newer than Nothing OS 2.6 has not been solved yet"
	}
	return sys, detail
}

// MemoryFile returns workshop/phone-system.json (shared with Python scan.py).
func MemoryFile(root string) string {
	return filepath.Join(root, "phone-system.json")
}

// Remember persists the detected/selected system ID and timestamp.
func Remember(system, root string) error {
	path := MemoryFile(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	payload := memoryPayload{
		System: system,
		When:   time.Now().Format("2006-01-02 15:04"),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

// Recall reads the last remembered system from workshop/phone-system.json.
func Recall(root string) (string, string) {
	raw, err := os.ReadFile(MemoryFile(root))
	if err != nil {
		return "", ""
	}
	var p memoryPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", ""
	}
	if _, ok := Systems[p.System]; !ok {
		return "", ""
	}
	return p.System, p.When
}

// Deps holds injectable probes for Scan.
type Deps struct {
	Run       core.Runner
	Listening phone.ListeningFunc
	Release   func() string
	Banner    func() string
	Root      string
}

func containsStr(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

// Scan probes the connected phone without changing anything.
func Scan(d Deps) Result {
	if d.Run == nil {
		d.Run = core.RunCmd
	}
	res := Result{Mode: phone.Detect(d.Run, d.Listening)}
	if res.Mode == "android" || res.Mode == "recovery" {
		if ok := phone.Is2a(d.Run); ok != nil && !*ok {
			res.Detail = "That device is not a Nothing Phone (2a)"
			return res
		}
	}
	switch res.Mode {
	case "android":
		res.System, res.Detail = AndroidSystem(d.Run)
	case "linux":
		if d.Release != nil {
			res.System = FromRelease(d.Release())
		}
		if res.System == "" && d.Banner != nil {
			res.Guess = FromBanner(d.Banner())
			if len(res.Guess) == 1 {
				res.System = res.Guess[0]
			}
		}
	}
	if res.System != "" {
		if d.Root != "" {
			_ = Remember(res.System, d.Root)
		}
	} else if res.Mode != "several" && d.Root != "" {
		sys, when := Recall(d.Root)
		if sys != "" && (len(res.Guess) == 0 || containsStr(res.Guess, sys)) {
			res.System = sys
			res.Seen = when
		}
	}
	return res
}

// Describe renders a concise one-line summary matching Python scan.describe().
func Describe(res Result) string {
	sys := Systems[res.System]
	if sys != "" && res.Seen != "" {
		sys += fmt.Sprintf(" (last seen %s)", res.Seen)
	}
	if sys == "" {
		if len(res.Guess) > 0 {
			parts := make([]string, 0, len(res.Guess))
			for _, g := range res.Guess {
				if label, ok := Systems[g]; ok {
					parts = append(parts, label)
				}
			}
			sys = "unknown (" + strings.Join(parts, " or ") + ")"
		} else {
			sys = "unknown"
		}
	}
	detail := ""
	if res.Detail != "" {
		detail = ". " + res.Detail
	}
	return fmt.Sprintf("Phone: %s. System: %s%s", res.Mode, sys, detail)
}

// Fit returns "recommended", "not suitable", or "" for mode on the detected system.
func Fit(mode core.InstallMode, system string) string {
	if system == "" {
		return ""
	}
	if containsStr(mode.Recommended, system) {
		return "recommended"
	}
	if containsStr(mode.NotFor, system) {
		return "not suitable"
	}
	return ""
}
