package gui

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func repoForTest(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", "..", ".."))
}

func TestAppStateActionsSetupAndSafetyGuards(t *testing.T) {
	tmp := t.TempDir()
	app, err := NewApp(repoForTest(t), tmp)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}

	var mu sync.Mutex
	var events []string
	app.SetEmitter(func(event string, _ any) {
		mu.Lock()
		events = append(events, event)
		mu.Unlock()
	})

	st := app.GetState()
	if len(st.Distros) != 5 || st.Distros[0].Folder != "droidian" || !st.Distros[0].Ready {
		t.Fatalf("unexpected distros state: %+v", st.Distros)
	}
	if len(st.Systems) != 7 {
		t.Fatalf("expected 7 known systems, got %d", len(st.Systems))
	}

	// Actions for Droidian (all 10 available) vs FuriOS (setup/build/install/watch/grow unavailable)
	dActs := app.GetActions("droidian")
	if len(dActs) != 10 || !dActs[6].Available {
		t.Fatalf("expected 10 available Droidian actions, got len=%d", len(dActs))
	}
	fActs := app.GetActions("furios")
	if fActs[6].Available || fActs[6].Badge != "N/A" {
		t.Fatalf("expected FuriOS build step unavailable with N/A badge, got %+v", fActs[6])
	}

	// SetPhoneSystem persists to workshop/phone-system.json and updates mode fit
	pv, err := app.SetPhoneSystem("nothing-os")
	if err != nil || pv.System != "nothing-os" {
		t.Fatalf("SetPhoneSystem: pv=%+v err=%v", pv, err)
	}
	st = app.GetState()
	// Mode 2 ("Repair the startup files") has not_for: ["nothing-os", "android"]
	repairIdx := -1
	for _, m := range st.Distros[0].Modes {
		if strings.Contains(strings.ToLower(m.Name), "repair") {
			repairIdx = m.Index
			if m.Fit != "not suitable" {
				t.Fatalf("expected Repair mode to be 'not suitable' on nothing-os, got %q", m.Fit)
			}
		}
	}
	if repairIdx < 0 {
		t.Fatal("Repair mode not found in Droidian manifest")
	}
	if err := app.StartInstall("droidian", repairIdx, false); err == nil {
		t.Fatal("expected real install on 'not suitable' mode to be blocked")
	}

	// Setup password & SSH
	if _, err := app.ConfigureSetup(true, "1234", "9999", "", 8); err == nil {
		t.Fatal("expected mismatched passwords to fail")
	}
	notes, err := app.ConfigureSetup(true, "1234", "1234", "", 16)
	if err != nil || len(notes) < 2 {
		t.Fatalf("ConfigureSetup short: notes=%v err=%v", notes, err)
	}
	if !app.GetState().PasswordSet {
		t.Fatal("expected PasswordSet=true after ConfigureSetup")
	}

	// Export scrubbed bug report + verify ListLogs / ReadLog
	lines, err := app.ExportBugReport()
	if err != nil || len(lines) == 0 {
		t.Fatalf("ExportBugReport: lines=%v err=%v", lines, err)
	}
	// Create a dummy installer log so ListLogs finds it
	if err := os.WriteFile(filepath.Join(tmp, "logs", "installer-dry-run-20261215-000001.log"), []byte("hello log"), 0o644); err != nil {
		t.Fatal(err)
	}
	logs := app.ListLogs()
	if len(logs) == 0 {
		t.Fatal("expected at least 1 log in ListLogs")
	}
	body, err := app.ReadLog(logs[0].Name)
	if err != nil || !strings.Contains(body, "hello log") {
		t.Fatalf("ReadLog: body=%q err=%v", body, err)
	}
	// Path traversal attempt stays confined to workshop/logs/
	if _, err := app.ReadLog("../../etc/passwd"); err == nil {
		t.Fatal("expected path traversal ReadLog to fail")
	}

	// Real partition backup without explicit YES confirmation must be refused in backend (PR #25 review finding #4)
	if err := app.StartPartitionBackup(false, false, ""); err == nil {
		t.Fatal("expected real partition backup without YES confirmation to be refused")
	}
	if err := app.StartPartitionBackup(false, false, "yes"); err == nil {
		t.Fatal("expected lowercase 'yes' to be refused for real partition backup")
	}

	mu.Lock()
	evCount := len(events)
	mu.Unlock()
	if evCount == 0 {
		t.Error("expected at least one emitted event")
	}
}
