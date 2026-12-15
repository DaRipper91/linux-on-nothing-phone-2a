package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
)

func shaHex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func TestFetchDistroDownloadsVerifiesSkipsAndRejectsCorrupt(t *testing.T) {
	goodPayload := []byte("valid-droidian-boot-image-bytes")
	badPayload := []byte("corrupted-bytes-from-mirror")
	existingPayload := []byte("already-on-disk-verified")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch filepath.Base(r.URL.Path) {
		case "boot.img":
			_, _ = w.Write(goodPayload)
		case "bad.img":
			_, _ = w.Write(badPayload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	repo := t.TempDir()
	work := t.TempDir()
	sumsDir := filepath.Join(repo, "droidian")
	if err := os.MkdirAll(sumsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sumsContent := shaHex(goodPayload) + "  boot.img\n" + shaHex(existingPayload) + "  existing.img\n"
	if err := os.WriteFile(filepath.Join(sumsDir, "boot-images.sha256"), []byte(sumsContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// Pre-populate existing.img so FetchDistro skips downloading it
	imgDir := filepath.Join(work, "images")
	if err := os.MkdirAll(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(imgDir, "existing.img"), existingPayload, 0o644); err != nil {
		t.Fatal(err)
	}

	d := core.Distro{
		Name: "Droidian",
		Files: []core.FileGroup{
			{Label: "Boot images", Dir: "images", Pinned: "droidian/boot-images.sha256"},
		},
	}

	var sawProgress bool
	sum, err := FetchDistro(context.Background(), d, Options{
		Repo:     repo,
		WorkRoot: work,
		BaseURLs: map[string]string{"droidian/boot-images.sha256": srv.URL},
		Client:   srv.Client(),
		OnProgress: func(p Progress) {
			if p.Stage == "downloading" || p.Stage == "verified" {
				sawProgress = true
			}
		},
	})
	if err != nil {
		t.Fatalf("FetchDistro: %v", err)
	}
	if sum.Downloaded != 1 || sum.Verified != 2 || !sawProgress {
		t.Fatalf("unexpected summary: %+v sawProgress=%v", sum, sawProgress)
	}

	// Corrupt checksum must fail and remove .part cleanly
	badDest := filepath.Join(imgDir, "bad.img")
	err = DownloadVerified(context.Background(), srv.Client(), srv.URL+"/bad.img", badDest, strings.Repeat("0", 64), nil)
	if err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("expected SHA-256 mismatch error, got %v", err)
	}
	if _, serr := os.Stat(badDest); !os.IsNotExist(serr) {
		t.Error("corrupt destination file should not exist")
	}

	// Empty SHA-256 must be refused (PR #25 review finding #1)
	if err := DownloadVerified(context.Background(), srv.Client(), srv.URL+"/boot.img", badDest, "", nil); err == nil {
		t.Fatal("expected empty expected SHA-256 to be rejected")
	}
	// Non-HTTPS external URL must be refused (PR #25 review finding #6)
	if err := DownloadVerified(context.Background(), srv.Client(), "http://example.com/boot.img", badDest, shaHex(goodPayload), nil); err == nil {
		t.Fatal("expected non-HTTPS external URL to be rejected")
	}
	// Path traversal filename in checksum list must be refused (PR #25 review finding #2)
	if SafeEntryName("../escape.img") || SafeEntryName("sub/file.img") || SafeEntryName("..") {
		t.Fatal("expected traversal filenames to fail SafeEntryName")
	}
	badSums := filepath.Join(sumsDir, "bad-sums.sha256")
	_ = os.WriteFile(badSums, []byte(shaHex(goodPayload)+"  ../escape.img\n"), 0o644)
	badDistro := core.Distro{
		Name:  "Bad",
		Files: []core.FileGroup{{Label: "Bad", Dir: "images", Pinned: "droidian/bad-sums.sha256"}},
	}
	if _, err := FetchDistro(context.Background(), badDistro, Options{Repo: repo, WorkRoot: work}); err == nil {
		t.Fatal("expected traversal entry in checksum list to be rejected")
	}
}
