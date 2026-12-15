package rescue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportBugReportScrubsIdentifiers(t *testing.T) {
	tmp := t.TempDir()
	logsDir := filepath.Join(tmp, "logs")
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dirty := "mac aa:bb:cc:dd:ee:ff imei 356938035643809 serialno=SECRET99 ip 192.168.1.55 usb 10.15.19.82\n"
	if err := os.WriteFile(filepath.Join(logsDir, "installer-dry-run-20261215-000001.log"), []byte(dirty), 0o644); err != nil {
		t.Fatal(err)
	}

	outPath, summary, err := ExportBugReport(tmp, tmp)
	if err != nil {
		t.Fatalf("ExportBugReport: %v", err)
	}
	if len(summary) == 0 {
		t.Fatal("expected summary lines")
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, secret := range []string{"aa:bb:cc:dd:ee:ff", "356938035643809", "SECRET99", "192.168.1.55"} {
		if strings.Contains(text, secret) {
			t.Errorf("unscrubbed identifier %q leaked in bug report", secret)
		}
	}
	if !strings.Contains(text, "10.15.19.82") {
		t.Error("expected USB gadget IP 10.15.19.82 to be preserved")
	}
}
