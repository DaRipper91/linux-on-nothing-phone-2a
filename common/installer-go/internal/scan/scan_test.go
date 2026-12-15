package scan

import (
	"strings"
	"testing"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
)

func TestReleaseAndBannerDetection(t *testing.T) {
	if got := FromRelease("NAME=\"Droidian GNU/Linux\"\nID=droidian\n"); got != "droidian" {
		t.Errorf("FromRelease droidian=%q", got)
	}
	if got := FromRelease("PRETTY_NAME=\"FuriOS 13\"\nID=debian\n"); got != "furios" {
		t.Errorf("FromRelease furios=%q", got)
	}
	if got := FromRelease("ID=sailfishos\n"); got != "sailfish" {
		t.Errorf("FromRelease sailfish=%q", got)
	}
	if got := FromBanner("SSH-2.0-OpenSSH_8.9p1 Ubuntu-3"); len(got) != 1 || got[0] != "ubuntu-touch" {
		t.Errorf("FromBanner ubuntu=%v", got)
	}
	if got := FromBanner("SSH-2.0-OpenSSH_9.2p1 Debian-2"); len(got) != 2 || got[0] != "droidian" || got[1] != "furios" {
		t.Errorf("FromBanner debian=%v", got)
	}
}

func TestScanMemoryAndFit(t *testing.T) {
	tmp := t.TempDir()
	ans := map[string]string{
		"adb devices":                            "List of devices attached\nx\tdevice\n",
		"adb shell getprop ro.product.device":    "pacman\n",
		"adb shell getprop ro.build.display.id":  "Pacman-U2.6-240828\n",
		"adb shell getprop ro.build.version.release": "14\n",
	}
	r := func(cmd []string) string { return ans[strings.Join(cmd, " ")] }

	res := Scan(Deps{Run: r, Root: tmp})
	if res.System != "nothing-os" || !strings.Contains(res.Detail, "not been solved") {
		t.Fatalf("unexpected android scan: %+v", res)
	}

	// Reboot to bootloader -> should recall remembered nothing-os
	fbAns := map[string]string{
		"fastboot devices":             "x\tfastboot\n",
		"fastboot getvar is-userspace": "is-userspace: no\n",
	}
	res2 := Scan(Deps{Run: func(c []string) string { return fbAns[strings.Join(c, " ")] }, Root: tmp})
	if res2.System != "nothing-os" || res2.Seen == "" {
		t.Fatalf("expected recalled system in bootloader, got %+v", res2)
	}

	mode := core.InstallMode{
		Name:        "Full",
		Recommended: []string{"nothing-os", "android"},
		NotFor:      []string{"sailfish"},
	}
	if Fit(mode, "nothing-os") != "recommended" {
		t.Error("expected recommended")
	}
	if Fit(mode, "sailfish") != "not suitable" {
		t.Error("expected not suitable")
	}
	if Fit(mode, "droidian") != "" {
		t.Error("expected neutral fit")
	}
}
