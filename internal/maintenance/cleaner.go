package maintenance

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Candidate is one user-temp .tmp/.temp file that can be safely reviewed.
// We do not touch caches, settings, downloaded content, folders or junctions.
type Candidate struct {
	Path     string
	Bytes    int64
	Modified time.Time
}

type Plan struct {
	Files     []Candidate
	Bytes     int64
	ScannedAt time.Time
}

const maxCandidates = 3000
const maxBytes = int64(2) << 30

func eligible(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".tmp" || ext == ".temp"
}

// Scan only traverses the caller's verified temp directory; it never follows
// symbolic links or scans junctions. Files must be old and regular.
func Scan(root string, days int, now time.Time) (Plan, error) {
	result := Plan{ScannedAt: now}
	if days < 1 || days > 365 {
		return result, errors.New("清理保留天數須介於 1 至 365 天")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return result, err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return result, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return result, errors.New("清理目錄無效")
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, e error) error {
		if e != nil {
			return nil
		} // inaccessible: skip; do not escalate privileges
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if len(result.Files) >= maxCandidates || result.Bytes >= maxBytes {
			return fs.SkipAll
		}
		if !eligible(entry.Name()) || !entry.Type().IsRegular() {
			return nil
		}
		st, e := entry.Info()
		if e != nil || !st.Mode().IsRegular() || !st.ModTime().Before(cutoff) {
			return nil
		}
		if st.Size() < 0 || st.Size() > maxBytes-result.Bytes {
			return nil
		}
		result.Files = append(result.Files, Candidate{Path: path, Bytes: st.Size(), Modified: st.ModTime()})
		result.Bytes += st.Size()
		return nil
	})
	return result, err
}

// Delete only removes still-eligible, unchanged, regular files within root.
// It never removes directories, never follows symlinks and silently skips
// in-use files. Caller must have explicit user consent for the operation.
func Delete(root string, plan Plan, now time.Time, days int) (deleted int, reclaimed int64, err error) {
	root, err = filepath.Abs(root)
	if err != nil {
		return
	}
	if days < 1 || days > 365 {
		err = errors.New("無效保留天數")
		return
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	for _, item := range plan.Files {
		path, e := filepath.Abs(item.Path)
		if e != nil {
			continue
		}
		rel, e := filepath.Rel(root, path)
		if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || rel == "." {
			continue
		}
		if !eligible(path) {
			continue
		}
		// Verify parent tree does not contain symlinks or junctions.
		current := root
		pieces := strings.Split(filepath.Dir(rel), string(os.PathSeparator))
		safe := true
		for _, piece := range pieces {
			if piece == "." || piece == "" {
				continue
			}
			current = filepath.Join(current, piece)
			fi, e := os.Lstat(current)
			if e != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
				safe = false
				break
			}
		}
		if !safe {
			continue
		}
		fi, e := os.Lstat(path)
		if e != nil || !fi.Mode().IsRegular() || fi.Size() != item.Bytes || !fi.ModTime().Equal(item.Modified) || !fi.ModTime().Before(cutoff) {
			continue
		}
		if e := os.Remove(path); e == nil {
			deleted++
			reclaimed += fi.Size()
		}
	}
	return
}
