package stream

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStripANSIAndParseBuildStage(t *testing.T) {
	raw := "\x1b[36m[info]\x1b[0m packing userdata"
	if got := StripANSI(raw); got != "[info] packing userdata" {
		t.Fatalf("StripANSI=%q", got)
	}
	bs, ok := ParseBuildStage(raw)
	if !ok || bs.Index != 4 || bs.Total != 5 {
		t.Fatalf("ParseBuildStage=%+v ok=%v", bs, ok)
	}
}

func TestRunPTYStreamsAndHandlesYESPrompt(t *testing.T) {
	tmp := t.TempDir()
	logPath := filepath.Join(tmp, "pty.log")
	script := `
printf '[info] checking downloads\n'
printf "Sending sparse 'userdata' 2/4 (262140 KB)\n"
read -r -p "Flash slot a? Type YES to continue: " ans
if [ "$ans" = "YES" ]; then
  printf 'CONFIRMED_OK\n'
else
  printf 'ABORTED\n'
  exit 2
fi
`
	var sawStage, sawSparse, sawPrompt, sawConfirmed bool
	code := RunPTY(context.Background(), [][]string{{"bash", "-c", script}}, os.Environ(), "DRY_RUN=0 ", logPath, func(ev Event) {
		if strings.Contains(ev.Label, "BUILD [1/5]") {
			sawStage = true
		}
		if strings.Contains(ev.Label, "FLASH 'userdata' chunk 2/4") {
			sawSparse = true
		}
		if ev.Prompt != "" && ev.ReplyCh != nil {
			sawPrompt = true
			ev.ReplyCh <- "YES"
		}
		if strings.Contains(ev.Line, "CONFIRMED_OK") {
			sawConfirmed = true
		}
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !sawStage || !sawSparse || !sawPrompt || !sawConfirmed {
		t.Fatalf("missing PTY events: stage=%v sparse=%v prompt=%v confirmed=%v", sawStage, sawSparse, sawPrompt, sawConfirmed)
	}
	rawLog, err := os.ReadFile(logPath)
	if err != nil || !strings.Contains(string(rawLog), "CONFIRMED_OK") {
		t.Fatalf("expected clean log output, err=%v log=%q", err, string(rawLog))
	}
}
