package parser

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func createTempJSONLFile(t *testing.T, content string) string {
	path := filepath.Join(t.TempDir(), "test.jsonl")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}

var fixedHoursBack = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

const (
	recentAssistantEntry = `{"uuid":"uuid-1","parentUuid":"parent-1","sessionId":"session-1","timestamp":"2026-06-01T10:00:00Z","message":{"id":"msg-1","role":"assistant","model":"claude-opus","usage":{"input_tokens":10,"output_tokens":5,"cache_creation_input_tokens":2,"cache_read_input_tokens":1}}}` + "\n"
	oldAssistantEntry    = `{"uuid":"uuid-2","parentUuid":"parent-2","sessionId":"session-2","timestamp":"2025-01-01T10:00:00Z","message":{"id":"msg-2","role":"assistant","model":"claude-opus","usage":{"input_tokens":10,"output_tokens":5,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}}` + "\n"
	nullMsgEntry         = `{"uuid":"uuid-3","parentUuid":"parent-3","sessionId":"session-3","timestamp":"2026-06-01T10:00:00Z","message":null}` + "\n"
	userMsgEntry         = `{"uuid":"uuid-4","parentUuid":"parent-4","sessionId":"session-4","timestamp":"2026-06-01T10:00:00Z","message":{"id":"msg-4","role":"user","model":"claude-opus","usage":{"input_tokens":5,"output_tokens":3,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}}` + "\n"
	badJSONLine          = `{not valid json}` + "\n"
	badTimestampEntry    = `{"uuid":"uuid-5","parentUuid":"parent-5","sessionId":"session-5","timestamp":"not-a-timestamp","message":{"id":"msg-5","role":"assistant","model":"claude-opus","usage":{"input_tokens":5,"output_tokens":3,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}}` + "\n"
)

// ParseSingleJSONLine

func TestParseSingleJSONLine_ValidAssistantEntry(t *testing.T) {
	jsonData := `{
		"parentUuid": "8f7fd400-905b-4d18-a9ef-b050b5a92ddc",
		"sessionId": "b3cebb0f-e3fe-46cb-8487-3387a9193ac4",
		"message": {
			"model": "claude-sonnet-4-6",
			"id": "msg_019Pd6q27GGEcmHyuiCMCTYw",
			"role": "assistant",
			"usage": {
				"input_tokens": 3,
				"cache_creation_input_tokens": 6665,
				"cache_read_input_tokens": 0,
				"output_tokens": 7
			}
		},
		"uuid": "2819070c-ec1d-46b6-b12b-9104387d624c",
		"timestamp": "2026-03-06T09:32:17Z"
	}`

	result, err := ParseSingleJSONLine(jsonData)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("result is nil")
	}
	if result.SessionID != "b3cebb0f-e3fe-46cb-8487-3387a9193ac4" {
		t.Errorf("SessionID = %q, want %q", result.SessionID, "b3cebb0f-e3fe-46cb-8487-3387a9193ac4")
	}
	expectedTS, err := time.Parse(time.RFC3339, "2026-03-06T09:32:17Z")
	if err != nil {
		t.Fatalf("invalid test timestamp fixture: %v", err)
	}

	if !result.Timestamp.Equal(expectedTS) {
		t.Errorf("Timestamp = %s, want %s", result.Timestamp.Format(time.RFC3339), expectedTS.Format(time.RFC3339))
	}
	if result.ParentUUID != "8f7fd400-905b-4d18-a9ef-b050b5a92ddc" {
		t.Errorf("ParentUUID = %q, want %q", result.ParentUUID, "8f7fd400-905b-4d18-a9ef-b050b5a92ddc")
	}
	if result.UUID != "2819070c-ec1d-46b6-b12b-9104387d624c" {
		t.Errorf("UUID = %q, want %q", result.UUID, "2819070c-ec1d-46b6-b12b-9104387d624c")
	}
	if result.Message == nil {
		t.Fatal("Message is nil")
	}
	if result.Message.ID != "msg_019Pd6q27GGEcmHyuiCMCTYw" {
		t.Errorf("Message.ID = %q, want %q", result.Message.ID, "msg_019Pd6q27GGEcmHyuiCMCTYw")
	}
	if result.Message.Role != "assistant" {
		t.Errorf("Message.Role = %q, want %q", result.Message.Role, "assistant")
	}
	if result.Message.Model != "claude-sonnet-4-6" {
		t.Errorf("Message.Model = %q, want %q", result.Message.Model, "claude-sonnet-4-6")
	}
	if result.Message.Usage == nil {
		t.Fatal("Message.Usage is nil")
	}
	if result.Message.Usage.InputTokens != 3 {
		t.Errorf("InputTokens = %d, want 3", result.Message.Usage.InputTokens)
	}
	if result.Message.Usage.CacheCreationInputTokens != 6665 {
		t.Errorf("CacheCreationInputTokens = %d, want 6665", result.Message.Usage.CacheCreationInputTokens)
	}
	if result.Message.Usage.CacheReadInputTokens != 0 {
		t.Errorf("CacheReadInputTokens = %d, want 0", result.Message.Usage.CacheReadInputTokens)
	}
	if result.Message.Usage.OutputTokens != 7 {
		t.Errorf("OutputTokens = %d, want 7", result.Message.Usage.OutputTokens)
	}
}

func TestParseSingleJSONLine_NoUsageData(t *testing.T) {
	jsonData := `{
		"uuid": "test-uuid",
		"parentUuid": "parent-uuid",
		"sessionId": "session-id",
		"timestamp": "2026-03-06T09:32:17Z",
		"message": {
			"id": "msg_test",
			"role": "assistant",
			"model": "claude-opus"
		}
	}`

	result, err := ParseSingleJSONLine(jsonData)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("result is nil")
	}
	if result.Message == nil {
		t.Fatal("Message is nil")
	}
	if result.Message.Usage != nil {
		t.Errorf("Usage should be nil when not present in JSON")
	}
}

func TestParseSingleJSONLine_EmptyUsageData(t *testing.T) {
	jsonData := `{
		"uuid": "test-uuid",
		"parentUuid": "parent-uuid",
		"sessionId": "session-id",
		"timestamp": "2026-03-06T09:32:17Z",
		"message": {
			"id": "msg_test",
			"role": "assistant",
			"model": "claude-opus",
			"usage": {}
		}
	}`

	result, err := ParseSingleJSONLine(jsonData)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result == nil || result.Message == nil || result.Message.Usage == nil {
		t.Fatal("result or nested structures are nil")
	}
	if result.Message.Usage.InputTokens != 0 {
		t.Errorf("InputTokens = %d, want 0", result.Message.Usage.InputTokens)
	}
	if result.Message.Usage.OutputTokens != 0 {
		t.Errorf("OutputTokens = %d, want 0", result.Message.Usage.OutputTokens)
	}
	if result.Message.Usage.CacheCreationInputTokens != 0 {
		t.Errorf("CacheCreationInputTokens = %d, want 0", result.Message.Usage.CacheCreationInputTokens)
	}
	if result.Message.Usage.CacheReadInputTokens != 0 {
		t.Errorf("CacheReadInputTokens = %d, want 0", result.Message.Usage.CacheReadInputTokens)
	}
}

// ParseSingleJSONLine returns (nil, nil) (not an error, for non-assistant roles)
func TestParseSingleJSONLine_SkipsUserMessages(t *testing.T) {
	jsonData := `{
		"uuid": "test-uuid",
		"parentUuid": "parent-uuid",
		"sessionId": "session-id",
		"timestamp": "2026-03-06T09:32:17Z",
		"message": {
			"id": "msg_test",
			"role": "user",
			"model": "claude-opus",
			"usage": {
				"input_tokens": 10,
				"output_tokens": 5,
				"cache_creation_input_tokens": 0,
				"cache_read_input_tokens": 0
			}
		}
	}`

	result, err := ParseSingleJSONLine(jsonData)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil result for user message, got %+v", result)
	}
}

// ParseSingleJSONLine returns (nil, nil) (not an error, for null messages)
func TestParseSingleJSONLine_SkipsNullMessage(t *testing.T) {
	jsonData := `{
		"uuid": "test-uuid",
		"parentUuid": "parent-uuid",
		"sessionId": "session-id",
		"timestamp": "2026-03-06T09:32:17Z",
		"message": null
	}`

	result, err := ParseSingleJSONLine(jsonData)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil result for null message, got %+v", result)
	}
}

func TestParseSingleJSONLine_InvalidJSON(t *testing.T) {
	result, err := ParseSingleJSONLine(`{not valid json}`)

	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result for invalid JSON, got %+v", result)
	}
}

// ParseJsonlFile

func TestParseJsonlFile_FileNotFound(t *testing.T) {
	_, err := ParseJsonlFile("/nonexistent/path/file.jsonl", fixedHoursBack)
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestParseJsonlFile_EmptyFile(t *testing.T) {
	path := createTempJSONLFile(t, "")

	entries, err := ParseJsonlFile(path, fixedHoursBack)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestParseJsonlFile_SingleRecentEntry(t *testing.T) {
	path := createTempJSONLFile(t, recentAssistantEntry)

	entries, err := ParseJsonlFile(path, fixedHoursBack)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].UUID != "uuid-1" {
		t.Errorf("UUID = %q, want %q", entries[0].UUID, "uuid-1")
	}
	if entries[0].Message.Usage.InputTokens != 10 {
		t.Errorf("InputTokens = %d, want 10", entries[0].Message.Usage.InputTokens)
	}
}

func TestParseJsonlFile_EntryOutsideTimeWindow(t *testing.T) {
	path := createTempJSONLFile(t, oldAssistantEntry)

	entries, err := ParseJsonlFile(path, fixedHoursBack)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries (filtered by time), got %d", len(entries))
	}
}

func TestParseJsonlFile_FiltersOldEntries(t *testing.T) {
	path := createTempJSONLFile(t, recentAssistantEntry+oldAssistantEntry)

	entries, err := ParseJsonlFile(path, fixedHoursBack)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry (old one filtered), got %d", len(entries))
	}
	if entries[0].UUID != "uuid-1" {
		t.Errorf("UUID = %q, want %q", entries[0].UUID, "uuid-1")
	}
}

func TestParseJsonlFile_SkipsNullMessageEntries(t *testing.T) {
	path := createTempJSONLFile(t, nullMsgEntry+recentAssistantEntry)

	entries, err := ParseJsonlFile(path, fixedHoursBack)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry (null message skipped), got %d", len(entries))
	}
}

func TestParseJsonlFile_SkipsUserRoleEntries(t *testing.T) {
	path := createTempJSONLFile(t, userMsgEntry+recentAssistantEntry)

	entries, err := ParseJsonlFile(path, fixedHoursBack)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry (user role skipped), got %d", len(entries))
	}
}

func TestParseJsonlFile_SkipsInvalidJSONLines(t *testing.T) {
	path := createTempJSONLFile(t, badJSONLine+recentAssistantEntry)

	entries, err := ParseJsonlFile(path, fixedHoursBack)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry (invalid JSON line skipped), got %d", len(entries))
	}
}

func TestParseJsonlFile_SkipsInvalidTimestampEntries(t *testing.T) {
	path := createTempJSONLFile(t, badTimestampEntry)

	_, err := ParseJsonlFile(path, fixedHoursBack)

	if err != nil {
		t.Error("expected invalid timestamp to be skipped without error, got error:", err)
	}
}
