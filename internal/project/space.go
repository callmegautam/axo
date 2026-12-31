package project

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

type Entry struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// A folder is only removable when a file next to it shows it can be rebuilt.
var removable = map[string][]string{
	"node_modules":  {"package.json"},
	"dist":          {"package.json"},
	"build":         {"package.json", "build.gradle", "build.gradle.kts", "pubspec.yaml"},
	".next":         {"package.json"},
	".turbo":        {"package.json"},
	"target":        {"Cargo.toml", "pom.xml"},
	".dart_tool":    {"pubspec.yaml"},
	"__pycache__":   nil,
	".pytest_cache": nil,
	".ruff_cache":   nil,
}

func size(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			if info, err := entry.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

func isRebuildable(path string) bool {
	markers, known := removable[filepath.Base(path)]
	if !known {
		return false
	}
	if markers == nil {
		return true
	}
	for _, marker := range markers {
		if _, err := os.Stat(filepath.Join(filepath.Dir(path), marker)); err == nil {
			return true
		}
	}
	return false
}

func largestFirst(entries []Entry) {
	slices.SortFunc(entries, func(a, b Entry) int { return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.Path, b.Path)) })
}

func Removable(folder string) ([]Entry, error) {
	found := []Entry{}
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if path == folder {
				return err
			}
			return nil
		}
		if !entry.IsDir() || path == folder {
			return nil
		}
		if entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if isRebuildable(path) {
			found = append(found, Entry{path, size(path)})
			return filepath.SkipDir
		}
		return nil
	})
	largestFirst(found)
	return found, err
}

func Sizes(folder string) ([]Entry, int64, error) {
	children, err := os.ReadDir(folder)
	if err != nil {
		return nil, 0, err
	}
	entries := []Entry{}
	var total int64
	for _, child := range children {
		name := child.Name()
		entry := Entry{name, size(filepath.Join(folder, name))}
		if child.IsDir() {
			entry.Path += "/"
		}
		total += entry.Size
		entries = append(entries, entry)
	}
	largestFirst(entries)
	return entries, total, nil
}

func HumanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	value, exponent := float64(bytes)/unit, 0
	for value >= unit && exponent < 3 {
		value /= unit
		exponent++
	}
	return fmt.Sprintf("%.1f %cB", value, "KMGT"[exponent])
}
