package session

import (
	"testing"
	"time"

	"github.com/AngeloParrinello/ccmon/internal/parser"
)

func entry(timestamp time.Time, model string, inputTokens int, outputTokens int) *parser.RawEntry {
	return &parser.RawEntry{
		Timestamp: timestamp,
		Message: &parser.Message{
			Role:  "assistant",
			Model: model,
			Usage: &parser.Usage{InputTokens: inputTokens, OutputTokens: outputTokens},
		},
	}
}

// -------------- GroupIntoSessions test ---------------------------

func TestGroupIntoSessions_EmptyInput(t *testing.T) {
	if got := GroupIntoSessions(nil); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestGroupIntoSessions_SingleEntry(t *testing.T) {
	timestamp := time.Date(2026, 6, 1, 10, 37, 0, 0, time.UTC)
	sessions := GroupIntoSessions([]*parser.RawEntry{entry(timestamp, "claude-opus", 100, 50)})

	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	session := sessions[0]
	want := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	if !session.StartTime.Equal(want) {
		t.Errorf("StartTime: got %v, want %v (rounded down to hour)", session.StartTime, want)
	}
	if !session.EndTime.Equal(want.Add(5 * time.Hour)) {
		t.Errorf("EndTime: got %v, want start+5h", session.EndTime)
	}
	if session.SentMessagesCount != 1 {
		t.Errorf("SentMessagesCount: got %d, want 1", session.SentMessagesCount)
	}
	if session.TokenCounts.Input != 100 || session.TokenCounts.Output != 50 {
		t.Errorf("TokenCounts: got %+v", session.TokenCounts)
	}
}

func TestGroupIntoSessions_EntriesWithin5HoursGrouped(t *testing.T) {
	start := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	entries := []*parser.RawEntry{
		entry(start, "claude-opus", 10, 5),
		entry(start.Add(2*time.Hour), "claude-sonnet", 20, 10),
		entry(start.Add(4*time.Hour+59*time.Minute), "claude-opus", 30, 15),
	}

	sessions := GroupIntoSessions(entries)
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	session := sessions[0]
	if session.SentMessagesCount != 3 {
		t.Errorf("SentMessagesCount: got %d, want 3", session.SentMessagesCount)
	}
	if session.TokenCounts.Input != 60 || session.TokenCounts.Output != 30 {
		t.Errorf("TokenCounts: got %+v", session.TokenCounts)
	}
	if _, ok := session.PerModelStats["opus"]; !ok {
		t.Errorf("PerModelStats missing opus: %v", session.PerModelStats)
	}
	if _, ok := session.PerModelStats["sonnet"]; !ok {
		t.Errorf("PerModelStats missing sonnet: %v", session.PerModelStats)
	}
	if session.PerModelStats["opus"].TokenCounts.Input != 40 {
		t.Errorf("per-model opus input: got %d, want 40",
			session.PerModelStats["opus"].TokenCounts.Input)
	}
}

func TestGroupIntoSessions_EntryPastEndTimeStartsNewSession(t *testing.T) {
	start := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	entries := []*parser.RawEntry{
		entry(start, "claude-opus", 10, 5),
		// gap is only 1m but this entry is past the 5h window
		entry(start.Add(5*time.Hour+1*time.Minute), "claude-opus", 20, 10),
	}

	sessions := GroupIntoSessions(entries)
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}
}

func TestGroupIntoSessions_LargeGapBetweenEntriesCreatesNewSession(t *testing.T) {
	t1 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	t2 := t1.Add(6 * time.Hour)
	entries := []*parser.RawEntry{
		entry(t1, "claude-opus", 10, 5),
		entry(t2, "claude-opus", 20, 10),
	}
	sessions := GroupIntoSessions(entries)
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}
	if !sessions[1].StartTime.Equal(t2.Truncate(time.Hour)) {
		t.Errorf("second session start: got %v, want %v",
			sessions[1].StartTime, t2.Truncate(time.Hour))
	}
}

func TestGroupIntoSessions_SessionStartRoundedDownToHour(t *testing.T) {
	timestamp := time.Date(2026, 6, 1, 10, 42, 17, 0, time.UTC)
	entries := []*parser.RawEntry{
		entry(timestamp, "claude-opus", 10, 5),
	}
	sessions := GroupIntoSessions(entries)
	expectedStartingTime := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	if !sessions[0].StartTime.Equal(expectedStartingTime) {
		t.Errorf("StartTime: got %v, want %v", sessions[0].StartTime, expectedStartingTime)
	}
	if !sessions[0].EndTime.Equal(expectedStartingTime.Add(5 * time.Hour)) {
		t.Errorf("EndTime: got %v, want %v", sessions[0].EndTime, expectedStartingTime.Add(5*time.Hour))
	}
}

// -------------- InsertGapSessions test ---------------------------

func TestInsertGapSessions_NilInput(t *testing.T) {
	if got := InsertGapSessions(nil); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestInsertGapSessions_SingleSession(t *testing.T) {
	session := &Session{
		StartTime: time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 6, 1, 15, 0, 0, 0, time.UTC),
	}
	got := InsertGapSessions([]*Session{session})
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
}

func TestInsertGapSessions_AdjacentSessions_NoGap(t *testing.T) {
	t1 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	sessions := []*Session{
		{StartTime: t1, EndTime: t1.Add(5 * time.Hour)},
		{StartTime: t1.Add(5 * time.Hour), EndTime: t1.Add(10 * time.Hour)},
	}
	got := InsertGapSessions(sessions)
	if len(got) != 2 {
		t.Fatalf("expected 2 (no gap inserted), got %d", len(got))
	}
}

func TestInsertGapSessions_GapInserted(t *testing.T) {
	t1 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	sessions := []*Session{
		{StartTime: t1, EndTime: t1.Add(5 * time.Hour)},
		{StartTime: t1.Add(7 * time.Hour), EndTime: t1.Add(12 * time.Hour)},
	}
	got := InsertGapSessions(sessions)
	if len(got) != 3 {
		t.Fatalf("expected 3 (gap inserted), got %d", len(got))
	}
	gap := got[1]
	if !gap.IsGap {
		t.Error("middle session should be gap")
	}
	if !gap.StartTime.Equal(t1.Add(5 * time.Hour)) {
		t.Errorf("gap StartTime: got %v, want %v", gap.StartTime, t1.Add(5*time.Hour))
	}
	if !gap.EndTime.Equal(t1.Add(7 * time.Hour)) {
		t.Errorf("gap EndTime: got %v, want %v", gap.EndTime, t1.Add(7*time.Hour))
	}
}

func TestInsertGapSessions_MultipleGaps(t *testing.T) {
	t1 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	sessions := []*Session{
		{StartTime: t1, EndTime: t1.Add(5 * time.Hour)},
		{StartTime: t1.Add(7 * time.Hour), EndTime: t1.Add(12 * time.Hour)},
		{StartTime: t1.Add(15 * time.Hour), EndTime: t1.Add(20 * time.Hour)},
	}
	got := InsertGapSessions(sessions)
	// 3 real + 2 gaps = 5
	if len(got) != 5 {
		t.Fatalf("expected 5, got %d", len(got))
	}
	if !got[1].IsGap || !got[3].IsGap {
		t.Error("positions 1 and 3 should be gaps")
	}
}

// -------------- MarkActiveSession test ---------------------------

func TestMarkActiveSession_NowWithinSession(t *testing.T) {
	timestamp := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	sessions := []*Session{
		{StartTime: timestamp, EndTime: timestamp.Add(Duration)},
	}
	now := timestamp.Add(2 * time.Hour)
	MarkActiveSession(sessions, now)
	if !sessions[0].IsActive {
		t.Error("session should be active")
	}
}

func TestMarkActiveSession_NowAtStartTime(t *testing.T) {
	timestamp := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	sessions := []*Session{
		{StartTime: timestamp, EndTime: timestamp.Add(Duration)},
	}
	MarkActiveSession(sessions, timestamp)
	if !sessions[0].IsActive {
		t.Error("session at exact StartTime should be active")
	}
}

func TestMarkActiveSession_NowAtEndTime(t *testing.T) {
	timestamp := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	sessions := []*Session{
		{StartTime: timestamp, EndTime: timestamp.Add(Duration)},
	}
	now := timestamp.Add(Duration)
	MarkActiveSession(sessions, now)
	if sessions[0].IsActive {
		t.Error("session at exact EndTime should NOT be active")
	}
}

func TestMarkActiveSession_NowOutsideAll(t *testing.T) {
	timestamp := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	sessions := []*Session{
		{StartTime: timestamp, EndTime: timestamp.Add(Duration)},
	}
	now := timestamp.Add(10 * time.Hour)
	MarkActiveSession(sessions, now)
	if sessions[0].IsActive {
		t.Error("session should not be active")
	}
}

func TestMarkActiveSession_SkipsGapSessions(t *testing.T) {
	timestamp := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	gap := &Session{
		StartTime: timestamp,
		EndTime:   timestamp.Add(Duration),
		IsGap:     true,
	}
	expectedActive := &Session{
		StartTime: timestamp.Add(Duration),
		EndTime:   timestamp.Add(2 * Duration),
	}
	sessions := []*Session{gap, expectedActive}
	now := timestamp.Add(2 * time.Hour)
	MarkActiveSession(sessions, now)
	if gap.IsActive {
		t.Error("gap session must not be marked active")
	}
	if expectedActive.IsActive {
		t.Error("real session outside now must not be marked active")
	}
}

// This test should never happen in reality. Ideally, the last non-gap session should be the active one.
func TestMarkActiveSession_OnlyOneMarked(t *testing.T) {
	timestamp := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	sessions := []*Session{
		{StartTime: timestamp, EndTime: timestamp.Add(Duration)},
		{StartTime: timestamp.Add(Duration), EndTime: timestamp.Add(2 * Duration)},
	}
	now := timestamp.Add(2 * time.Hour)
	MarkActiveSession(sessions, now)
	active := 0
	for _, session := range sessions {
		if session.IsActive {
			active++
		}
	}
	if active != 1 {
		t.Errorf("expected exactly 1 active session, got %d", active)
	}
}
