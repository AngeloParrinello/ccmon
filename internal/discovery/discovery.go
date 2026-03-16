package discovery

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// FindJSONLFiles returns absolute paths to all .jsonl files under the Claude
// projects directory, sorted by modification time (newest first).
// Returns an empty slice (not an error) if the directory does not exist.
func FindJSONLFiles() ([]string, error) {
	dir, ok, err := resolvePrimaryDir()
	if err != nil {
		return nil, err
	}
	if !ok {
		return []string{}, nil
	}

	type fileEntry struct {
		path    string
		modTime time.Time
	}

	var entries []fileEntry

	walkErr := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Skip unreadable entries, continue the walk.
			return nil
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".jsonl") {
			info, statErr := d.Info()
			if statErr != nil {
				// Skip files we can't stat.
				return nil
			}
			entries = append(entries, fileEntry{path: path, modTime: info.ModTime()})
		}
		return nil
	})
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
func resolvePrimaryDir() (string, bool, error) {
	if configDir := os.Getenv("CLAUDE_CONFIG_DIR"); configDir != "" {
		return filepath.Join(configDir, "projects"), true, nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}

	candidates := []string{
		filepath.Join(homeDir, ".claude", "projects"),
		filepath.Join(homeDir, ".config", "claude", "projects"),
	}

	for _, candidate := range candidates {
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate, true, nil
		}
	}

	return "", false, nil
}
