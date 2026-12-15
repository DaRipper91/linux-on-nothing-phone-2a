// Package backup inspects, verifies, and safely invokes partition backups under
// workshop/backup/ while enforcing never-restore guards for preloader and lk.
package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
)

// IdentityPartitions are irreplaceable MediaTek IMEI/radio/calibration partitions.
var IdentityPartitions = []string{
	"nvram.img",
	"nvdata.img",
	"nvcfg.img",
	"protect1.img",
	"protect2.img",
	"proinfo.img",
	"persist.img",
}

// Entry summarizes one backup folder discovered under workshop/backup/.
type Entry struct {
	Name            string   `json:"name"`
	Path            string   `json:"path"`
	PartitionCount  int      `json:"partitionCount"`
	TotalBytes      int64    `json:"totalBytes"`
	HasMismatches   bool     `json:"hasMismatches"`
	IdentityPresent []string `json:"identityPresent"`
	IdentityMissing []string `json:"identityMissing"`
	HasSuper        bool     `json:"hasSuper"`
}

// VerifyResult summarizes a full SHA-256 verification pass over one backup directory.
type VerifyResult struct {
	OK          bool     `json:"ok"`
	Verified    int      `json:"verified"`
	Failed      []string `json:"failed"`
	CopyOnly    []string `json:"copyOnly"`
	Warnings    []string `json:"warnings"`
	Lines       []string `json:"lines"`
}

// SafePartitionFile rejects empty names, path separators, and traversal segments.
func SafePartitionFile(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return false
	}
	return filepath.Base(name) == name
}

// IsForbiddenRestore reports whether a partition name or filename is copy-only (preloader/lk)
// and must never be restored. Note: currently used for labeling/verification; any future restore
// implementation must also enforce this check before writing.
func IsForbiddenRestore(name string) bool {
	base := strings.TrimSuffix(strings.ToLower(filepath.Base(name)), ".img")
	return strings.HasPrefix(base, "preloader") || strings.HasPrefix(base, "lk")
}

// ListBackups finds directories under workshop/backup/ that contain a SHA256SUMS file.
func ListBackups(root string) []Entry {
	baseDir := filepath.Join(root, "backup")
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return nil
	}
	var out []Entry
	for _, de := range entries {
		if !de.IsDir() {
			continue
		}
		dir := filepath.Join(baseDir, de.Name())
		sumsPath := filepath.Join(dir, "SHA256SUMS")
		sums, err := core.ReadSums(sumsPath)
		if err != nil || len(sums) == 0 {
			continue
		}
		var total int64
		for fname := range sums {
			if !SafePartitionFile(fname) {
				continue
			}
			if fi, serr := os.Stat(filepath.Join(dir, fname)); serr == nil {
				total += fi.Size()
			}
		}
		_, mmErr := os.Stat(filepath.Join(dir, "MISMATCHES"))
		var present, missing []string
		for _, idPart := range IdentityPartitions {
			if _, ok := sums[idPart]; ok {
				present = append(present, idPart)
			} else {
				missing = append(missing, idPart)
			}
		}
		_, hasSuper := sums["super.img"]
		out = append(out, Entry{
			Name:            de.Name(),
			Path:            dir,
			PartitionCount:  len(sums),
			TotalBytes:      total,
			HasMismatches:   mmErr == nil,
			IdentityPresent: present,
			IdentityMissing: missing,
			HasSuper:        hasSuper,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	return out
}

// VerifyBackup checks every partition in dir/SHA256SUMS and reports copy-only and identity status.
func VerifyBackup(dir string, onProgress core.ProgressFunc) VerifyResult {
	var res VerifyResult
	sumsPath := filepath.Join(dir, "SHA256SUMS")
	sums, err := core.ReadSums(sumsPath)
	if err != nil {
		res.Lines = []string{fmt.Sprintf("Cannot read %s: %v", sumsPath, err)}
		return res
	}
	if _, mmErr := os.Stat(filepath.Join(dir, "MISMATCHES")); mmErr == nil {
		res.Warnings = append(res.Warnings, "MISMATCHES file exists — backup had host/device mismatches when taken; do NOT trust for restore.")
	}

	names := make([]string, 0, len(sums))
	for k := range sums {
		names = append(names, k)
	}
	sort.Strings(names)

	for _, name := range names {
		if !SafePartitionFile(name) {
			res.Failed = append(res.Failed, fmt.Sprintf("%q (unsafe path rejected)", name))
			continue
		}
		if IsForbiddenRestore(name) {
			res.CopyOnly = append(res.CopyOnly, name)
		}
		full := filepath.Join(dir, name)
		got, herr := core.SHA256File(full, onProgress)
		if herr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s (missing/unreadable: %v)", name, herr))
			continue
		}
		if got != sums[name] {
			res.Failed = append(res.Failed, fmt.Sprintf("%s (SHA-256 mismatch)", name))
			continue
		}
		res.Verified++
	}

	var missingID []string
	for _, idPart := range IdentityPartitions {
		if _, ok := sums[idPart]; !ok {
			missingID = append(missingID, idPart)
		}
	}
	if len(missingID) > 0 {
		res.Warnings = append(res.Warnings, "Missing identity partitions: "+strings.Join(missingID, ", "))
	}

	res.OK = len(res.Failed) == 0 && len(res.Warnings) == 0
	lines := []string{
		fmt.Sprintf("Backup: %s", filepath.Base(dir)),
		fmt.Sprintf("Verified: %d / %d partitions", res.Verified, len(names)),
	}
	if len(res.CopyOnly) > 0 {
		lines = append(lines, "Copy-only (NEVER restore): "+strings.Join(res.CopyOnly, ", "))
	}
	for _, w := range res.Warnings {
		lines = append(lines, "⚠ "+w)
	}
	for _, f := range res.Failed {
		lines = append(lines, "✗ "+f)
	}
	if len(res.Failed) == 0 {
		lines = append(lines, "✓ Every file in SHA256SUMS matched.")
		lines = append(lines, "Reminder: backups contain IMEI — keep off shared/cloud storage unless encrypted.")
	}
	res.Lines = lines
	return res
}

// BackupCommand builds the bash command and env for running droidian/scripts/05-backup-partitions.sh.
func BackupCommand(repo, root string, dry, includeSuper bool) ([]string, []string) {
	dryVal := "0"
	if dry {
		dryVal = "1"
	}
	superVal := "0"
	if includeSuper {
		superVal = "1"
	}
	cmd := []string{"bash", filepath.Join(repo, "droidian", "scripts", "05-backup-partitions.sh")}
	env := append(os.Environ(),
		"DRY_RUN="+dryVal,
		"INCLUDE_SUPER="+superVal,
		"WORK_ROOT="+root,
	)
	return cmd, env
}
