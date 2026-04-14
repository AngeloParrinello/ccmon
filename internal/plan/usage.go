package plan

import (
	"github.com/AngeloParrinello/ccmon/internal/session"
)

// UsageStatus holds the percentage of each plan limit consumed
// by a session block. Values can exceed 100 if the user went over limit.
type UsageStatus struct {
	TokenUsagePercent   float64
	CostUsagePercent    float64
	MessageUsagePercent float64
}

// ComputeUsage calculates how much of the plan limits the session has consumed.
func ComputeUsage(session *session.Session, plan *Plan) *UsageStatus {
	return &UsageStatus{
		TokenUsagePercent:   float64(session.TokenCounts.Total()) / float64(plan.TokenLimit) * 100,
		CostUsagePercent:    session.CostUSD / plan.CostLimitUSD * 100,
		MessageUsagePercent: float64(session.SentMessagesCount) / float64(plan.MessageLimit) * 100,
	}
}
