package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

// ListDirs finds directories containing marker, up to deep levels below dirname.
// Repository directories are not traversed after they are found.
func ListDirs(dirname, marker string, deep int) ([]string, error) {
	if deep <= 0 {
		return nil, nil
	}
	var found []string
	var walk func(string, int) error
	walk = func(current string, level int) error {
		if level > deep {
			return nil
		}
		entries, err := os.ReadDir(current)
		if err != nil {
			return fmt.Errorf("read directory %q: %w", current, err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			child := filepath.Join(current, entry.Name())
			markerInfo, markerErr := os.Stat(filepath.Join(child, marker))
			if markerErr == nil && markerInfo != nil {
				found = append(found, child)
				continue
			}
			if markerErr != nil && !os.IsNotExist(markerErr) {
				return fmt.Errorf("check marker in %q: %w", child, markerErr)
			}
			if err := walk(child, level+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(dirname, 1); err != nil {
		return nil, err
	}
	return found, nil
}
