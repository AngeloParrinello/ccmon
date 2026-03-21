package parser

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTempJSONL(t *testing.T, name, content string) string {
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file %s: %v", name, err)
	}
	return path
}

func TestAggregateAllFiles_DeduplicatesAcrossFiles(t *testing.T) {
	hoursBack := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	dup := `{"uuid":"dup-1","parentUuid":"p-1","sessionId":"s-1","timestamp":"2026-06-01T10:00:00Z","message":{"id":"m-1","role":"assistant","model":"claude-opus"}}` + "\n"
	unique := `{"uuid":"uniq-1","parentUuid":"p-2","sessionId":"s-2","timestamp":"2026-06-01T10:01:00Z","message":{"id":"m-2","role":"assistant","model":"claude-opus"}}` + "\n"

	fileA := writeTempJSONL(t, "a.jsonl", dup+unique)
	fileB := writeTempJSONL(t, "b.jsonl", dup)

	entries, err := AggregateAllFiles([]string{fileA, fileB}, hoursBack)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries after deduplication, got %d", len(entries))
	}

	seen := map[string]bool{}
	for _, e := range entries {
		if seen[e.UUID] {
			t.Fatalf("duplicate UUID found in result: %s", e.UUID)
		}
		seen[e.UUID] = true
	}
}

func TestAggregateAllFiles_CorruptFileDoesNotBlockOthers(t *testing.T) {
	hoursBack := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	entry := `{"uuid":"ok-1","parentUuid":"p-1","sessionId":"s-1","timestamp":"2026-06-01T10:00:00Z","message":{"id":"m-1","role":"assistant","model":"claude-opus"}}` + "\n"
	valid := writeTempJSONL(t, "valid.jsonl", entry)
	missing := filepath.Join(t.TempDir(), "missing.jsonl")

	entries, err := AggregateAllFiles([]string{missing, valid}, hoursBack)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry from valid file, got %d", len(entries))
	}
	if entries[0].UUID != "ok-1" {
		t.Fatalf("unexpected UUID: got %s, want ok-1", entries[0].UUID)
	}
}

func TestAggregateAllFiles_SortsChronologically(t *testing.T) {
	hoursBack := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	later := `{"uuid":"later","parentUuid":"p-2","sessionId":"s-2","timestamp":"2026-06-01T10:02:00Z","message":{"id":"m-2","role":"assistant","model":"claude-opus"}}` + "\n"
	earlier := `{"uuid":"earlier","parentUuid":"p-1","sessionId":"s-1","timestamp":"2026-06-01T10:00:00Z","message":{"id":"m-1","role":"assistant","model":"claude-opus"}}` + "\n"

	fileA := writeTempJSONL(t, "a.jsonl", later)
	fileB := writeTempJSONL(t, "b.jsonl", earlier)

	entries, err := AggregateAllFiles([]string{fileA, fileB}, hoursBack)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if !entries[0].Timestamp.Before(entries[1].Timestamp) {
		t.Fatalf("entries are not sorted chronologically: %s then %s", entries[0].Timestamp, entries[1].Timestamp)
	}
}

func TestAggregateAllFiles_EmptyInput(t *testing.T) {
	hoursBack := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	entries, err := AggregateAllFiles([]string{}, hoursBack)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(entries))
	}
}

func TestAggregateAllFiles_AllFilesUnreadable(t *testing.T) {
	hoursBack := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	base := t.TempDir()
	missingA := filepath.Join(base, "missing-a.jsonl")
	missingB := filepath.Join(base, "missing-b.jsonl")

	entries, err := AggregateAllFiles([]string{missingA, missingB}, hoursBack)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries when all files are unreadable, got %d", len(entries))
	}
}

func TestAggregateAllFiles_GetFirstEmptyUUIDEntries(t *testing.T) {
	hoursBack := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	entryA := `{"uuid":"","parentUuid":"p-1","sessionId":"s-1","timestamp":"2026-06-01T10:00:00Z","message":{"id":"m-1","role":"assistant","model":"claude-opus"}}` + "\n"
	entryB := `{"uuid":"","parentUuid":"p-2","sessionId":"s-2","timestamp":"2026-06-01T10:01:00Z","message":{"id":"m-2","role":"assistant","model":"claude-opus"}}` + "\n"

	fileA := writeTempJSONL(t, "a.jsonl", entryA)
	fileB := writeTempJSONL(t, "b.jsonl", entryB)

	entries, err := AggregateAllFiles([]string{fileA, fileB}, hoursBack)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry from valid file, got %d", len(entries))
	}
}

func TestAggregateAllFiles_GetFirstUUIDEntries(t *testing.T) {
	hoursBack := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	entryA := `{"uuid":"uuid1","parentUuid":"p-1","sessionId":"s-1","timestamp":"2026-06-01T10:00:00Z","message":{"id":"m-1","role":"assistant","model":"claude-opus"}}` + "\n"
	entryB := `{"uuid":"uuid1","parentUuid":"p-2","sessionId":"s-2","timestamp":"2026-06-01T10:01:00Z","message":{"id":"m-2","role":"assistant","model":"claude-opus"}}` + "\n"

	fileA := writeTempJSONL(t, "a.jsonl", entryA)
	fileB := writeTempJSONL(t, "b.jsonl", entryB)

	entries, err := AggregateAllFiles([]string{fileA, fileB}, hoursBack)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry from valid file, got %d", len(entries))
	}
}
