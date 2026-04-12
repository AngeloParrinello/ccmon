package session

import (
	"time"

	"github.com/AngeloParrinello/ccmon/internal/parser"
)

const Duration = 5 * time.Hour

type TokenCounts struct {
	Input         int
	Output        int
	CacheCreation int
	CacheRead     int
}

type ModelStats struct {
	TokenCounts TokenCounts
	CostUSD     float64
}

type Session struct {
	ID                string
	StartTime         time.Time
	EndTime           time.Time
	Entries           []*parser.RawEntry
	IsActive          bool
	IsGap             bool // A Gap session is a placeholder for periods of inactivity between real sessions
	SentMessagesCount int
	TokenCounts       TokenCounts
	CostUSD           float64
	PerModelStats     map[string]ModelStats
}
