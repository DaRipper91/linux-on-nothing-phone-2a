package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeRunner(answers map[string]string) Runner {
	return func(cmd []string) string {
		return answers[strings.Join(cmd, " ")]
	}
}

func fakePhone(product, unlocked string) Runner {
	return fakeRunner(map[string]string{
		"fastboot devices":         "x\tfastboot\n",
		"fastboot getvar product":  "product: " + product + "\n",
		"fastboot getvar unlocked": "unlocked: " + unlocked + "\n",
	})
}

func repoForTest(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", "..", ".."))
}

func TestLoadDistrosAndStockPinned(t *testing.T) {
	repo := repoForTest(t)
	distros, err := LoadDistros(repo)
	if err != nil {
		t.Fatalf("LoadDistros: %v", err)
	}
	wantFolders := []string{"droidian", "furios", "sailfish", "ubuntu-touch", "arch"}
	if len(distros) != len(wantFolders) {
		t.Fatalf("got %d distros, want %d", len(distros), len(wantFolders))
	}
	var ready []string
	for i, d := range distros {
		if d.Folder != wantFolders[i] {
			t.Errorf("distro[%d] folder=%q want %q", i, d.Folder, wantFolders[i])
		}
		if ReadyToInstall(d) {
			ready = append(ready, d.Folder)
		}
		if d.Build != "" {
			if _, err := os.Stat(filepath.Join(repo, d.Build)); err != nil {
				t.Errorf("build script missing for %s: %s", d.Folder, d.Build)
			}
		}
	}
	if len(ready) != 1 || ready[0] != "droidian" {
		t.Fatalf("ready distros=%v want [droidian]", ready)
	}

	pinned, err := ReadSums(filepath.Join(repo, "common", "installer", "stock-U2.6.sha256"))
	if err != nil {
		t.Fatalf("ReadSums pinned: %v", err)
	}
	if len(pinned) != 15 {
		t.Fatalf("pinned stock checksums=%d want 15", len(pinned))
	}
	for k, v := range pinned {
		if len(v) != 64 {
			t.Errorf("invalid sha256 length for %s: %q", k, v)
		}
		if k == "preloader.img" || k == "lk.img" {
			t.Errorf("forbidden partition %s present in stock-U2.6.sha256", k)
		}
	}
}

func TestCheckPhone(t *testing.T) {
	if ok, _ := CheckPhone(fakePhone(Product, "yes")); !ok {
		t.Error("expected unlocked 2a to pass")
	}
	if ok, _ := CheckPhone(fakePhone(Product, "no")); ok {
		t.Error("expected locked 2a to fail")
	}
	if ok, _ := CheckPhone(fakeRunner(map[string]string{
		"fastboot devices":             "x\tfastboot\n",
		"fastboot getvar product":      "product: " + Product + "\n",
		"fastboot getvar unlocked":     "unlocked: yes\n",
		"fastboot getvar is-userspace": "is-userspace: yes\n",
	})); ok {
		t.Error("expected fastbootd to fail")
	}
	if ok, _ := CheckPhone(fakePhone("other", "yes")); ok {
		t.Error("expected wrong product to fail")
	}
	if ok, _ := CheckPhone(fakeRunner(map[string]string{})); ok {
		t.Error("expected disconnected phone to fail")
	}
}

func TestVerifyGroupAndProgress(t *testing.T) {
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "d")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	fileA := filepath.Join(dir, "a.img")
	if err := os.WriteFile(fileA, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	var ticks int
	h, err := SHA256File(fileA, func(_ string, _, _ int64) { ticks++ })
	if err != nil {
		t.Fatal(err)
	}
	if ticks == 0 {
		t.Error("expected SHA256File progress callback to fire")
	}
	if err := os.WriteFile(filepath.Join(dir, "SUMS"), []byte(h+" *a.img\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	grp := FileGroup{Label: "t", Dir: "d", Sums: "SUMS"}
	if ok, _ := VerifyGroup(grp, tmp, tmp, nil); !ok {
		t.Error("expected matching file to verify")
	}
	_ = os.WriteFile(fileA, []byte("changed"), 0o644)
	if ok, _ := VerifyGroup(grp, tmp, tmp, nil); ok {
		t.Error("expected tampered file to fail")
	}
	if ok, _ := VerifyGroup(FileGroup{Label: "t", Dir: "d", Sums: "SUMS", Names: []string{"gone.img"}}, tmp, tmp, nil); ok {
		t.Error("expected missing file to fail")
	}
	if ok, _ := VerifyGroup(FileGroup{Label: "t", Dir: "d", Sums: "none"}, tmp, tmp, nil); ok {
		t.Error("expected missing SUMS file to fail")
	}
}
