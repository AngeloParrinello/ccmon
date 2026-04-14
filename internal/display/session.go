package display

import (
	"fmt"
	"io"
	"strings"

	"github.com/AngeloParrinello/ccmon/internal/plan"
	"github.com/AngeloParrinello/ccmon/internal/session"
)

const barWidth = 10

func progressBar(percent float64) string {
	filled := int(percent / 100 * barWidth)
	if filled > barWidth {
		filled = barWidth
	}
	if filled < 0 {
		filled = 0
	}
	return strings.Repeat("▓", filled) + strings.Repeat("░", barWidth-filled)
}

// PrintSessionSummary writes a formatted session summary to w.
func PrintSessionSummary(w io.Writer, s *session.Session, p *plan.Plan, u *plan.UsageStatus) {
	status := "Completed"
	if s.IsActive {
		status = "Active"
	}

	fmt.Fprintf(w, "Session  %s → %s  [%s]\n\n",
		s.StartTime.Format("2006-01-02 15:04"),
		s.EndTime.Format("15:04"),
		status,
	)

	fmt.Fprintf(w, "%-10s %s  %5.1f%%   %d / %d\n",
		"Tokens",
		progressBar(u.TokenUsagePercent),
		u.TokenUsagePercent,
		s.TokenCounts.Total(),
		p.TokenLimit,
	)
	fmt.Fprintf(w, "%-10s %s  %5.1f%%   $%.2f / $%.2f\n",
		"Cost",
		progressBar(u.CostUsagePercent),
		u.CostUsagePercent,
		s.CostUSD,
		p.CostLimitUSD,
	)
	fmt.Fprintf(w, "%-10s %s  %5.1f%%   %d / %d\n",
		"Messages",
		progressBar(u.MessageUsagePercent),
		u.MessageUsagePercent,
		s.SentMessagesCount,
		p.MessageLimit,
	)

	if len(s.PerModelStats) == 0 {
		return
	}

	fmt.Fprintln(w, "\nModels")
	for name, modelStats := range s.PerModelStats {
		fmt.Fprintf(w, "  %-24s %8d tokens   $%.2f\n",
			name,
			modelStats.TokenCounts.Total(),
			modelStats.CostUSD,
		)
	}
}
