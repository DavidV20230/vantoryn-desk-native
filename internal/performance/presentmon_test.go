package performance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFPSCSV(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pm.csv")
	raw := "Application,MsBetweenPresents,ProcessID\n" + strings.Repeat("game.exe,16.6667,123\n", 12)
	if e := os.WriteFile(p, []byte(raw), 0600); e != nil {
		t.Fatal(e)
	}
	s := ReadRecentCSV(p)
	if s.Err != nil || s.FPS < 59.9 || s.FPS > 60.1 || !s.Active || s.Game != "game.exe" {
		t.Fatalf("invalid frame sample: %+v", s)
	}
	os.Chtimes(p, time.Now().Add(-time.Minute), time.Now().Add(-time.Minute))
	s = ReadRecentCSV(p)
	if s.Active {
		t.Fatal("stale sample reported as active")
	}
}
func TestInvalidCSV(t *testing.T) {
	p := filepath.Join(t.TempDir(), "none.csv")
	os.WriteFile(p, []byte("A,B\n1,2\n"), 0600)
	if ReadRecentCSV(p).Err == nil {
		t.Fatal("expected bad column")
	}
}
func TestFPSCSVIsolatesSelectedProcessAndReportsSlowFrames(t *testing.T) {
	p := filepath.Join(t.TempDir(), "mixed.csv")
	raw := "Application,MsBetweenPresents,ProcessID\n" + strings.Repeat("game.exe,16.6667,123\nbrowser.exe,5,456\n", 100) + "game.exe,40,123\n"
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	s := ReadRecentCSVForPID(p, 123)
	if s.Err != nil || s.Game != "game.exe" || s.Frames != 101 || s.FPS > 60 || s.FPS < 55 || s.Low1FPS >= s.FPS || s.P95FrameMs <= 0 {
		t.Fatalf("mixed process or invalid frame-time report: %+v", s)
	}
	if bad := ReadRecentCSVForPID(p, 789); bad.Err == nil {
		t.Fatal("unseen PID must not receive another process's FPS")
	}
}

func BenchmarkPresentMonRecentCSV(b *testing.B) {
	p := filepath.Join(b.TempDir(), "capture.csv")
	raw := "Application,MsBetweenPresents,ProcessID\n" + strings.Repeat("game.exe,6.9444,123\nbrowser.exe,16.6667,456\n", 20000)
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := ReadRecentCSVForPID(p, 123)
		if s.Err != nil || s.Frames != 600 {
			b.Fatal(s)
		}
	}
}

func TestFPSUsesOnlyMostRecentFileSamples(t *testing.T) {
	p := filepath.Join(t.TempDir(), "capture.csv")
	raw := "Application,MsBetweenPresents,ProcessID\n" + strings.Repeat("game.exe,25,123\n", 600) + strings.Repeat("game.exe,10,123\n", 600)
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	s := ReadRecentCSVForPID(p, 123)
	if s.Err != nil || s.Frames != 600 || s.FPS != 100 {
		t.Fatalf("did not select latest 600 frames: %+v", s)
	}
}

func TestFPSDoesNotCombineIndependentSwapchains(t *testing.T) {
	p := filepath.Join(t.TempDir(), "swapchains.csv")
	rows := "Application,ProcessID,SwapChainAddress,MsBetweenPresents\n" +
		strings.Repeat("Game.exe,123,0x001,16.6667\n", 30) +
		strings.Repeat("Game.exe,123,0x002,100\n", 12) +
		strings.Repeat("Other.exe,321,0x001,4\n", 90)
	if err := os.WriteFile(p, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	s := ReadRecentCSVForPID(p, 123)
	if s.Err != nil || s.Frames != 30 || s.FPS < 59.9 || s.FPS > 60.1 {
		t.Fatalf("unrelated PID or secondary swapchain diluted FPS: %+v", s)
	}
}

func TestLivePresentMonCSVUsesOnlyCurrentFrameDurations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "current.csv")
	var rows strings.Builder
	rows.WriteString("Application,ProcessID,SwapChainAddress,MsBetweenPresents\n")
	for i := 0; i < 610; i++ {
		rows.WriteString("game.exe,42,A,10\n")
	}
	for i := 0; i < 25; i++ {
		rows.WriteString("game.exe,42,A,20\n")
		rows.WriteString("other.exe,99,B,4\n")
	}
	if err := os.WriteFile(path, []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
	if r := ReadLiveCSVForPID(path, 42); r.Err != nil || r.FPS != 50 {
		t.Fatalf("live readout did not follow new genuine per-PID frames: %+v", r)
	}
	if r := ReadRecentCSVForPID(path, 42); r.Err != nil || r.FPS < 90 {
		t.Fatalf("historical report lost its longer statistical window: %+v", r)
	}
}
