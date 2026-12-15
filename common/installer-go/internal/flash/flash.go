// Package flash handles install mode commands, preflight safety checks,
// logging, sparse-chunk progress parsing, and interactive step execution.
package flash

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
)

// Slot is the target A/B slot written by the installer.
const Slot = "a"

var sparseRe = regexp.MustCompile(`Sending sparse '([^']+)'\s+(\d+)/(\d+)`)

// SparseProgress represents a parsed fastboot sparse transfer chunk.
type SparseProgress struct {
	Partition string
	Current   int
	Total     int
}

// ParseSparseProgress extracts sparse chunk progress from a fastboot output line.
func ParseSparseProgress(line string) (SparseProgress, bool) {
	m := sparseRe.FindStringSubmatch(line)
	if len(m) != 4 {
		return SparseProgress{}, false
	}
	cur, err1 := strconv.Atoi(m[2])
	tot, err2 := strconv.Atoi(m[3])
	if err1 != nil || err2 != nil || tot <= 0 {
		return SparseProgress{}, false
	}
	return SparseProgress{Partition: m[1], Current: cur, Total: tot}, true
}

// ImagePath returns the full path to a distro's built userdata image.
func ImagePath(d core.Distro, root string) string {
	if d.Image == "" {
		return ""
	}
	return filepath.Join(root, d.Image)
}

// ImageBuilt reports whether the distro's built image and SHA256SUMS exist on disk.
func ImageBuilt(d core.Distro, root string) bool {
	if d.Image == "" {
		return false
	}
	img := ImagePath(d, root)
	sums := filepath.Join(filepath.Dir(img), "SHA256SUMS")
	i1, e1 := os.Stat(img)
	i2, e2 := os.Stat(sums)
	return e1 == nil && !i1.IsDir() && e2 == nil && !i2.IsDir()
}

// Commands expands a mode's step templates into executable bash command slices.
func Commands(d core.Distro, mode core.InstallMode, repo, root string) [][]string {
	img := ImagePath(d, root)
	cmds := make([][]string, 0, len(mode.Steps))
	for _, step := range mode.Steps {
		if len(step) == 0 {
			continue
		}
		cmd := make([]string, 0, len(step)+1)
		cmd = append(cmd, "bash", filepath.Join(repo, step[0]))
		for _, arg := range step[1:] {
			cmd = append(cmd, strings.ReplaceAll(arg, "{image}", img))
		}
		cmds = append(cmds, cmd)
	}
	return cmds
}

// ScriptEnv returns the environment variables for executing flash scripts.
func ScriptEnv(dry bool, root string) []string {
	dryVal := "0"
	if dry {
		dryVal = "1"
	}
	env := os.Environ()
	env = append(env,
		"DRY_RUN="+dryVal,
		"FLASH_SLOT="+Slot,
		"RECOVERY_SLOT=none",
		"WORK_ROOT="+root,
	)
	return env
}

// ScriptEnvMap returns key/value overrides (useful for tests and inspection).
func ScriptEnvMap(dry bool, root string) map[string]string {
	dryVal := "0"
	if dry {
		dryVal = "1"
	}
	return map[string]string{
		"DRY_RUN":       dryVal,
		"FLASH_SLOT":    Slot,
		"RECOVERY_SLOT": "none",
		"WORK_ROOT":     root,
	}
}

func modeUsesImage(mode core.InstallMode) bool {
	for _, step := range mode.Steps {
		for _, arg := range step {
			if strings.Contains(arg, "{image}") {
				return true
			}
		}
	}
	return false
}

// Preflight performs all safety checks before a real write to the phone.
func Preflight(d core.Distro, mode core.InstallMode, root string, run core.Runner, onProgress core.ProgressFunc) (bool, []string) {
	if run == nil {
		run = core.RunCmd
	}
	ok, msgs := core.CheckPhone(run)
	if !ok {
		return false, msgs
	}
	battery := core.FastbootVar("battery-soc-ok", run([]string{"fastboot", "getvar", "battery-soc-ok"}))
	if battery == "no" {
		return false, append(msgs, "The battery is too low to flash safely. Charge it first.")
	}
	if battery == "" {
		msgs = append(msgs, "The phone did not report its battery level. Make sure it is well charged.")
	}
	if mode.NeedsSlot {
		slot := core.FastbootVar("current-slot", run([]string{"fastboot", "getvar", "current-slot"}))
		if slot != Slot {
			disp := slot
			if disp == "" {
				disp = "unknown"
			}
			return false, append(msgs, fmt.Sprintf(
				"The active slot is '%s', not '%s'. This mode expects the startup files already on slot %s.",
				disp, Slot, Slot,
			))
		}
	}
	if modeUsesImage(mode) {
		img := ImagePath(d, root)
		sumsPath := filepath.Join(filepath.Dir(img), "SHA256SUMS")
		fi1, err1 := os.Stat(img)
		fi2, err2 := os.Stat(sumsPath)
		if err1 != nil || fi1.IsDir() || err2 != nil || fi2.IsDir() {
			return false, append(msgs, "There is no built image. Choose 'Build the userdata image' first.")
		}
		sums, err := core.ReadSums(sumsPath)
		if err != nil {
			return false, append(msgs, fmt.Sprintf("Cannot read image checksum file: %v", err))
		}
		got, err := core.SHA256File(img, onProgress)
		if err != nil {
			return false, append(msgs, fmt.Sprintf("Cannot read built image: %v", err))
		}
		if sums[filepath.Base(img)] != got {
			return false, append(msgs, fmt.Sprintf("The image does not match its checksum: %s", img))
		}
		msgs = append(msgs, "The built image matches its checksum.")
	}
	return true, msgs
}

// NewLog creates the workshop/logs directory and returns a timestamped log file path.
func NewLog(kind, root string) (string, error) {
	dir := filepath.Join(root, "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("installer-%s-%s.log", kind, time.Now().Format("20060102-150405"))
	return filepath.Join(dir, name), nil
}

// ListLogs returns installer log file paths under workshop/logs newest first.
func ListLogs(root string) []string {
	matches, err := filepath.Glob(filepath.Join(root, "logs", "installer-*.log"))
	if err != nil {
		return nil
	}
	sort.Sort(sort.Reverse(sort.StringSlice(matches)))
	return matches
}

// RunSteps runs each command in sequence with stdout/stderr tee'd to logPath, stopping at first error.
func RunSteps(cmds [][]string, env []string, dry bool, logPath string) int {
	dryVal := "0"
	if dry {
		dryVal = "1"
	}
	for _, cmd := range cmds {
		if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			_, _ = fmt.Fprintf(f, "\n$ DRY_RUN=%s %s\n", dryVal, strings.Join(cmd, " "))
			_ = f.Close()
		}
		args := append([]string{"-c", `set -o pipefail; "$@" 2>&1 | tee -a "$LOG"`, "_"}, cmd...)
		c := exec.Command("bash", args...)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		c.Env = append(append([]string{}, env...), "LOG="+logPath)
		if err := c.Run(); err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				return ee.ExitCode()
			}
			return 1
		}
	}
	return 0
}
