package discovery

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFindJSONLFiles_EmptyDirectory(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Dir(tempDir))
	// Override to point at a subdir named "projects" that is empty.
	projectsDir := filepath.Join(filepath.Dir(tempDir), "projects")
	// 0o755 = Unix permission mode (owner-group-others, rwxr-xr-x),
	// which allows the test to create files inside it.
	if err := os.MkdirAll(projectsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Dir(tempDir))

	files, err := FindJSONLFiles()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("expected 0 files, got %d", len(files))
	}
}

func TestFindJSONLFiles_FlatDirectory(t *testing.T) {
	tempDir := t.TempDir()
	projectsDir := filepath.Join(tempDir, "projects")
	if err := os.MkdirAll(projectsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", tempDir)

	names := []string{"a.jsonl", "b.jsonl", "c.jsonl"}
	for _, name := range names {
		// 0o644 = Unix permission mode (owner-group-others, rw-r--r--), which is sufficient for the test.
		if err := os.WriteFile(filepath.Join(projectsDir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	files, err := FindJSONLFiles()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(files))
	}
}

func TestFindJSONLFiles_NestedDirectories(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", tempDir)

	nested := filepath.Join(tempDir, "projects", "hash123", "myproject")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "usage.jsonl"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	files, err := FindJSONLFiles()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
}

func TestFindJSONLFiles_MixedFileTypes(t *testing.T) {
	tempDir := t.TempDir()
	projectsDir := filepath.Join(tempDir, "projects")
	if err := os.MkdirAll(projectsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", tempDir)

	allFiles := []string{"data.jsonl", "readme.txt", "config.json", "other.jsonl"}
	for _, name := range allFiles {
		if err := os.WriteFile(filepath.Join(projectsDir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	files, err := FindJSONLFiles()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 .jsonl files, got %d", len(files))
	}
	for _, f := range files {
		if filepath.Ext(f) != ".jsonl" {
			t.Errorf("unexpected file extension: %s", f)
		}
	}
}

func TestFindJSONLFiles_EnvVarOverride(t *testing.T) {
	// Create two separate dirs to prove the env var wins.
	tempDir := t.TempDir()
	customProjects := filepath.Join(tempDir, "projects")
	if err := os.MkdirAll(customProjects, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customProjects, "custom.jsonl"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", tempDir)

	files, err := FindJSONLFiles()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file from custom dir, got %d", len(files))
	}
}

func TestFindJSONLFiles_NonExistentDirectory(t *testing.T) {
	// Point CLAUDE_CONFIG_DIR at a path that does not exist.
	t.Setenv("CLAUDE_CONFIG_DIR", "/nonexistent/path/that/does/not/exist")

	files, err := FindJSONLFiles()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("expected 0 files, got %d", len(files))
	}
}

func TestFindJSONLFiles_SortOrder(t *testing.T) {
	tempDir := t.TempDir()
	projectsDir := filepath.Join(tempDir, "projects")
	if err := os.MkdirAll(projectsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", tempDir)

	// Create files with deliberate mod-time ordering.
	now := time.Now()
	fixtures := []fileEntry{
		{"oldest.jsonl", now.Add(-2 * time.Hour)},
		{"newest.jsonl", now},
		{"middle.jsonl", now.Add(-1 * time.Hour)},
	}
	for _, f := range fixtures {
		path := filepath.Join(projectsDir, f.path)
		if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, f.modTime, f.modTime); err != nil {
			t.Fatal(err)
		}
	}

	files, err := FindJSONLFiles()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(files))
	}

	// Verify descending mod-time order.
	expected := []string{"newest.jsonl", "middle.jsonl", "oldest.jsonl"}
	for i, f := range files {
		if filepath.Base(f) != expected[i] {
			t.Errorf("position %d: expected %s, got %s", i, expected[i], filepath.Base(f))
		}
	}
}
