package display

import (
	"fmt"
	"io"

	"github.com/AngeloParrinello/ccmon/internal/session"
)

// PrintSessionSummary writes a formatted session summary to w..
// It prints only active sessions, since completed sessions are already summarized in the daily view.
func PrintSessionSummary(w io.Writer, s *session.Session) {
	if s.IsActive {
		status := "Active"

		fmt.Fprintf(w, "Session  %s → %s  [%s]\n\n",
			s.StartTime.Local().Format("2006-01-02 15:04"),
			s.EndTime.Local().Format("15:04"),
			status,
		)

		fmt.Fprintf(w, "%-10s %d tokens\n", "Tokens", s.TokenCounts.Total())
		fmt.Fprintf(w, "%-10s $%.2f\n", "Cost", s.CostUSD)
		fmt.Fprintf(w, "%-10s %d messages\n", "Messages", s.SentMessagesCount)

		if len(s.PerModelStats) == 0 {
			return
		}

		fmt.Fprintln(w, "\nModels")
		for name, modelStats := range s.PerModelStats {
			if name != "unknown" {
				fmt.Fprintf(w, "  %-24s %8d tokens   $%.2f\n",
					name,
					modelStats.TokenCounts.Total(),
					modelStats.CostUSD,
				)
			}
		}
	}
}
