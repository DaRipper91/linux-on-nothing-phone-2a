package tui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/firstboot"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/phone"
	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/scan"
)

// interactiveExec implements tea.ExecCommand so Bubble Tea cleanly releases the TTY
// for interactive terminal commands (SSH/sudo/telnet/reboot-to-bootloader) and snaps back.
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

func newPhoneModeExec(root, defaultSystem string, readyOut *bool, res *[]string) *interactiveExec {
	return &interactiveExec{
		result: res,
		fn: func(in io.Reader, out, _ io.Writer) []string {
			sys := defaultSystem
			if sys == "" {
				sys, _ = scan.Recall(root)
			}
			ready := phone.ToBootloader(phone.BootloaderDeps{
				Listening:   firstboot.Listening,
				KeyPath:     firstboot.KeyPath(root),
				DefaultUser: scan.DefaultUser(sys),
				Ask:         makePromptReader(in, out),
				Say:         func(s string) { fmt.Fprintln(out, s) },
			})
			if readyOut != nil {
				*readyOut = ready
			}
			if ready {
				return []string{"The phone is ready to install."}
			}
			return []string{"The phone is not in the bootloader."}
		},
	}
}

func newGrowExec(repo, root string, res *[]string) *interactiveExec {
	return &interactiveExec{
		result: res,
		fn: func(in io.Reader, out, _ io.Writer) []string {
			ask := makePromptReader(in, out)
			size := strings.TrimSpace(ask("Size in GB, or Enter for as big as safely possible: "))
			if size != "" {
				if _, err := strconv.Atoi(size); err != nil {
					return []string{"That is not a number. Nothing was changed."}
				}
			}
			fmt.Fprintln(out, "The phone may ask for your password.")
			if firstboot.GrowSystem(repo, root, size) {
				return []string{"The system storage is done."}
			}
			return []string{"It did not work; the messages above say why."}
		},
	}
}

func newRescueTelnetExec(res *[]string) *interactiveExec {
	return &interactiveExec{
		result: res,
		fn: func(_ io.Reader, out, errOut io.Writer) []string {
			fmt.Fprintf(out, "Connecting to rescue shell at telnet %s (Ctrl+] then quit to exit)...\n\n", phone.RescueIP)
			cmd := exec.Command("telnet", phone.RescueIP)
			cmd.Stdin = os.Stdin
			cmd.Stdout = out
			cmd.Stderr = errOut
			if err := cmd.Run(); err != nil {
				return []string{
					fmt.Sprintf("Rescue telnet exited: %v", err),
					fmt.Sprintf("Tip: ensure 'telnet' is installed and the phone is offering %s:23.", phone.RescueIP),
				}
			}
			return []string{"Returned from rescue shell."}
		},
	}
}
