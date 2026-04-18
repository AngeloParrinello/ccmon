package display

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/AngeloParrinello/ccmon/internal/quota"
)

const barWidth = 30

func progressBar(utilization float64) string {
	filled := int(utilization * float64(barWidth) / 100)
	if filled > barWidth {
		filled = barWidth
	}
	empty := barWidth - filled
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", empty) + "]"
}

func formatResetTime(iso, layout string) string {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return iso
	}
	return t.Local().Format(layout)
}

// PrintQuotaSummary writes the API quota view to w.
func PrintQuotaSummary(w io.Writer, u *quota.UsageResponse) {
	fmt.Fprintln(w, "Quota (API limits)")
	fmt.Fprintln(w, strings.Repeat("─", 52))
	fmt.Fprintln(w)

	fiveHourUtilization := u.FiveHour.Utilization
	fmt.Fprintf(w, "Session (5h)  %3.0f%%  %s  resets %s\n",
		fiveHourUtilization,
		progressBar(fiveHourUtilization),
		formatResetTime(u.FiveHour.ResetsAt, "15:04"),
	)

	sevenDayUtilization := u.SevenDay.Utilization
	fmt.Fprintf(w, "Weekly  (7d)  %3.0f%%  %s  resets %s\n",
		sevenDayUtilization,
		progressBar(sevenDayUtilization),
		formatResetTime(u.SevenDay.ResetsAt, "Jan 02 15:04"),
	)
}
