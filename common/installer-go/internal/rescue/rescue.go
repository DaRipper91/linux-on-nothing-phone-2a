// Package rescue provides crash-log collection and scrubbed bug-report bundling
// for troubleshooting Nothing Phone (2a) Linux bring-up issues safely.
package rescue

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/firstboot"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/flash"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/phone"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/scan"
)

// PullCrashLogs collects pstore / kernel errors from a running Linux phone over SSH,
// scrubs sensitive identifiers, and saves them to workshop/logs/installer-crash-*.log.
func PullCrashLogs(root string) (string, []string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	remote := strings.Join([]string{
		"echo '=== uname ==='; uname -a",
		"echo '=== pstore ==='; ls -la /sys/fs/pstore 2>&1; tail -n 120 /sys/fs/pstore/* 2>/dev/null || echo 'no pstore files'",
		"echo '=== journalctl -b -p err ==='; journalctl -b -p err --no-pager 2>/dev/null | tail -n 80 || true",
		"echo '=== dmesg tail ==='; dmesg 2>/dev/null | tail -n 80 || true",
	}, "; ")
	cmd := exec.CommandContext(ctx, "ssh",
		"-i", firstboot.KeyPath(root),
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=8",
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
		fmt.Sprintf("droidian@%s", phone.PhoneIP),
		remote,
	)
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return "", nil, fmt.Errorf("SSH crash log pull failed: %w", err)
	}
	scrubbed := firstboot.Scrub(string(out))
	logPath, lerr := flash.NewLog("crash", root)
	if lerr != nil {
		return "", nil, lerr
	}
	if werr := os.WriteFile(logPath, []byte(scrubbed), 0o644); werr != nil {
		return "", nil, werr
	}
	lines := append([]string{"Saved scrubbed crash log: " + logPath, ""}, strings.Split(scrubbed, "\n")...)
	return logPath, lines, nil
}

// ExportBugReport creates a single scrubbed bug-report file in workshop/logs/
// combining host tools, disk free, remembered phone system, and recent installer logs.
func ExportBugReport(repo, root string) (string, []string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "# Nothing Phone (2a) Installer Bug Report\n")
	fmt.Fprintf(&b, "Generated: %s\n\n", time.Now().Format(time.RFC3339))

	fmt.Fprintf(&b, "## Host Tools\n")
	for _, tc := range core.CheckTools(nil, nil) {
		st := "MISSING"
		if tc.Found {
			st = "found"
		}
		fmt.Fprintf(&b, "- %s: %s\n", tc.Name, st)
	}
	if freeGB, err := core.DiskFreeGB(root); err == nil {
		fmt.Fprintf(&b, "- disk free under workshop: %.1f GiB\n", freeGB)
	}

	fmt.Fprintf(&b, "\n## Remembered Phone System\n")
	sys, when := scan.Recall(root)
	if sys != "" {
		fmt.Fprintf(&b, "- %s (%s) last seen %s\n", sys, scan.Systems[sys], when)
	} else {
		fmt.Fprintf(&b, "- none recorded\n")
	}

	fmt.Fprintf(&b, "\n## Recent Installer Logs (scrubbed, up to 3 newest)\n")
	logs := flash.ListLogs(root)
	limit := min(3, len(logs))
	if limit == 0 {
		fmt.Fprintf(&b, "(no installer logs found)\n")
	}
	for i := 0; i < limit; i++ {
		raw, err := os.ReadFile(logs[i])
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "\n### %s\n", filepath.Base(logs[i]))
		text := string(raw)
		if len(text) > 16000 {
			text = "...(truncated)...\n" + text[len(text)-16000:]
		}
		b.WriteString(text)
		if !strings.HasSuffix(text, "\n") {
			b.WriteByte('\n')
		}
	}

	scrubbed := firstboot.Scrub(b.String())
	outDir := filepath.Join(root, "logs")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", nil, err
	}
	outPath := filepath.Join(outDir, fmt.Sprintf("bug-report-%s.txt", time.Now().Format("20060102-150405")))
	if err := os.WriteFile(outPath, []byte(scrubbed), 0o644); err != nil {
		return "", nil, err
	}
	summary := []string{
		"Scrubbed bug report created (MAC, IMEI, serialno, and non-USB IPs stripped):",
		"  " + outPath,
		"",
		"Review it once for Wi-Fi SSIDs or custom usernames before posting to XDA or GitHub.",
	}
	return outPath, summary, nil
}
