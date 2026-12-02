package maintenance

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanAndDeletionAreConservative(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	old := now.Add(-10 * 24 * time.Hour)
	paths := []string{"old.tmp", "old.temp", "important.json", "new.tmp"}
	for _, name := range paths {
		p := filepath.Join(root, name)
		if err := os.WriteFile(p, []byte("abc"), 0600); err != nil {
			t.Fatal(err)
		}
		if name != "new.tmp" {
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	plan, err := Scan(root, 7, now)
	if err != nil || len(plan.Files) != 2 || plan.Bytes != 6 {
		t.Fatalf("bad plan %#v %v", plan, err)
	}
	// Alter one file after preview. It must not be deleted.
	if err := os.WriteFile(filepath.Join(root, "old.tmp"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	n, bytes, err := Delete(root, plan, now, 7)
	if err != nil || n != 1 || bytes != 3 {
		t.Fatalf("unexpected cleanup %d %d %v", n, bytes, err)
	}
	for _, name := range []string{"important.json", "new.tmp", "old.tmp"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Fatalf("%s deleted", name)
		}
	}
}

func TestCleanDoesNotFollowSymlinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "outside.tmp")
	if err := os.WriteFile(target, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-12 * 24 * time.Hour)
	if err := os.Chtimes(target, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skip(err)
	}
	plan, err := Scan(root, 7, time.Now())
	if err != nil || len(plan.Files) != 0 {
		t.Fatalf("followed symlink %#v %v", plan, err)
	}
}

func TestInvalidDays(t *testing.T) {
	if _, err := Scan(t.TempDir(), 0, time.Now()); err == nil {
		t.Fatal("invalid days accepted")
	}
}
