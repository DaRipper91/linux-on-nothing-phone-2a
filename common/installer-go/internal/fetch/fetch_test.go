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
	if _, serr := os.Stat(badDest + ".part"); !os.IsNotExist(serr) {
		t.Error("corrupt .part temp file should be cleaned up")
	}
}
