package display

import (
	"fmt"
	"io"

	"github.com/AngeloParrinello/ccmon/internal/model"
)

// ModelStats holds aggregated token usage and cost for a single model.
type ModelStats struct {
	InputTokens         int
	OutputTokens        int
	CacheCreationTokens int
	CacheReadTokens     int
	Cost                float32
}

func (s ModelStats) TotalTokens() int {
	return s.InputTokens + s.OutputTokens +
		s.CacheCreationTokens + s.CacheReadTokens
}

// PrintDailySummary writes a formatted daily usage table to w.
// stats is keyed by model name (e.g. "Opus", "Sonnet", "Haiku").
func PrintDailySummary(w io.Writer, stats map[string]ModelStats) {
	header := "%-10s %12s %12s %12s %12s %10s %12s"
	row := "%-10s %12d %12d %12d %12d %10.4f %12d"
	separator := fmt.Sprintf("%-10s %12s %12s %12s %12s %10s %12s",
		"----------",
		"------------",
		"------------",
		"------------",
		"------------",
		"----------",
		"------------",
	)

	fmt.Fprintln(w, "Daily Summary (last 24h)")
	fmt.Fprintln(w, separator)
	fmt.Fprintf(w, header+"\n",
		"Model", "Input", "Output", "Cache(W)", "Cache(R)", "Cost($)", "Total",
	)
	fmt.Fprintln(w, separator)

	modelOrder := []string{model.Opus.String(), model.Sonnet.String(), model.Haiku.String()}
	var totals ModelStats
	for _, m := range modelOrder {
		s, ok := stats[m]
		if !ok {
			continue
		}
		fmt.Fprintf(w, row+"\n",
			m,
			s.InputTokens,
			s.OutputTokens,
			s.CacheCreationTokens,
			s.CacheReadTokens,
			s.Cost,
			s.TotalTokens(),
		)
		totals.InputTokens += s.InputTokens
		totals.OutputTokens += s.OutputTokens
		totals.CacheCreationTokens += s.CacheCreationTokens
		totals.CacheReadTokens += s.CacheReadTokens
		totals.Cost += s.Cost
	}

	fmt.Fprintln(w, separator)
	fmt.Fprintf(w, row+"\n",
		"Total",
		totals.InputTokens,
		totals.OutputTokens,
		totals.CacheCreationTokens,
		totals.CacheReadTokens,
		totals.Cost,
		totals.TotalTokens(),
	)
}
