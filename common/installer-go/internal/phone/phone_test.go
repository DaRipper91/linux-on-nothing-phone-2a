package phone

import (
	"strings"
	"testing"
	"time"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
)

func state(fast, adb, userspace, device string, ssh bool) (core.Runner, ListeningFunc) {
	ans := map[string]string{
		"fastboot devices":                    fast,
		"adb devices":                         "List of devices attached\n" + adb,
		"fastboot getvar is-userspace":        "is-userspace: " + userspace + "\n",
		"adb shell getprop ro.product.device": device,
	}
	r := func(cmd []string) string { return ans[strings.Join(cmd, " ")] }
	l := func(_ string, port int) bool { return ssh && port == 22 }
	return r, l
}

func TestDetectModes(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"bootloader", func() string { r, l := state("x\tfastboot\n", "", "no", "", false); return Detect(r, l) }(), "bootloader"},
		{"fastbootd", func() string { r, l := state("x\tfastboot\n", "", "yes", "", false); return Detect(r, l) }(), "fastbootd"},
		{"android", func() string { r, l := state("", "x\tdevice\n", "", "", false); return Detect(r, l) }(), "android"},
		{"recovery", func() string { r, l := state("", "x\trecovery\n", "", "", false); return Detect(r, l) }(), "recovery"},
		{"unauthorized", func() string { r, l := state("", "x\tunauthorized\n", "", "", false); return Detect(r, l) }(), "unauthorized"},
		{"several", func() string { r, l := state("", "x\tdevice\ny\tdevice\n", "", "", false); return Detect(r, l) }(), "several"},
		{"linux", func() string { r, l := state("", "", "", "", true); return Detect(r, l) }(), "linux"},
		{"none", func() string { r, l := state("", "", "", "", false); return Detect(r, l) }(), "none"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestToBootloaderFlows(t *testing.T) {
	var sent [][]string
	move := func(ans, fast, adb, userspace, device string) bool {
		sent = nil
		r, l := state(fast, adb, userspace, device, false)
		return ToBootloader(BootloaderDeps{
			Run: r, Listening: l,
			Ask:  func(string) string { return ans },
			Say:  func(string) {},
			Call: func(c []string) int { sent = append(sent, c); return 0 },
			Wait: func() bool { return true },
			Sleep: func(time.Duration) {},
		})
	}

	if !move("y", "", "x\tdevice\n", "", "Pacman\n") || len(sent) != 1 || strings.Join(sent[0], " ") != "adb reboot bootloader" {
		t.Fatalf("android pacman reboot failed: sent=%v", sent)
	}
	if move("y", "", "x\tdevice\n", "", "blazer\n") || len(sent) != 0 {
		t.Fatalf("wrong phone should be refused: sent=%v", sent)
	}
	if move("n", "", "x\tdevice\n", "", "Pacman\n") || len(sent) != 0 {
		t.Fatalf("declined reboot should send nothing: sent=%v", sent)
	}
	if !move("y", "x\tfastboot\n", "", "yes", "") || len(sent) != 1 || strings.Join(sent[0], " ") != "fastboot reboot bootloader" {
		t.Fatalf("fastbootd reboot failed: sent=%v", sent)
	}

	// Linux SSH reboot succeeds (stops listening after call)
	sent = nil
	calls := 0
	r, _ := state("", "", "", "", false)
	ok := ToBootloader(BootloaderDeps{
		Run: r,
		Listening: func(_ string, port int) bool {
			if port != 22 {
				return false
			}
			calls++
			return calls == 1
		},
		Ask:   func(string) string { return "y" },
		Say:   func(string) {},
		Call:  func(c []string) int { sent = append(sent, c); return 0 },
		Wait:  func() bool { return true },
		Sleep: func(time.Duration) {},
	})
	if !ok || len(sent) != 1 || sent[0][0] != "ssh" {
		t.Fatalf("linux reboot failed: ok=%v sent=%v", ok, sent)
	}

	// Linux SSH refused -> goes straight to button fallback message
	var said []string
	r2, l2 := state("", "", "", "", true)
	ok = ToBootloader(BootloaderDeps{
		Run: r2, Listening: l2,
		Ask:   func(string) string { return "y" },
		Say:   func(s string) { said = append(said, s) },
		Call:  func(c []string) int { return 0 },
		Wait:  func() bool { return false },
		Sleep: func(time.Duration) {},
	})
	if ok {
		t.Fatal("expected refused linux login to fail")
	}
	foundRefused := false
	for _, s := range said {
		if strings.Contains(s, "refused") {
			foundRefused = true
		}
	}
	if DefaultBootloaderWait != 240*time.Second {
		t.Fatalf("DefaultBootloaderWait=%v want 240s", DefaultBootloaderWait)
	}
	if !foundRefused {
		t.Fatalf("expected 'refused' message, got %v", said)
	}
}
