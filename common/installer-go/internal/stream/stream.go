// Package stream executes build and flash shell commands over a real PTY so the TUI
// can display live logs, build-stage progress, fastboot sparse-chunk bars, and in-TUI YES prompts
// while still writing verbatim logs to disk.
package stream

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"

	"github.com/creack/pty"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/flash"
)

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// StripANSI removes terminal escape sequences for clean log files and pattern matching.
func StripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

// BuildStage represents a parsed phase of 60-build-userdata.sh.
type BuildStage struct {
	Index int
	Total int
	Label string
}

var buildStages = []struct {
	needle string
	label  string
}{
	{"checking downloads", "Checking downloads (SHA-256)"},
	{"unpacking the root filesystem", "Unpacking root filesystem"},
	{"adding drivers, fixes", "Injecting drivers, fixes & first-boot"},
	{"packing userdata", "Packing ext4 userdata & sparse image"},
	{"built ", "Image built & checksummed"},
}

// ParseBuildStage matches known stage markers emitted by 60-build-userdata.sh.
func ParseBuildStage(line string) (BuildStage, bool) {
	clean := strings.ToLower(StripANSI(line))
	for i, st := range buildStages {
		if strings.Contains(clean, st.needle) {
			return BuildStage{Index: i + 1, Total: len(buildStages), Label: st.label}, true
		}
	}
	return BuildStage{}, false
}

// Event describes one live update emitted from a streaming command.
type Event struct {
	Line       string
	Label      string
	Percent    float64
	HasPercent bool
	// Prompt is non-empty when the script pauses waiting for "Type YES to continue:".
	Prompt  string
	ReplyCh chan string
}

// RunPTY runs cmds sequentially over a pseudo-terminal, teeing clean lines to logPath,
// parsing build stages / fastboot sparse chunks, and surfacing YES prompts via onEvent.
func RunPTY(
	ctx context.Context,
	cmds [][]string,
	env []string,
	dryLabel string,
	logPath string,
	onEvent func(Event),
) int {
	var logFile *os.File
	if logPath != "" {
		if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			logFile = f
			defer logFile.Close()
		}
	}

	totalCmds := len(cmds)
	for ci, args := range cmds {
		if ctx != nil && ctx.Err() != nil {
			return 130
		}
		if logFile != nil {
			_, _ = fmt.Fprintf(logFile, "\n$ %s%s\n", dryLabel, strings.Join(args, " "))
		}
		if onEvent != nil {
			onEvent(Event{
				Line:       fmt.Sprintf("$ %s%s", dryLabel, strings.Join(args, " ")),
				Label:      fmt.Sprintf("Step %d/%d: %s", ci+1, totalCmds, args[len(args)-1]),
				Percent:    float64(ci) / float64(max(1, totalCmds)),
				HasPercent: true,
			})
		}

		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Env = env
		ptmx, err := pty.Start(cmd)
		if err != nil {
			if onEvent != nil {
				onEvent(Event{Line: fmt.Sprintf("Failed to start command: %v", err)})
			}
			return 1
		}

		var mu sync.Mutex
		var pending strings.Builder
		flushLine := func(rawLine string) {
			clean := strings.TrimRight(StripANSI(rawLine), "\r\n")
			if clean == "" {
				return
			}
			if logFile != nil {
				_, _ = fmt.Fprintln(logFile, clean)
			}
			ev := Event{Line: clean}
			if bs, ok := ParseBuildStage(clean); ok {
				ev.Label = fmt.Sprintf("BUILD [%d/%d] %s", bs.Index, bs.Total, bs.Label)
				ev.Percent = float64(bs.Index) / float64(bs.Total)
				ev.HasPercent = true
			} else if sp, ok := flash.ParseSparseProgress(clean); ok {
				frac := float64(sp.Current) / float64(sp.Total)
				ev.Label = fmt.Sprintf("FLASH '%s' chunk %d/%d", sp.Partition, sp.Current, sp.Total)
				ev.Percent = (float64(ci) + frac) / float64(max(1, totalCmds))
				ev.HasPercent = true
			}
			if onEvent != nil {
				onEvent(ev)
			}
		}

		buf := make([]byte, 4096)
		for {
			n, rerr := ptmx.Read(buf)
			if n > 0 {
				chunk := string(buf[:n])
				mu.Lock()
				for _, ch := range chunk {
					if ch == '\n' || ch == '\r' {
						flushLine(pending.String())
						pending.Reset()
					} else {
						pending.WriteRune(ch)
					}
				}
				// Detect interactive YES prompt sitting without a trailing newline.
				cur := StripANSI(pending.String())
				if strings.Contains(cur, "Type YES to continue:") {
					promptText := strings.TrimSpace(cur)
					pending.Reset()
					mu.Unlock()
					replyCh := make(chan string, 1)
					if onEvent != nil {
						onEvent(Event{
							Line:    promptText,
							Label:   "WAITING FOR CONFIRMATION (Type YES)",
							Prompt:  promptText,
							ReplyCh: replyCh,
						})
					}
					select {
					case ans := <-replyCh:
						_, _ = io.WriteString(ptmx, ans+"\n")
					case <-ctx.Done():
						_, _ = io.WriteString(ptmx, "\x03")
					}
					mu.Lock()
				}
				mu.Unlock()
			}
			if rerr != nil {
				break
			}
		}
		mu.Lock()
		if pending.Len() > 0 {
			flushLine(pending.String())
			pending.Reset()
		}
		mu.Unlock()
		_ = ptmx.Close()

		if err := cmd.Wait(); err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				return ee.ExitCode()
			}
			return 1
		}
		if onEvent != nil {
			onEvent(Event{
				Label:      fmt.Sprintf("Completed step %d/%d", ci+1, totalCmds),
				Percent:    float64(ci+1) / float64(max(1, totalCmds)),
				HasPercent: true,
			})
		}
	}
	return 0
}
