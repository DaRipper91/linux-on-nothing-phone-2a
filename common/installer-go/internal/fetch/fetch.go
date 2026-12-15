// Package fetch downloads missing distro and kernel files into workshop/ with
// live progress callbacks and strict post-download SHA-256 verification against
// the repository's pinned checksum lists.
package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
)

// MaxDownloadBytes caps any single downloaded asset to prevent unbounded disk fill (8 GiB).
const MaxDownloadBytes int64 = 8 << 30

// DefaultBaseURLs maps pinned repo checksum list paths to verified upstream release base URLs.
var DefaultBaseURLs = map[string]string{
	"droidian/downloads.sha256":   "https://github.com/droidian-images/droidian/releases/download/droidian/101.20261023",
	"droidian/boot-images.sha256": "https://github.com/DaRipper91/nothing-2a-linux/releases/download/droidian-kernel-20261214",
}

// Progress reports byte-level download or verification status for one file.
type Progress struct {
	GroupIndex int
	GroupTotal int
	File       string
	Done       int64
	Total      int64
	MBPerSec   float64
	Stage      string // "checking", "downloading", "verified", "skipped", "manual"
}

// Options configures a FetchDistro run.
type Options struct {
	Repo       string
	WorkRoot   string
	BaseURLs   map[string]string
	Client     *http.Client
	OnProgress func(Progress)
	OnLog      func(string)
}

// Summary reports the outcome of fetching a distro's file groups.
type Summary struct {
	Downloaded int
	Verified   int
	Manual     int
	Lines      []string
}

// SafeEntryName rejects empty names, path separators, and dot/dotdot traversal segments.
func SafeEntryName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return false
	}
	return filepath.Base(name) == name
}

func isValidSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func isAllowedURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL %q: %w", rawURL, err)
	}
	if u.Scheme == "https" {
		return nil
	}
	// Permit plain HTTP only for loopback test servers (httptest).
	if u.Scheme == "http" {
		host := u.Hostname()
		if host == "localhost" {
			return nil
		}
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return nil
		}
	}
	return fmt.Errorf("refusing non-HTTPS download URL: %s", rawURL)
}

func baseURLFor(pinned string, custom map[string]string) string {
	if custom != nil {
		if u, ok := custom[pinned]; ok {
			return strings.TrimRight(u, "/")
		}
	}
	return strings.TrimRight(DefaultBaseURLs[pinned], "/")
}

// DownloadVerified downloads rawURL into dest atomically via O_EXCL temp file and requires a valid wantSHA256.
func DownloadVerified(
	ctx context.Context,
	client *http.Client,
	rawURL, dest, wantSHA256 string,
	onBytes func(done, total int64, mbps float64),
) error {
	if !isValidSHA256(wantSHA256) {
		return fmt.Errorf("refusing download of %s: missing or invalid expected SHA-256", filepath.Base(dest))
	}
	if err := isAllowedURL(rawURL); err != nil {
		return err
	}

	c := &http.Client{Timeout: 0}
	if client != nil {
		copied := *client
		c = &copied
	}
	origCheckRedirect := c.CheckRedirect
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		if err := isAllowedURL(req.URL.String()); err != nil {
			return fmt.Errorf("unsafe redirect: %w", err)
		}
		if origCheckRedirect != nil {
			return origCheckRedirect(req, via)
		}
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "n2a-installer-go")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d for %s", resp.StatusCode, rawURL)
	}
	if resp.ContentLength > MaxDownloadBytes {
		return fmt.Errorf("remote file %s (%d bytes) exceeds max limit (%d bytes)",
			filepath.Base(dest), resp.ContentLength, MaxDownloadBytes)
	}

	// CreateTemp uses O_RDWR|O_CREATE|O_EXCL so pre-existing symlinks cannot be followed.
	out, err := os.CreateTemp(filepath.Dir(dest), ".n2a-fetch-*.part")
	if err != nil {
		return err
	}
	part := out.Name()
	cleanup := func() {
		_ = out.Close()
		_ = os.Remove(part)
	}

	hasher := sha256.New()
	limited := io.LimitReader(resp.Body, MaxDownloadBytes+1)
	total := resp.ContentLength
	buf := make([]byte, 256<<10)
	var done int64
	start := time.Now()
	lastEmit := time.Time{}

	for {
		n, rerr := limited.Read(buf)
		if n > 0 {
			done += int64(n)
			if done > MaxDownloadBytes {
				cleanup()
				return fmt.Errorf("download of %s exceeded max size limit (%d bytes)", filepath.Base(dest), MaxDownloadBytes)
			}
			if _, werr := out.Write(buf[:n]); werr != nil {
				cleanup()
				return werr
			}
			_, _ = hasher.Write(buf[:n])
			now := time.Now()
			if onBytes != nil && (now.Sub(lastEmit) >= 80*time.Millisecond || rerr == io.EOF) {
				lastEmit = now
				mbps := 0.0
				if sec := now.Sub(start).Seconds(); sec > 0.01 {
					mbps = (float64(done) / (1024 * 1024)) / sec
				}
				onBytes(done, total, mbps)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			cleanup()
			return rerr
		}
	}

	if err := out.Chmod(0o644); err != nil {
		cleanup()
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(part)
		return err
	}

	got := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(got, wantSHA256) {
		_ = os.Remove(part)
		return fmt.Errorf("SHA-256 mismatch for %s: got %s, want %s (deleted corrupt download)",
			filepath.Base(dest), got, wantSHA256)
	}
	if err := os.Rename(part, dest); err != nil {
		_ = os.Remove(part)
		return err
	}
	return nil
}

// FetchDistro verifies and downloads any missing/corrupt files that have pinned upstream URLs.
func FetchDistro(ctx context.Context, d core.Distro, opts Options) (Summary, error) {
	var sum Summary
	logLine := func(s string) {
		sum.Lines = append(sum.Lines, s)
		if opts.OnLog != nil {
			opts.OnLog(s)
		}
	}
	if len(d.Files) == 0 {
		logLine("No downloadable files are listed for " + d.Name + " yet.")
		return sum, nil
	}

	root := opts.WorkRoot
	if root == "" {
		root = core.WorkRoot(opts.Repo)
	}

	for gi, grp := range d.Files {
		if ctx != nil && ctx.Err() != nil {
			return sum, ctx.Err()
		}
		dir := filepath.Join(root, grp.Dir)
		var sumsPath string
		if grp.Pinned != "" {
			sumsPath = filepath.Join(opts.Repo, grp.Pinned)
		} else {
			sumsPath = filepath.Join(dir, grp.Sums)
		}
		sums, err := core.ReadSums(sumsPath)
		if err != nil {
			logLine(fmt.Sprintf("%s: cannot read checksums at %s (%v)", grp.Label, sumsPath, err))
			sum.Manual++
			continue
		}
		names := grp.Names
		if len(names) == 0 {
			names = make([]string, 0, len(sums))
			for k := range sums {
				names = append(names, k)
			}
			sort.Strings(names)
		}

		base := baseURLFor(grp.Pinned, opts.BaseURLs)
		for _, name := range names {
			if ctx != nil && ctx.Err() != nil {
				return sum, ctx.Err()
			}
			if !SafeEntryName(name) {
				err := fmt.Errorf("unsafe filename %q in checksum list for %s", name, grp.Label)
				logLine("✗ " + err.Error())
				return sum, err
			}
			want, ok := sums[name]
			if !ok || !isValidSHA256(want) {
				err := fmt.Errorf("missing or invalid SHA-256 entry for %s in %s", name, grp.Label)
				logLine("✗ " + err.Error())
				return sum, err
			}
			dest := filepath.Join(dir, name)
			if fi, serr := os.Stat(dest); serr == nil && !fi.IsDir() {
				if opts.OnProgress != nil {
					opts.OnProgress(Progress{GroupIndex: gi, GroupTotal: len(d.Files), File: name, Stage: "checking"})
				}
				if got, herr := core.SHA256File(dest, nil); herr == nil && strings.EqualFold(got, want) {
					sum.Verified++
					logLine(fmt.Sprintf("✓ %s (%s) — already verified", name, grp.Label))
					if opts.OnProgress != nil {
						opts.OnProgress(Progress{GroupIndex: gi, GroupTotal: len(d.Files), File: name, Done: fi.Size(), Total: fi.Size(), Stage: "skipped"})
					}
					continue
				}
			}

			if base == "" {
				sum.Manual++
				logLine(fmt.Sprintf("⚠ %s (%s) — no direct download URL; place official files in %s", name, grp.Label, dir))
				if opts.OnProgress != nil {
					opts.OnProgress(Progress{GroupIndex: gi, GroupTotal: len(d.Files), File: name, Stage: "manual"})
				}
				continue
			}

			assetURL := base + "/" + url.PathEscape(name)
			logLine(fmt.Sprintf("↓ Downloading %s from %s ...", name, base))
			err := DownloadVerified(ctx, opts.Client, assetURL, dest, want, func(done, total int64, mbps float64) {
				if opts.OnProgress != nil {
					opts.OnProgress(Progress{
						GroupIndex: gi,
						GroupTotal: len(d.Files),
						File:       name,
						Done:       done,
						Total:      total,
						MBPerSec:   mbps,
						Stage:      "downloading",
					})
				}
			})
			if err != nil {
				logLine("✗ " + err.Error())
				return sum, err
			}
			sum.Downloaded++
			sum.Verified++
			logLine(fmt.Sprintf("✓ %s — downloaded & SHA-256 verified", name))
			if opts.OnProgress != nil {
				opts.OnProgress(Progress{GroupIndex: gi, GroupTotal: len(d.Files), File: name, Done: 1, Total: 1, Stage: "verified"})
			}
		}
	}
	return sum, nil
}
