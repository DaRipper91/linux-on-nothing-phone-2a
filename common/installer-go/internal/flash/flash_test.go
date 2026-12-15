package flash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
)

func repoForTest(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", "..", ".."))
}

func TestPreflightAndRunSteps(t *testing.T) {
	repo := repoForTest(t)
	distros, err := core.LoadDistros(repo)
	if err != nil {
		t.Fatal(err)
	}
	droidian := distros[0]
	tmp := t.TempDir()

	for _, mode := range droidian.Modes {
		for _, cmd := range Commands(droidian, mode, repo, tmp) {
			if _, err := os.Stat(cmd[1]); err != nil {
				t.Errorf("mode %q step script missing: %s", mode.Name, cmd[1])
			}
			if strings.Contains(strings.Join(cmd, " "), "{image}") {
				t.Errorf("unexpanded {image} in %v", cmd)
			}
		}
	}

	envDry := ScriptEnvMap(true, tmp)
	if envDry["DRY_RUN"] != "1" || envDry["FLASH_SLOT"] != "a" || envDry["RECOVERY_SLOT"] != "none" {
		t.Fatalf("unexpected dry env: %v", envDry)
	}
	if ScriptEnvMap(false, tmp)["DRY_RUN"] != "0" {
		t.Fatal("expected DRY_RUN=0 for real write")
	}

	answering := func(slot, battery string) core.Runner {
		m := map[string]string{
			"fastboot devices":                "x\tfastboot\n",
			"fastboot getvar product":         "product: " + core.Product + "\n",
			"fastboot getvar unlocked":        "unlocked: yes\n",
			"fastboot getvar current-slot":    "current-slot: " + slot + "\n",
			"fastboot getvar battery-soc-ok":  "battery-soc-ok: " + battery + "\n",
		}
		return func(c []string) string { return m[strings.Join(c, " ")] }
	}

	systemMode := droidian.Modes[0]
	if ok, _ := Preflight(droidian, systemMode, tmp, answering("a", "yes"), nil); ok {
		t.Error("expected preflight to fail when image is missing")
	}

	img := ImagePath(droidian, tmp)
	if err := os.MkdirAll(filepath.Dir(img), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(img, []byte("image"), 0o644); err != nil {
		t.Fatal(err)
	}
	h, _ := core.SHA256File(img, nil)
	_ = os.WriteFile(filepath.Join(filepath.Dir(img), "SHA256SUMS"), []byte(h+"  "+filepath.Base(img)+"\n"), 0o644)

	if ok, msgs := Preflight(droidian, systemMode, tmp, answering("a", "yes"), nil); !ok {
		t.Fatalf("expected preflight pass, got %v", msgs)
	}
	if ok, _ := Preflight(droidian, systemMode, tmp, answering("b", "yes"), nil); ok {
		t.Error("expected wrong slot to fail preflight")
	}
	if ok, _ := Preflight(droidian, systemMode, tmp, answering("a", "no"), nil); ok {
		t.Error("expected low battery to fail preflight")
	}
	_ = os.WriteFile(img, []byte("tampered"), 0o644)
	if ok, _ := Preflight(droidian, systemMode, tmp, answering("a", "yes"), nil); ok {
		t.Error("expected tampered image to fail preflight")
	}

	logPath := filepath.Join(tmp, "l.log")
	code := RunSteps([][]string{{"true"}, {"false"}, {"true"}}, ScriptEnv(true, tmp), true, logPath)
	if code == 0 {
		t.Fatal("expected non-zero exit when step fails")
	}
	raw, _ := os.ReadFile(logPath)
	if strings.Count(string(raw), "$ DRY_RUN=1") != 2 {
		t.Fatalf("expected RunSteps to stop at failure (2 commands logged), got:\n%s", string(raw))
	}
}

func TestParseSparseProgress(t *testing.T) {
	sp, ok := ParseSparseProgress("Sending sparse 'userdata' 3/14 (262140 KB)")
	if !ok || sp.Partition != "userdata" || sp.Current != 3 || sp.Total != 14 {
		t.Fatalf("unexpected parse: %+v ok=%v", sp, ok)
	}
	if _, ok := ParseSparseProgress("Writing 'userdata' OKAY"); ok {
		t.Error("expected non-sparse line to not match")
	}
}
