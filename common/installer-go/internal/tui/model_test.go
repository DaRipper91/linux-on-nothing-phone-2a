package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func repoForTest(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", "..", ".."))
}

func TestModelNavigationThemesAndHelp(t *testing.T) {
	m, err := New(Options{
		Repo:     repoForTest(t),
		WorkRoot: t.TempDir(),
		Theme:    "nothing-dark",
		NoAnim:   true,
		NoScan:   true,
	})
	if err != nil {
		t.Fatalf("tui.New: %v", err)
	}
	view := m.View()
	if !strings.Contains(view, "NOTHING PHONE (2a)") || !strings.Contains(view, "Droidian") || !strings.Contains(view, "STEP 1:") {
		t.Fatalf("initial view missing expected sections:\n%s", view)
	}

	// Jump to Step 7 (Build) -> should display password heads-up tip
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'7'}})
	m = next.(Model)
	if !strings.Contains(m.View(), "1234") {
		t.Error("expected Step 7 dynamic tip to warn about default password 1234")
	}

	// Switch distro (]) -> FuriOS (new Wave 1 order) -> Step 7 should show unavailable hint
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
	m = next.(Model)
	if !strings.Contains(m.View(), "FuriOS") || !strings.Contains(m.View(), "Unavailable") {
		t.Error("expected FuriOS switch and unavailable hint on Step 7")
	}

	// Open & close Rescue & Backup menu (x)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = next.(Model)
	if !strings.Contains(m.View(), "Rescue, Backup & Bug-Report Tools") {
		t.Error("expected Rescue & Backup menu on 'x'")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)

	// Cycle theme (t) -> Niflheim Dusk
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = next.(Model)
	if !strings.Contains(m.View(), "NIFLHEIM DUSK") {
		t.Error("expected theme toggle to Niflheim Dusk")
	}

	// Open & close Unlock Guide modal (u)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	m = next.(Model)
	if !strings.Contains(m.View(), "BOOTLOADER UNLOCK GUIDE") || !strings.Contains(m.View(), "fastboot flashing unlock") {
		t.Error("expected Bootloader Unlock Guide modal on 'u'")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)

	// Open & close Help modal (?)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = next.(Model)
	if !strings.Contains(m.View(), "HARDWARE & SAFETY CHEAT SHEET") {
		t.Error("expected cheat sheet modal on '?'")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if !strings.Contains(m.View(), "WORKFLOW STEPS") {
		t.Error("expected Esc to close cheat sheet back to main screen")
	}
}
