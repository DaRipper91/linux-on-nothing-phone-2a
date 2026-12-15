package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sumHex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func TestForbiddenRestoreGuard(t *testing.T) {
	for _, bad := range []string{
		"preloader", "preloader.img", "preloader.IMG", "preloader_a.img", "preloader-a.img",
		"preloader1.img", "preloader_b", "lk.img", "LK.IMG", "lk_a.img", "lk-a.img", "lk2.img", "lk2_a.img",
	} {
		if !IsForbiddenRestore(bad) {
			t.Errorf("expected %q to be marked forbidden for restore", bad)
		}
	}
	for _, ok := range []string{"boot_a.img", "nvram.img", "vendor_boot_a.img", "vbmeta_a.img"} {
		if IsForbiddenRestore(ok) {
			t.Errorf("expected %q to NOT be forbidden", ok)
		}
	}
	if SafePartitionFile("../nvram.img") || SafePartitionFile("a/b.img") {
		t.Error("expected path traversal names to be rejected")
	}
}

func TestListAndVerifyBackup(t *testing.T) {
	root := t.TempDir()
	bdir := filepath.Join(root, "backup", "20261215-030000_Pacman")
	if err := os.MkdirAll(bdir, 0o700); err != nil {
		t.Fatal(err)
	}
	var sums strings.Builder
	files := append([]string{"preloader_a.img", "boot_a.img"}, IdentityPartitions...)
	for _, f := range files {
		data := []byte("data-" + f)
		if err := os.WriteFile(filepath.Join(bdir, f), data, 0o600); err != nil {
			t.Fatal(err)
		}
		sums.WriteString(sumHex(data) + "  " + f + "\n")
	}
	if err := os.WriteFile(filepath.Join(bdir, "SHA256SUMS"), []byte(sums.String()), 0o600); err != nil {
		t.Fatal(err)
	}

	entries := ListBackups(root)
	if len(entries) != 1 || entries[0].PartitionCount != len(files) || len(entries[0].IdentityMissing) != 0 {
		t.Fatalf("unexpected ListBackups: %+v", entries)
	}

	res := VerifyBackup(bdir, nil)
	if !res.OK || res.Verified != len(files) || len(res.CopyOnly) != 1 || res.CopyOnly[0] != "preloader_a.img" {
		t.Fatalf("unexpected VerifyBackup: %+v", res)
	}

	// Corrupt nvram.img -> VerifyBackup must fail
	_ = os.WriteFile(filepath.Join(bdir, "nvram.img"), []byte("corrupted"), 0o600)
	res2 := VerifyBackup(bdir, nil)
	if res2.OK || len(res2.Failed) != 1 {
		t.Fatalf("expected VerifyBackup to catch tampered nvram.img, got %+v", res2)
	}
}
