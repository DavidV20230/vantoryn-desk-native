package performance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCaptureTargetsRejectsUntargetedCSV(t *testing.T) {
	dir := t.TempDir()
	tests := []string{
		"Application,MsBetweenPresents\nfoo.exe,12\nfoo.exe,12\nfoo.exe,12\n",
		"Application,ProcessID,MsBetweenPresents\nfoo.exe,0,12\nfoo.exe,-1,12\nfoo.exe,99a,12\n",
		strings.Repeat("a", 65536) + "\n",
	}
	for _, content := range tests {
		p := filepath.Join(dir, "capture.csv")
		if err := os.WriteFile(p, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := CaptureTargets(p); err == nil || len(got) != 0 {
			t.Fatalf("invalid capture returned %v", got)
		}
	}
}
