package display

import (
	"strings"
	"testing"
	"time"

	"github.com/AngeloParrinello/ccmon/internal/plan"
	"github.com/AngeloParrinello/ccmon/internal/session"
)

func TestPrintSessionSummary(t *testing.T) {
	start := time.Date(2026, 4, 14, 10, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Hour)

	proPlan, _ := plan.GetPlan("pro")

	t.Run("active session shows all metrics", func(t *testing.T) {
		s := &session.Session{
			StartTime: start,
			EndTime:   end,
			IsActive:  true,
			TokenCounts: session.TokenCounts{
				Input:  9_500,
				Output: 0,
			},
			CostUSD:           9.00,
			SentMessagesCount: 125,
			PerModelStats:     map[string]session.ModelStats{},
		}
		usageStatus := plan.ComputeUsage(s, proPlan)

		var buf strings.Builder
		PrintSessionSummary(&buf, s, proPlan, usageStatus)
		out := buf.String()

		if !strings.Contains(out, "[Active]") {
			t.Errorf("output missing %q\ngot:\n%s", "[Active]", out)
		}

		if !strings.Contains(out, "Tokens") {
			t.Errorf("output missing %q\ngot:\n%s", "Tokens", out)
		}

		if !strings.Contains(out, "50.0%") {
			t.Errorf("output missing %q\ngot:\n%s", "50.0", out)
		}

		if !strings.Contains(out, "9500 / 19000") {
			t.Errorf("output missing %q\ngot:\n%s", "9500 / 19000", out)
		}

		if !strings.Contains(out, "Cost") {
			t.Errorf("output missing %q\ngot:\n%s", "Cost", out)
		}

		if !strings.Contains(out, "$9.00 / $18.00") {
			t.Errorf("output missing %q\ngot:\n%s", "$9.00 / $18.00", out)
		}

		if !strings.Contains(out, "Messages") {
			t.Errorf("output missing %q\ngot:\n%s", "Messages", out)
		}

		if !strings.Contains(out, "125 / 250") {
			t.Errorf("output missing %q\ngot:\n%s", "125 / 250", out)
		}
	})

	t.Run("completed session shows Completed status", func(t *testing.T) {
		s := &session.Session{
			StartTime:     start,
			EndTime:       end,
			IsActive:      false,
			PerModelStats: map[string]session.ModelStats{},
		}
		u := plan.ComputeUsage(s, proPlan)

		var buf strings.Builder
		PrintSessionSummary(&buf, s, proPlan, u)

		if !strings.Contains(buf.String(), "[Completed]") {
			t.Errorf("output missing %q\ngot:\n%s", "[Completed]", buf.String())
		}
	})

	t.Run("per-model breakdown shown when present", func(t *testing.T) {
		s := &session.Session{
			StartTime:   start,
			EndTime:     end,
			IsActive:    true,
			TokenCounts: session.TokenCounts{Input: 5_000},
			CostUSD:     4.50,
			PerModelStats: map[string]session.ModelStats{
				"claude-sonnet": {
					TokenCounts: session.TokenCounts{Input: 3_000},
					CostUSD:     2.70,
				},
				"claude-haiku": {
					TokenCounts: session.TokenCounts{Input: 2_000},
					CostUSD:     1.80,
				},
			},
		}
		u := plan.ComputeUsage(s, proPlan)

		var buf strings.Builder
		PrintSessionSummary(&buf, s, proPlan, u)
		out := buf.String()

		if !strings.Contains(out, "Models") {
			t.Errorf("output missing %q\ngot:\n%s", "Models", out)
		}

		if !strings.Contains(out, "claude-sonnet") {
			t.Errorf("output missing %q\ngot:\n%s", "claude-sonnet", out)
		}

		if !strings.Contains(out, "claude-haiku") {
			t.Errorf("output missing %q\ngot:\n%s", "claude-haiku", out)
		}
	})

	t.Run("no model section when PerModelStats empty", func(t *testing.T) {
		s := &session.Session{
			StartTime:     start,
			EndTime:       end,
			PerModelStats: map[string]session.ModelStats{},
		}
		u := plan.ComputeUsage(s, proPlan)

		var buf strings.Builder
		PrintSessionSummary(&buf, s, proPlan, u)

		if strings.Contains(buf.String(), "Models") {
			t.Error("expected no Models section for empty PerModelStats")
		}
	})

	t.Run("progress bar clamps at 100% when over limit", func(t *testing.T) {
		s := &session.Session{
			StartTime:         start,
			EndTime:           end,
			TokenCounts:       session.TokenCounts{Input: 38_000},
			SentMessagesCount: 1,
			CostUSD:           1.0,
			PerModelStats:     map[string]session.ModelStats{},
		}
		u := plan.ComputeUsage(s, proPlan)

		var buf strings.Builder
		PrintSessionSummary(&buf, s, proPlan, u)
		out := buf.String()

		if !strings.Contains(out, strings.Repeat("▓", barWidth)) {
			t.Errorf("expected progress bar to be fully filled with %d ▓ characters when over 100%%\ngot:\n%s", barWidth, out)
		}
	})
}
