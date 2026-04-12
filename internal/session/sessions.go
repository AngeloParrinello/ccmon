package session

import (
	"log/slog"
	"strings"
	"time"

	"github.com/AngeloParrinello/ccmon/internal/model"
	"github.com/AngeloParrinello/ccmon/internal/parser"
	"github.com/AngeloParrinello/ccmon/internal/pricing"
)

// InsertGapSessions inserts gap sessions between real sessions where there is
// time between one session's EndTime and the next session's StartTime.
func InsertGapSessions(sessions []*Session) []*Session {
	if len(sessions) < 2 {
		return sessions
	}
	sessionsWithGaps := make([]*Session, 0, len(sessions))
	for i, session := range sessions {
		sessionsWithGaps = append(sessionsWithGaps, session)
		if i < len(sessions)-1 {
			nextSession := sessions[i+1]
			if nextSession.StartTime.After(session.EndTime) {
				sessionsWithGaps = append(sessionsWithGaps, &Session{
					ID:        session.EndTime.Format(time.RFC3339),
					StartTime: session.EndTime,
					EndTime:   nextSession.StartTime,
					IsGap:     true,
				})
			}
		}
	}
	return sessionsWithGaps
}

// MarkActiveSession sets IsActive=true on the non-gap session whose window
// contains now (StartTime <= now < EndTime). At most one session is marked.
// Assumes sessions are in ascending order (as produced by GroupIntoSessions).
func MarkActiveSession(sessions []*Session) {
	now := time.Now().UTC()
	for i := len(sessions) - 1; i >= 0; i-- {
		session := sessions[i]
		if session.IsGap {
			continue
		}
		if !now.Before(session.StartTime) && now.Before(session.EndTime) {
			session.IsActive = true
			return
		}
	}
	slog.Warn("no active session found for now", "now", now.Format(time.RFC3339))
}

// GroupIntoSessions takes a list of RawEntries and groups them into sessions based on their timestamps.
func GroupIntoSessions(entries []*parser.RawEntry) []*Session {
	var sessions []*Session
	var currentSession *Session
	var lastTimestamp time.Time

	for _, entry := range entries {
		// if the current session is nil or
		// the entry timestamp is after the current session's end time or
		// the entry timestamp is more than 5 hours after the last entry timestamp, start a new session
		if currentSession == nil || !entry.Timestamp.Before(currentSession.EndTime) || entry.Timestamp.Sub(lastTimestamp) >= Duration {
			// we round down the starting time to the nearest hour
			start := entry.Timestamp.Truncate(time.Hour)
			currentSession = &Session{
				ID:            start.Format(time.RFC3339),
				StartTime:     start,
				EndTime:       start.Add(Duration),
				PerModelStats: map[string]ModelStats{},
			}
			sessions = append(sessions, currentSession)
		}
		addEntry(currentSession, entry)
		lastTimestamp = entry.Timestamp
	}
	return sessions
}

func addEntry(session *Session, entry *parser.RawEntry) {
	session.Entries = append(session.Entries, entry)
	session.SentMessagesCount++

	// skip the entries with no message or usage, as they don't contribute to the token counts or cost
	if entry.Message == nil || entry.Message.Usage == nil {
		return
	}
	entryUsage := entry.Message.Usage

	session.TokenCounts.Input += entryUsage.InputTokens
	session.TokenCounts.Output += entryUsage.OutputTokens
	session.TokenCounts.CacheCreation += entryUsage.CacheCreationInputTokens
	session.TokenCounts.CacheRead += entryUsage.CacheReadInputTokens

	name := strings.ToLower(model.NormalizeModelName(entry.Message.Model).String())
	cost := float64(pricing.CalculateCost(entryUsage, name))
	session.CostUSD += cost

	modelStats, ok := session.PerModelStats[name]
	// if the model is not already in the session's PerModelStats, initialize it with zero values
	if !ok {
		modelStats = ModelStats{}
	}
	modelStats.TokenCounts.Input += entryUsage.InputTokens
	modelStats.TokenCounts.Output += entryUsage.OutputTokens
	modelStats.TokenCounts.CacheCreation += entryUsage.CacheCreationInputTokens
	modelStats.TokenCounts.CacheRead += entryUsage.CacheReadInputTokens
	modelStats.CostUSD += cost
	session.PerModelStats[name] = modelStats
}
