// Package phone detects which USB/network mode the Nothing Phone (2a) is in
// and guides or commands it into the fastboot bootloader.
package phone

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
)

const (
	// PhoneIP is the USB gadget SSH address of a running Linux distro.
	PhoneIP = "10.15.19.82"
	// RescueIP is the initramfs rescue telnet address when startup fails.
	RescueIP = "192.168.2.15"
	// DefaultBootloaderWait is how long to wait for the phone to appear in fastboot (PR #21: 240s).
	DefaultBootloaderWait = 240 * time.Second
)

// AndroidNames lists device/model strings Android and recoveries report for Phone (2a).
var AndroidNames = []string{"pacman", "a142"}

// Buttons gives the hardware button combo for forcing bootloader mode.
var Buttons = []string{
	"Power the phone off (hold Power for about 10 seconds if it is stuck).",
	"Then hold Volume Down + Power with the USB cable connected.",
}

// Modes maps detected state identifiers to human descriptions.
var Modes = map[string]string{
	"bootloader":   "In the bootloader (fastboot). This is what installing needs.",
	"fastbootd":    "In fastbootd, the recovery-side fastboot.",
	"android":      "Android is running, with USB debugging on.",
	"recovery":     "In a recovery, with adb.",
	"sideload":     "In a recovery, waiting for a sideload.",
	"unauthorized": "Android has not allowed this computer. Accept the prompt on the phone.",
	"offline":      "adb sees a device but it is not answering. Reconnect the cable.",
	"linux":        "A Linux system is answering on the USB network.",
	"rescue":       "The startup image could not boot and is offering its rescue shell.",
	"several":      "More than one device is connected. Unplug the others first.",
	"none":         "Nothing detected. It may be off, charging, still starting, or on a charge-only cable.",
}

// DeviceEntry is a (serial, state) pair from adb devices or fastboot devices.
type DeviceEntry struct {
	Serial string
	State  string
}

// ListeningFunc reports whether host:port accepts a TCP connection.
type ListeningFunc func(host string, port int) bool

// Listed parses "serial\tstate" rows from adb devices or fastboot devices.
func Listed(output string) []DeviceEntry {
	var out []DeviceEntry
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) == 0 {
			continue
		}
		out = append(out, DeviceEntry{
			Serial: strings.TrimSpace(parts[0]),
			State:  fields[0],
		})
	}
	return out
}

// Detect returns the current phone mode key from Modes.
func Detect(run core.Runner, listening ListeningFunc) string {
	if run == nil {
		run = core.RunCmd
	}
	fast := Listed(run([]string{"fastboot", "devices"}))
	android := Listed(run([]string{"adb", "devices"}))
	if len(fast)+len(android) > 1 {
		return "several"
	}
	if len(fast) > 0 {
		userspace := core.FastbootVar("is-userspace", run([]string{"fastboot", "getvar", "is-userspace"}))
		if userspace == "yes" {
			return "fastbootd"
		}
		return "bootloader"
	}
	if len(android) > 0 {
		state := android[0].State
		if state == "device" {
			return "android"
		}
		if _, ok := Modes[state]; ok {
			return state
		}
		return "offline"
	}
	if listening != nil {
		if listening(PhoneIP, 22) {
			return "linux"
		}
		if listening(RescueIP, 23) {
			return "rescue"
		}
	}
	return "none"
}

// Is2a queries Android props. Returns *true, *false, or nil if unreadable.
func Is2a(run core.Runner) *bool {
	if run == nil {
		run = core.RunCmd
	}
	props := []string{"ro.product.device", "ro.product.model"}
	names := make([]string, 0, len(props))
	for _, p := range props {
		v := strings.ToLower(strings.TrimSpace(run([]string{"adb", "shell", "getprop", p})))
		names = append(names, v)
		for _, want := range AndroidNames {
			if v == want {
				t := true
				return &t
			}
		}
	}
	for _, v := range names {
		if v != "" && !strings.Contains(v, "error") {
			f := false
			return &f
		}
	}
	return nil
}

// LinuxCommand builds the interactive SSH command to reboot a Linux phone into bootloader.
func LinuxCommand(user, keyPath string) []string {
	cmd := []string{
		"ssh", "-t",
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
	}
	if keyPath != "" {
		if info, err := os.Stat(keyPath); err == nil && !info.IsDir() {
			cmd = append(cmd, "-i", keyPath)
		}
	}
	// Sailfish uses devel-su; Debian/Ubuntu/Arch distros use sudo.
	return append(cmd,
		fmt.Sprintf("%s@%s", user, PhoneIP),
		"if command -v devel-su >/dev/null; then devel-su reboot bootloader; else sudo reboot bootloader; fi",
	)
}

// WaitForBootloader polls fastboot devices for up to timeout.
func WaitForBootloader(timeout time.Duration, run core.Runner, sleep func(time.Duration), now func() time.Time) bool {
	if run == nil {
		run = core.RunCmd
	}
	if sleep == nil {
		sleep = time.Sleep
	}
	if now == nil {
		now = time.Now
	}
	end := now().Add(timeout)
	for now().Before(end) {
		if len(Listed(run([]string{"fastboot", "devices"}))) > 0 {
			return true
		}
		sleep(3 * time.Second)
	}
	return false
}

// BootloaderDeps holds injectable I/O hooks for ToBootloader (used in CLI and tests).
type BootloaderDeps struct {
	Run         core.Runner
	Listening   ListeningFunc
	KeyPath     string
	DefaultUser string
	Ask         func(prompt string) string
	Say         func(msg string)
	Call        func(cmd []string) int
	Wait        func() bool
	Sleep       func(time.Duration)
}

func runInteractive(cmd []string) int {
	c := exec.Command(cmd[0], cmd[1:]...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		return 1
	}
	return 0
}

func yes(ask func(string) string, question string) bool {
	return strings.ToLower(strings.TrimSpace(ask(question+" [y/N] "))) == "y"
}

// ToBootloader reports the phone's mode and interactively guides/commands it into bootloader.
func ToBootloader(deps BootloaderDeps) bool {
	if deps.Run == nil {
		deps.Run = core.RunCmd
	}
	if deps.Say == nil {
		deps.Say = func(s string) { fmt.Println(s) }
	}
	if deps.Call == nil {
		deps.Call = runInteractive
	}
	if deps.Sleep == nil {
		deps.Sleep = time.Sleep
	}
	if deps.Wait == nil {
		deps.Wait = func() bool {
			return WaitForBootloader(DefaultBootloaderWait, deps.Run, deps.Sleep, time.Now)
		}
	}
	if deps.DefaultUser == "" {
		deps.DefaultUser = "droidian"
	}

	mode := Detect(deps.Run, deps.Listening)
	deps.Say(Modes[mode])
	if mode == "bootloader" {
		return true
	}
	if mode == "several" || mode == "unauthorized" || mode == "offline" {
		return false
	}

	var command []string
	switch mode {
	case "fastbootd":
		command = []string{"fastboot", "reboot", "bootloader"}
	case "android", "recovery", "sideload":
		var known *bool
		if mode != "sideload" {
			known = Is2a(deps.Run)
		}
		if known != nil && !*known {
			deps.Say("That device is not a Nothing Phone (2a). Nothing was sent to it.")
			return false
		}
		if known == nil && !yes(deps.Ask, "Its model could not be read. Is it your Phone (2a)?") {
			return false
		}
		command = []string{"adb", "reboot", "bootloader"}
	case "linux":
		deps.Say("User names: droidian, defaultuser (Sailfish), phablet (Ubuntu Touch), alarm (Arch), furios (FuriOS).")
		user := strings.TrimSpace(deps.Ask(fmt.Sprintf("Linux user name on the phone [%s]: ", deps.DefaultUser)))
		if user == "" {
			user = deps.DefaultUser
		}
		command = LinuxCommand(user, deps.KeyPath)
	}

	if len(command) > 0 {
		if !yes(deps.Ask, "Restart the phone into the bootloader now?") {
			return false
		}
		deps.Call(command)
		if mode == "linux" {
			deps.Sleep(15 * time.Second)
		}
		if mode == "linux" && deps.Listening != nil && deps.Listening(PhoneIP, 22) {
			deps.Say("The phone did not restart: the login or password was refused. Use the buttons:")
		} else {
			deps.Say("Waiting for the bootloader...")
			if deps.Wait() {
				deps.Say("The phone is in the bootloader.")
				return true
			}
			deps.Say("It did not appear. Use the buttons instead:")
		}
		for _, line := range Buttons {
			deps.Say("  " + line)
		}
		deps.Ask("Press Enter once you have done that. ")
		if deps.Wait() {
			deps.Say("The phone is in the bootloader.")
			return true
		}
		deps.Say("Still not seen. Try another cable or port.")
		return false
	}

	deps.Say("No command can move it from here. Use the buttons:")
	for _, line := range Buttons {
		deps.Say("  " + line)
	}
	deps.Ask("Press Enter once you have done that. ")
	if deps.Wait() {
		deps.Say("The phone is in the bootloader.")
		return true
	}
	deps.Say("Still not seen. Try another cable or port.")
	return false
}
