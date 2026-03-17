package discovery

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type fileEntry struct {
	path    string
	modTime time.Time
}

// FindJSONLFiles returns absolute paths to all .jsonl files under the Claude
// projects directory, sorted by modification time (newest first).
// Returns an empty slice (not an error) if the directory does not exist.
func FindJSONLFiles() ([]string, error) {
	dir, err := resolvePrimaryDir()
	if err != nil {
		return nil, err
	}
	if dir == "" {
		return []string{}, nil
	}

	var entries []fileEntry

	walkErr := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			// Skip unreadable entries, continue the walk.
			return nil
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".jsonl") {
			info, statErr := entry.Info()
			if statErr != nil {
				// Skip files we can't stat, continue the walk.
				return nil
			}
			entries = append(entries, fileEntry{path: path, modTime: info.ModTime()})
		}
		return nil
	})
	// This likely won't fire
	if walkErr != nil {
		return nil, walkErr
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].modTime.After(entries[j].modTime)
	})

	paths := make([]string, len(entries))
	for i, e := range entries {
		paths[i] = e.path
	}
	return paths, nil
}

// resolvePrimaryDir returns the projects directory to scan.
// Priority: CLAUDE_CONFIG_DIR env var > ~/.claude > ~/.config/claude
func resolvePrimaryDir() (string, error) {
	// CLAUDE_CONFIG_DIR is an override env var from the user (not from Claude IDE).
	// It allows users to customize where ccmon looks for Claude projects.
	if configDir := os.Getenv("CLAUDE_CONFIG_DIR"); configDir != "" {
		// TODO: make this folder configurable with an external config.yaml file?
		return filepath.Join(configDir, "projects"), nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	candidates := []string{
		filepath.Join(homeDir, ".claude", "projects"),
		filepath.Join(homeDir, ".config", "claude", "projects"),
	}

	for _, candidate := range candidates {
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate, nil
		}
	}

	return "", nil
}
