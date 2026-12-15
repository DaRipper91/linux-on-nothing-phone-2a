// Package firstboot monitors a phone's first boot over USB, runs hardware checks
// via SSH, and scrubs sensitive identifiers before saving shareable reports.
package firstboot

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/phone"
)

var (
	macRe    = regexp.MustCompile(`\b(?:[0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}\b`)
	imeiRe   = regexp.MustCompile(`\b\d{14,16}\b`)
	serialRe = regexp.MustCompile(`(?i)(serialno[=:]\s*)\S+`)
	ipv4Re   = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
)

// KeyPath returns the installer's dedicated Ed25519 private key path (workshop/installer_key).
func KeyPath(root string) string {
	return filepath.Join(root, "installer_key")
}

// EnsureKey creates workshop/installer_key (and .pub) if it does not already exist.
func EnsureKey(root string) (string, error) {
	key := KeyPath(root)
	if info, err := os.Stat(key); err == nil && !info.IsDir() {
		return key, nil
	}
	if err := os.MkdirAll(filepath.Dir(key), 0o755); err != nil {
		return "", err
	}
	cmd := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "n2a-installer", "-f", key)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("ssh-keygen failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return key, nil
}

// Listening reports whether host:port accepts a TCP connection within 3 seconds.
func Listening(host string, port int) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, fmt.Sprintf("%d", port)), 3*time.Second)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// Scrub removes MAC addresses, 14-16 digit numbers (IMEI), serialno values, and non-USB IPs.
func Scrub(text string) string {
	text = macRe.ReplaceAllString(text, "<mac>")
	text = imeiRe.ReplaceAllString(text, "<number>")
	text = serialRe.ReplaceAllString(text, "${1}<serial>")
	text = ipv4Re.ReplaceAllStringFunc(text, func(ip string) string {
		if strings.HasPrefix(ip, "10.15.19.") || strings.HasPrefix(ip, "127.0.") {
			return ip
		}
		return "<ip>"
	})
	return text
}

// CheckPhoneSystem runs common/installer/phone_checks.sh over SSH and returns (ok, scrubbedOutput).
func CheckPhoneSystem(repo, root string) (bool, string) {
	scriptPath := filepath.Join(repo, "common", "installer", "phone_checks.sh")
	script, err := os.ReadFile(scriptPath)
	if err != nil {
		return false, fmt.Sprintf("Cannot read phone_checks.sh: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ssh",
		"-i", KeyPath(root),
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=8",
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
		fmt.Sprintf("droidian@%s", phone.PhoneIP),
		"sh -s",
	)
	cmd.Stdin = bytes.NewReader(script)
	out, runErr := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return false, "The check did not finish: timed out after 120s"
	}
	if runErr != nil && len(out) == 0 {
		return false, fmt.Sprintf("The check did not finish: %v", runErr)
	}
	return runErr == nil, Scrub(string(out))
}

// GrowSystem uploads common/installer/grow-system.py to the phone and runs it interactively via sudo.
func GrowSystem(repo, root, size string) bool {
	scriptPath := filepath.Join(repo, "common", "installer", "grow-system.py")
	script, err := os.ReadFile(scriptPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot read grow-system.py: %v\n", err)
		return false
	}
	baseSSH := []string{
		"ssh", "-i", KeyPath(root),
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
	}
	target := fmt.Sprintf("droidian@%s", phone.PhoneIP)
	upload := exec.Command(baseSSH[0], append(append([]string{}, baseSSH[1:]...), target, "cat > .n2a-grow.py")...)
	upload.Stdin = bytes.NewReader(script)
	upload.Stdout = os.Stdout
	upload.Stderr = os.Stderr
	if err := upload.Run(); err != nil {
		return false
	}
	remoteCmd := "sudo python3 -I .n2a-grow.py"
	if strings.TrimSpace(size) != "" {
		remoteCmd += " " + strings.TrimSpace(size)
	}
	remoteCmd += "; r=$?; rm -f .n2a-grow.py; exit $r"
	runArgs := append(append([]string{}, baseSSH[1:]...), "-t", target, remoteCmd)
	runCmd := exec.Command(baseSSH[0], runArgs...)
	runCmd.Stdin = os.Stdin
	runCmd.Stdout = os.Stdout
	runCmd.Stderr = os.Stderr
	return runCmd.Run() == nil
}

// WatchStatus describes one tick of the first-boot watcher for TUI progress rendering.
type WatchStatus struct {
	State   string // "waiting", "rescue", "ssh", "timeout"
	Message string
	Elapsed time.Duration
	Total   time.Duration
}

// Watch polls USB SSH (port 22) and Rescue Telnet (port 23) until SSH answers or timeout expires.
func Watch(
	ctx context.Context,
	total time.Duration,
	listening phone.ListeningFunc,
	onStatus func(WatchStatus),
	sleep func(time.Duration),
	now func() time.Time,
) bool {
	if listening == nil {
		listening = Listening
	}
	if sleep == nil {
		sleep = time.Sleep
	}
	if now == nil {
		now = time.Now
	}
	start := now()
	end := start.Add(total)
	lastState := ""
	for {
		if ctx != nil && ctx.Err() != nil {
			return false
		}
		elapsed := now().Sub(start)
		if listening(phone.PhoneIP, 22) {
			if onStatus != nil {
				onStatus(WatchStatus{State: "ssh", Message: "SSH answers.", Elapsed: elapsed, Total: total})
			}
			return true
		}
		state := "waiting"
		msg := "Waiting (the phone restarts itself twice; SSH comes last)."
		if listening(phone.RescueIP, 23) {
			state = "rescue"
			msg = fmt.Sprintf("The startup image could not boot. Its shell is at: telnet %s", phone.RescueIP)
		}
		if onStatus != nil {
			if state != lastState || true {
				onStatus(WatchStatus{State: state, Message: msg, Elapsed: elapsed, Total: total})
			}
		}
		lastState = state
		if !now().Before(end) {
			break
		}
		sleep(5 * time.Second)
	}
	if onStatus != nil {
		onStatus(WatchStatus{
			State:   "timeout",
			Message: "Gave up waiting. Note what the screen shows.",
			Elapsed: total,
			Total:   total,
		})
	}
	return false
}
