package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigureAndShortPasswordRule(t *testing.T) {
	tmp := t.TempDir()
	extra := filepath.Join(tmp, "user.pub")
	if err := os.WriteFile(extra, []byte("ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAITest user@host\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Empty / mismatch rejected
	if _, _, err := Configure(tmp, true, "1234", "9999", ""); err == nil {
		t.Fatal("expected mismatch password to fail")
	}

	// Short password (< 6) disables SSH password login
	st, notes, err := Configure(tmp, true, "1234", "1234", extra)
	if err != nil {
		t.Fatalf("Configure short: %v", err)
	}
	if !st.Configured || st.SSH != "on" || st.SSHPassword != "off" || !strings.HasPrefix(st.PasswordHash, "$6$") {
		t.Fatalf("unexpected short settings: %+v", st)
	}
	if len(notes) < 2 {
		t.Errorf("expected short-password note, got %v", notes)
	}
	authRaw, err := os.ReadFile(st.SSHKeysFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(authRaw), "n2a-installer") || !strings.Contains(string(authRaw), "user@host") {
		t.Fatalf("expected both installer and user keys in authorized_keys, got:\n%s", string(authRaw))
	}

	// Longer password (>= 6) enables SSH password login
	st2, _, err := Configure(tmp, true, "123456", "123456", "")
	if err != nil {
		t.Fatalf("Configure long: %v", err)
	}
	if st2.SSHPassword != "on" {
		t.Fatalf("expected SSH_PASSWORD=on for 6+ char password, got %+v", st2)
	}
}
