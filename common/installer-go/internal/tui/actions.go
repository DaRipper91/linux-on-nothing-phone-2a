package tui

import (
	"fmt"
	"strings"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/flash"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/setup"
)

// Action describes one workflow menu item and its contextual guidance.
type Action struct {
	Num        int
	Hotkey     string
	Key        string
	Name       string
	Badge      string
	What       string
	Safety     string
	Tip        string
	NeedsBuild bool
	NeedsReady bool
}

// Actions lists all 10 workflow steps matching Python hints.ACTIONS with rich live hints.
var Actions = []Action{
	{
		Num: 1, Hotkey: "1", Key: "check", Name: "Check computer and phone", Badge: "SAFE",
		What:   "Checks host tools (adb, fastboot, img2simg, mke2fs), free disk space, and USB fastboot/adb status.",
		Safety: "Read-only — writes nothing to your PC or phone.",
		Tip:    "Start here first. Confirms product k6886v1_64, unlocked bootloader, and disk headroom.",
	},
	{
		Num: 2, Hotkey: "2", Key: "scan", Name: "Scan the phone", Badge: "SAFE",
		What:   "Identifies which OS is currently on the phone (Nothing OS, Droidian, Sailfish, UT, FuriOS, Arch) and remembers it.",
		Safety: "Read-only — probes getprop or SSH banner/os-release and saves workshop/phone-system.json.",
		Tip:    "Lets Install flag modes as [RECOMMENDED] vs [NOT SUITABLE]. You can also correct it manually.",
	},
	{
		Num: 3, Hotkey: "3", Key: "mode", Name: "Get the phone ready (find its mode)", Badge: "REBOOT",
		What:   "Detects Android, Linux SSH, recovery, fastbootd, or bootloader and offers to reboot into bootloader.",
		Safety: "May reboot the phone after asking — flashes nothing.",
		Tip:    "Use a data-capable USB cable and unplug other phones first. Falls back to Vol Down + Power steps.",
	},
	{
		Num: 4, Hotkey: "4", Key: "files", Name: "Check downloaded files", Badge: "SAFE",
		What:   "Verifies SHA-256 checksums for stock 2.6 firmware, distro downloads, and boot images under workshop/.",
		Safety: "Read-only — hashes files locally with live MB/s progress.",
		Tip:    "Run before building or flashing to catch missing or corrupt downloads early.",
	},
	{
		Num: 5, Hotkey: "5", Key: "plan", Name: "Show the install plan", Badge: "SAFE",
		What:   "Lists every install step in order and marks what is built vs NOT BUILT YET.",
		Safety: "Read-only — flashing touches only slot a & userdata; NEVER preloader or lk.",
		Tip:    "Inspect this on WIP distros to see which standalone pieces are still missing.",
	},
	{
		Num: 6, Hotkey: "6", Key: "setup", Name: "Set password and SSH", Badge: "PC ONLY",
		What:       "Configures phone lock/login password, SSH on/off, and SSH public keys for the next build.",
		Safety:     "Memory-only until Step 7 builds the image (stages workshop/installer_authorized_keys).",
		Tip:        "Digits are easiest on the lock screen. Passwords under 6 chars enforce SSH key-only login.",
		NeedsBuild: true,
	},
	{
		Num: 7, Hotkey: "7", Key: "build", Name: "Build the userdata image", Badge: "PC ONLY",
		What:       "Streams the distro's build script live inside the TUI and writes userdata.sparse.img + SHA256SUMS.",
		Safety:     "Host-only — writes only to workshop/build/ (checks >= 18 GiB free first).",
		Tip:        "Run Step 6 first so the phone doesn't keep default password 1234. Takes several minutes.",
		NeedsBuild: true,
	},
	{
		Num: 8, Hotkey: "8", Key: "install", Name: "Install / Flash / Return to stock", Badge: "WRITES PHONE",
		What:       "Choose System only, Full from stock, Repair boot, or Return to stock, then Dry Run or Do It.",
		Safety:     "WRITES TO PHONE — streams live with sparse-chunk progress & in-TUI YES confirmation modal.",
		Tip:        "Always run Dry Run first; every command and output line saves to workshop/logs/.",
		NeedsReady: true,
	},
	{
		Num: 9, Hotkey: "9", Key: "watch", Name: "Watch the phone and check it", Badge: "SAFE",
		What:       "Monitors USB (10.15.19.82) for up to 25 min across first-boot restarts, then runs phone_checks.sh.",
		Safety:     "Read-only SSH checks; scrubs MAC/IMEI/serial/IPs before saving workshop/logs/installer-report-*.log.",
		Tip:        "Phone restarts twice on first boot. Alerts immediately if rescue telnet (192.168.2.15) opens.",
		NeedsReady: true,
	},
	{
		Num: 10, Hotkey: "0", Key: "grow", Name: "Grow system storage (after install)", Badge: "WRITES PHONE",
		What:       "Grows Droidian's rootfs from 8 GB to a chosen GB size (or maximum safe size) while the phone runs.",
		Safety:     "Runs common/installer/grow-system.py over SSH with sudo (phone asks for password).",
		Tip:        "Run after first boot succeeds. Leave size blank for as big as safely fits.",
		NeedsReady: true,
	},
}

// Available reports whether action is runnable for the selected distro.
func (a Action) Available(d core.Distro) bool {
	if a.NeedsBuild && d.Build == "" {
		return false
	}
	if a.NeedsReady && !core.ReadyToInstall(d) {
		return false
	}
	return true
}

// DynamicTip tailors the hint for action based on distro readiness, session settings, and built image state.
func (a Action) DynamicTip(d core.Distro, st setup.Settings, root string) string {
	if !a.Available(d) {
		return fmt.Sprintf("Unavailable for %s yet — open Step 5 (Show the install plan) to see remaining standalone work.", d.Name)
	}
	switch a.Key {
	case "setup":
		if st.Configured {
			return fmt.Sprintf("Currently configured: %s. Running again replaces it for the next build.", st.Summary())
		}
		return a.Tip
	case "build":
		if !st.Configured {
			return "Heads-up: Step 6 hasn't been set in this session — building now would keep default password 1234."
		}
		if flash.ImageBuilt(d, root) {
			return "An image already exists in workshop/build/. Rebuilding will replace it with your current Step 6 settings."
		}
		return a.Tip
	case "install":
		if !flash.ImageBuilt(d, root) {
			return "Heads-up: userdata.sparse.img isn't built yet — run Step 7 first, or pick Repair startup files / Return to stock."
		}
		if len(d.Modes) > 0 {
			names := make([]string, 0, len(d.Modes))
			for _, m := range d.Modes {
				names = append(names, strings.SplitN(m.Name, "(", 2)[0])
			}
			return "Available modes: " + strings.Join(names, " · ") + ". Always run Dry Run first."
		}
	}
	return a.Tip
}

// NextRecommendedStep suggests the next logical workflow step (1-10) for first-time guidance.
func NextRecommendedStep(d core.Distro, st setup.Settings, phoneMode string, imageBuilt bool) (int, string) {
	if !core.ReadyToInstall(d) {
		return 5, "Step 5: Show install plan (WIP distro)"
	}
	if !st.Configured && !imageBuilt {
		return 6, "Step 6: Set password & SSH"
	}
	if !imageBuilt {
		return 7, "Step 7: Build userdata image"
	}
	if phoneMode != "bootloader" && phoneMode != "linux" {
		return 3, "Step 3: Get phone to bootloader"
	}
	if phoneMode == "bootloader" {
		return 8, "Step 8: Install (Dry Run first)"
	}
	return 9, "Step 9: Watch & check phone"
}
