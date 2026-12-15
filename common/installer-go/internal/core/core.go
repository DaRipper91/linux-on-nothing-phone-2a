// Package core implements read-only host, phone, manifest, and checksum checks
// behind the Nothing Phone (2a) Linux installer.
package core

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

const (
	// Product is the fastboot product name for the Nothing Phone (2a) ("pacman").
	Product = "k6886v1_64"
	// MinBuildFreeGB is the recommended free space in workshop/ before building userdata.
	MinBuildFreeGB = 18.0
)

// RequiredTools lists host utilities needed to inspect, build, and flash images.
var RequiredTools = []string{"adb", "fastboot", "img2simg", "mke2fs"}

// Runner executes a command and returns combined stdout+stderr output.
type Runner func(cmd []string) string

// ProgressFunc receives byte progress during file hashing.
type ProgressFunc func(file string, done, total int64)

// FileGroup describes a checksummed set of files under workshop/.
type FileGroup struct {
	Label  string   `json:"label"`
	Dir    string   `json:"dir"`
	Pinned string   `json:"pinned,omitempty"`
	Sums   string   `json:"sums,omitempty"`
	Names  []string `json:"names,omitempty"`
}

// PlanStep describes one step in a distro's install plan.
type PlanStep struct {
	Text  string `json:"text"`
	Built bool   `json:"built"`
}

// InstallMode describes one install/repair/return-to-stock action for a distro.
type InstallMode struct {
	Name        string     `json:"name"`
	About       string     `json:"about"`
	NeedsSlot   bool       `json:"needs_slot,omitempty"`
	Steps       [][]string `json:"steps"`
	Recommended []string   `json:"recommended,omitempty"`
	NotFor      []string   `json:"not_for,omitempty"`
	Leaves      string     `json:"leaves,omitempty"`
}

// Distro is loaded from <repo>/<folder>/installer.json.
type Distro struct {
	Order  int           `json:"order"`
	Name   string        `json:"name"`
	Status string        `json:"status"`
	About  string        `json:"about"`
	Files  []FileGroup   `json:"files"`
	Plan   []PlanStep    `json:"plan"`
	Build  string        `json:"build,omitempty"`
	Image  string        `json:"image,omitempty"`
	Modes  []InstallMode `json:"modes,omitempty"`
	Folder string        `json:"-"`
}

// ToolCheck reports whether one host tool was found on PATH.
type ToolCheck struct {
	Name  string
	Found bool
}

// RepoRoot locates the nothing-2a-linux repository root via N2A_REPO, cwd, or executable path.
func RepoRoot() string {
	if env := strings.TrimSpace(os.Getenv("N2A_REPO")); env != "" {
		if abs, err := filepath.Abs(env); err == nil {
			return abs
		}
		return env
	}
	candidates := []string{}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		candidates = append(candidates, filepath.Dir(exe))
	}
	for _, start := range candidates {
		dir := start
		for {
			marker := filepath.Join(dir, "common", "installer", "stock-U2.6.sha256")
			if info, err := os.Stat(marker); err == nil && !info.IsDir() {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

// WorkRoot returns WORK_ROOT or <repo-parent>/workshop, matching Python core.work_root().
func WorkRoot(repo string) string {
	if env := strings.TrimSpace(os.Getenv("WORK_ROOT")); env != "" {
		return env
	}
	return filepath.Join(filepath.Dir(repo), "workshop")
}

// LoadDistros loads and sorts every <repo>/*/installer.json by Order.
func LoadDistros(repo string) ([]Distro, error) {
	pattern := filepath.Join(repo, "*", "installer.json")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	sort.Strings(matches)
	var found []Distro
	for _, m := range matches {
		raw, err := os.ReadFile(m)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", m, err)
		}
		var d Distro
		if err := json.Unmarshal(raw, &d); err != nil {
			return nil, fmt.Errorf("parse %s: %w", m, err)
		}
		d.Folder = filepath.Base(filepath.Dir(m))
		found = append(found, d)
	}
	sort.SliceStable(found, func(i, j int) bool {
		return found[i].Order < found[j].Order
	})
	return found, nil
}

// CheckTools checks whether each required host tool is available.
func CheckTools(tools []string, lookPath func(string) (string, error)) []ToolCheck {
	if tools == nil {
		tools = RequiredTools
	}
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	out := make([]ToolCheck, 0, len(tools))
	for _, t := range tools {
		_, err := lookPath(t)
		out = append(out, ToolCheck{Name: t, Found: err == nil})
	}
	return out
}

// RunCmd runs cmd with a 10-second timeout and returns combined stdout+stderr.
func RunCmd(cmd []string) string {
	if len(cmd) == 0 {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, cmd[0], cmd[1:]...)
	out, err := c.CombinedOutput()
	if err != nil && len(out) == 0 {
		return ""
	}
	return string(out)
}

// FastbootVar extracts "<name>: <value>" from fastboot getvar output.
func FastbootVar(name, output string) string {
	prefix := name + ":"
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix))
		}
	}
	return ""
}

// CheckPhone inspects the phone using only fastboot getvar and adb get-state.
func CheckPhone(run Runner) (bool, []string) {
	if run == nil {
		run = RunCmd
	}
	if strings.TrimSpace(run([]string{"fastboot", "devices"})) != "" {
		product := FastbootVar("product", run([]string{"fastboot", "getvar", "product"}))
		unlocked := FastbootVar("unlocked", run([]string{"fastboot", "getvar", "unlocked"}))
		dispProduct := product
		if dispProduct == "" {
			dispProduct = "unknown"
		}
		msgs := []string{fmt.Sprintf("Phone is in fastboot. Product: %s", dispProduct)}
		if product != Product {
			return false, append(msgs, fmt.Sprintf("This is not a Nothing Phone (2a) (expected %s). Stop.", Product))
		}
		if FastbootVar("is-userspace", run([]string{"fastboot", "getvar", "is-userspace"})) == "yes" {
			return false, append(msgs, "The phone is in fastbootd. Run: fastboot reboot bootloader")
		}
		if unlocked != "yes" {
			return false, append(msgs, "The bootloader is locked. It must be unlocked first (this erases the phone).")
		}
		return true, append(msgs, "Bootloader is unlocked.")
	}
	state := strings.TrimSpace(run([]string{"adb", "get-state"}))
	if state == "device" || state == "recovery" {
		return false, []string{"Phone is in Android or recovery. Restart it into the bootloader: adb reboot bootloader"}
	}
	return false, []string{"No phone seen. Power it off, hold Volume Down + Power, then connect USB."}
}

// DiskFreeGB returns available disk space in GiB for path (or its nearest existing parent).
func DiskFreeGB(path string) (float64, error) {
	p := path
	for {
		if _, err := os.Stat(p); err == nil {
			break
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(p, &st); err != nil {
		return 0, err
	}
	avail := float64(st.Bavail) * float64(st.Bsize)
	return avail / (1024 * 1024 * 1024), nil
}

// SHA256File computes lowercase hex SHA-256 in 1 MiB chunks, calling onProgress if non-nil.
func SHA256File(path string, onProgress ProgressFunc) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var total int64
	if info, err := f.Stat(); err == nil {
		total = info.Size()
	}
	h := sha256.New()
	buf := make([]byte, 1<<20)
	var done int64
	base := filepath.Base(path)
	if onProgress != nil {
		onProgress(base, 0, total)
	}
	for {
		n, readErr := f.Read(buf)
		if n > 0 {
			_, _ = h.Write(buf[:n])
			done += int64(n)
			if onProgress != nil {
				onProgress(base, done, total)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ReadSums parses a sha256sum-format file into map[filename]lowercase_hex.
func ReadSums(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sums := make(map[string]string)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(fields[0])
		idx := strings.Index(line, fields[0])
		rest := strings.TrimSpace(line[idx+len(fields[0]):])
		name := strings.TrimPrefix(strings.TrimLeft(rest, "*"), "./")
		sums[name] = hash
	}
	return sums, sc.Err()
}

// VerifyGroup verifies one checksummed file group under workRoot.
func VerifyGroup(group FileGroup, repo, root string, onProgress ProgressFunc) (bool, []string) {
	if root == "" {
		root = WorkRoot(repo)
	}
	dir := filepath.Join(root, group.Dir)
	var sumsFile string
	if group.Pinned != "" {
		sumsFile = filepath.Join(repo, group.Pinned)
	} else {
		sumsFile = filepath.Join(dir, group.Sums)
	}
	info, err := os.Stat(sumsFile)
	if err != nil || info.IsDir() {
		return false, []string{fmt.Sprintf("%s: no checksum list at %s", group.Label, sumsFile)}
	}
	sums, err := ReadSums(sumsFile)
	if err != nil {
		return false, []string{fmt.Sprintf("%s: cannot read checksum list: %v", group.Label, err)}
	}
	names := group.Names
	if len(names) == 0 {
		names = make([]string, 0, len(sums))
		for k := range sums {
			names = append(names, k)
		}
		sort.Strings(names)
	}
	var bad []string
	for _, name := range names {
		full := filepath.Join(dir, name)
		fi, statErr := os.Stat(full)
		if statErr != nil || fi.IsDir() {
			bad = append(bad, "  missing: "+name)
			continue
		}
		got, hashErr := SHA256File(full, onProgress)
		if hashErr != nil {
			bad = append(bad, fmt.Sprintf("  read error: %s (%v)", name, hashErr))
			continue
		}
		if sums[name] != got {
			bad = append(bad, "  checksum does not match: "+name)
		}
	}
	if len(bad) > 0 {
		return false, append([]string{fmt.Sprintf("%s (%s):", group.Label, dir)}, bad...)
	}
	note := ""
	if group.Pinned == "" {
		note = " (against the local list, not a pinned one)"
	}
	return true, []string{fmt.Sprintf("%s: %d files verified%s", group.Label, len(names), note)}
}

// Plan formats the distro's ordered install plan lines.
func Plan(d Distro) []string {
	lines := []string{fmt.Sprintf("%s: what an install will do", d.Name), ""}
	for i, step := range d.Plan {
		mark := "NOT BUILT YET"
		if step.Built {
			mark = "built"
		}
		lines = append(lines, fmt.Sprintf("%d. %s  [%s]", i+1, step.Text, mark))
	}
	lines = append(lines, "",
		"Writes only to slot A, userdata and, for the stock base, the logical partitions. Never preloader or lk.")
	return lines
}

// BuiltCount returns how many plan steps are built and total steps.
func BuiltCount(d Distro) (int, int) {
	n := 0
	for _, s := range d.Plan {
		if s.Built {
			n++
		}
	}
	return n, len(d.Plan)
}

// ReadyToInstall reports whether every step in the distro's plan is built.
func ReadyToInstall(d Distro) bool {
	if len(d.Plan) == 0 {
		return false
	}
	for _, s := range d.Plan {
		if !s.Built {
			return false
		}
	}
	return true
}
