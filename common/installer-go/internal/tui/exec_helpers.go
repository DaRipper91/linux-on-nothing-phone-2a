package tui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/core"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/firstboot"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/flash"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/phone"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/scan"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/setup"
)

// interactiveExec implements tea.ExecCommand so Bubble Tea cleanly releases the TTY
// for interactive terminal prompts (YES confirmations, sudo/ssh, build scripts) and snaps back.
type interactiveExec struct {
	fn     func(in io.Reader, out, errOut io.Writer) []string
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	result *[]string
}

func (e *interactiveExec) SetStdin(r io.Reader)  { e.stdin = r }
func (e *interactiveExec) SetStdout(w io.Writer) { e.stdout = w }
func (e *interactiveExec) SetStderr(w io.Writer) { e.stderr = w }

func (e *interactiveExec) Run() error {
	in := e.stdin
	if in == nil {
		in = os.Stdin
	}
	out := e.stdout
	if out == nil {
		out = os.Stdout
	}
	errOut := e.stderr
	if errOut == nil {
		errOut = os.Stderr
	}
	res := e.fn(in, out, errOut)
	if e.result != nil {
		*e.result = res
	}
	fmt.Fprint(out, "\nPress Enter to return to the menu. ")
	reader := bufio.NewReader(in)
	_, _ = reader.ReadString('\n')
	return nil
}

func makePromptReader(in io.Reader, out io.Writer) func(string) string {
	reader := bufio.NewReader(in)
	return func(prompt string) string {
		fmt.Fprint(out, prompt)
		line, _ := reader.ReadString('\n')
		return strings.TrimRight(line, "\r\n")
	}
}

func newPhoneModeExec(root string, res *[]string) *interactiveExec {
	return &interactiveExec{
		result: res,
		fn: func(in io.Reader, out, _ io.Writer) []string {
			sys, _ := scan.Recall(root)
			ready := phone.ToBootloader(phone.BootloaderDeps{
				Listening:   firstboot.Listening,
				KeyPath:     firstboot.KeyPath(root),
				DefaultUser: scan.DefaultUser(sys),
				Ask:         makePromptReader(in, out),
				Say:         func(s string) { fmt.Fprintln(out, s) },
			})
			if ready {
				return []string{"The phone is ready to install."}
			}
			return []string{"The phone is not in the bootloader."}
		},
	}
}

func newBuildExec(repo, root string, d core.Distro, st setup.Settings, res *[]string) *interactiveExec {
	return &interactiveExec{
		result: res,
		fn: func(_ io.Reader, out, errOut io.Writer) []string {
			fmt.Fprintf(out, "Building the %s image. This writes nothing to the phone.\n\n", d.Name)
			if freeGB, err := core.DiskFreeGB(root); err == nil && freeGB < core.MinBuildFreeGB {
				msg := fmt.Sprintf("Only %.1f GiB free under %s (need at least %.0f GiB to build safely).",
					freeGB, root, core.MinBuildFreeGB)
				fmt.Fprintln(out, msg)
				return []string{"Build cancelled: insufficient disk space.", msg}
			}
			if !st.Configured {
				fmt.Fprintln(out, "No password set in this session: the phone would keep 1234.")
			}
			script := filepath.Join(repo, d.Build)
			cmd := exec.Command("bash", script)
			cmd.Stdin = os.Stdin
			cmd.Stdout = out
			cmd.Stderr = errOut
			env := append(os.Environ(), "WORK_ROOT="+root)
			env = append(env, st.EnvVars()...)
			cmd.Env = env
			if err := cmd.Run(); err != nil {
				return []string{"Building failed. The messages above say why."}
			}
			return []string{"The image was built."}
		},
	}
}

func newInstallExec(repo, root string, d core.Distro, mode core.InstallMode, dry bool, system string, wantWatch *bool, res *[]string) *interactiveExec {
	return &interactiveExec{
		result: res,
		fn: func(in io.Reader, out, _ io.Writer) []string {
			kind := "install"
			if dry {
				kind = "dry-run"
			}
			logPath, err := flash.NewLog(kind, root)
			if err != nil {
				return []string{fmt.Sprintf("Cannot create log file: %v", err)}
			}
			fmt.Fprintf(out, "%s\n%s\nLog: %s\n\n", mode.Name, mode.About, logPath)
			ask := makePromptReader(in, out)
			if !dry {
				ready := phone.ToBootloader(phone.BootloaderDeps{
					Listening:   firstboot.Listening,
					KeyPath:     firstboot.KeyPath(root),
					DefaultUser: scan.DefaultUser(system),
					Ask:         ask,
					Say:         func(s string) { fmt.Fprintln(out, s) },
				})
				if !ready {
					return []string{"Nothing was written: the phone is not in the bootloader."}
				}
				ok, msgs := flash.Preflight(d, mode, root, nil, nil)
				for _, m := range msgs {
					fmt.Fprintln(out, m)
				}
				if !ok {
					return append([]string{"Nothing was written.", ""}, msgs...)
				}
			}
			cmds := flash.Commands(d, mode, repo, root)
			code := flash.RunSteps(cmds, flash.ScriptEnv(dry, root), dry, logPath)
			if code != 0 {
				return []string{fmt.Sprintf("Stopped with an error. See %s", logPath)}
			}
			if dry {
				return []string{fmt.Sprintf("Dry run finished; nothing was written. Log: %s", logPath)}
			}
			if mode.Leaves != "" {
				_ = scan.Remember(mode.Leaves, root)
			}
			ans := strings.ToLower(strings.TrimSpace(ask("\nRestart the phone now and watch it start? [Y/n] ")))
			if ans != "n" {
				c := exec.Command("fastboot", "reboot")
				c.Stdout = out
				c.Stderr = os.Stderr
				_ = c.Run()
				if wantWatch != nil {
					*wantWatch = true
				}
				return []string{fmt.Sprintf("Written and rebooting. Starting first-boot watch... Log: %s", logPath)}
			}
			return []string{fmt.Sprintf("Written. Restart with: fastboot reboot. Log: %s", logPath)}
		},
	}
}
