// Package setup manages in-memory build configuration (password hash, SSH toggle,
// and authorized_keys staging) for the next userdata image build.
package setup

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/firstboot"
)

// MinSSHPasswordLen matches Python tui.SHORT: shorter passwords disable SSH password login.
const MinSSHPasswordLen = 6

// Settings holds in-memory configuration passed as env vars to the image build script.
type Settings struct {
	Configured   bool
	SSH          string // "on" or "off"
	SSHPassword  string // "on" or "off"
	PasswordHash string
	SSHKeysFile  string
	ShortNote    bool
}

// EnvVars returns KEY=VALUE entries to merge into the build script environment.
func (s Settings) EnvVars() []string {
	if !s.Configured {
		return nil
	}
	return []string{
		"SSH=" + s.SSH,
		"SSH_PASSWORD=" + s.SSHPassword,
		"PASSWORD_HASH=" + s.PasswordHash,
		"SSH_KEYS=" + s.SSHKeysFile,
	}
}

// Summary returns a short status string for the TUI status strip.
func (s Settings) Summary() string {
	if !s.Configured {
		return "not set (keeps 1234)"
	}
	if s.SSH == "off" {
		return "set (SSH off)"
	}
	if s.SSHPassword == "off" {
		return "set (SSH keys-only)"
	}
	return "set (SSH on)"
}

// DiscoverPublicKeys returns existing ~/.ssh/*.pub files for quick selection.
func DiscoverPublicKeys() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	matches, err := filepath.Glob(filepath.Join(home, ".ssh", "*.pub"))
	if err != nil {
		return nil
	}
	sort.Strings(matches)
	return matches
}

// HashPassword produces a SHA-512 crypt hash using openssl passwd -6 -stdin.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	cmd := exec.Command("openssl", "passwd", "-6", "-stdin")
	cmd.Stdin = strings.NewReader(password + "\n")
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("openssl passwd failed: %w (%s)", err, strings.TrimSpace(errBuf.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// ExpandHome replaces a leading ~/ with the user's home directory.
func ExpandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

// Configure hashes the password, ensures workshop/installer_key, writes installer_authorized_keys,
// and returns the staged Settings.
func Configure(root string, sshOn bool, password, confirm, extraKeyPath string) (Settings, []string, error) {
	if password == "" || password != confirm {
		return Settings{}, nil, errors.New("empty password, or the two entries differ")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return Settings{}, nil, err
	}
	keyPath, err := firstboot.EnsureKey(root)
	if err != nil {
		return Settings{}, nil, err
	}
	pubRaw, err := os.ReadFile(keyPath + ".pub")
	if err != nil {
		return Settings{}, nil, fmt.Errorf("read installer key: %w", err)
	}
	keys := []string{strings.TrimRight(string(pubRaw), "\r\n")}
	extra := strings.TrimSpace(extraKeyPath)
	if extra != "" {
		extraRaw, err := os.ReadFile(ExpandHome(extra))
		if err != nil {
			return Settings{}, nil, fmt.Errorf("read SSH key %s: %w", extra, err)
		}
		keys = append(keys, strings.TrimRight(string(extraRaw), "\r\n"))
	}
	keyFile := filepath.Join(root, "installer_authorized_keys")
	if err := os.MkdirAll(filepath.Dir(keyFile), 0o755); err != nil {
		return Settings{}, nil, err
	}
	content := strings.Join(keys, "\n") + "\n"
	if err := os.WriteFile(keyFile, []byte(content), 0o644); err != nil {
		return Settings{}, nil, fmt.Errorf("write %s: %w", keyFile, err)
	}

	sshVal := "on"
	if !sshOn {
		sshVal = "off"
	}
	sshPw := "on"
	short := len(password) < MinSSHPasswordLen
	if short {
		sshPw = "off"
	}
	s := Settings{
		Configured:   true,
		SSH:          sshVal,
		SSHPassword:  sshPw,
		PasswordHash: hash,
		SSHKeysFile:  keyFile,
		ShortNote:    short,
	}
	notes := []string{"Set. Now choose 'Build the userdata image'."}
	if short {
		notes = append(notes, "That is a short password (< 6 chars), so SSH will accept keys only.")
	}
	return s, notes, nil
}
