package display

import (
	"strings"
	"testing"
	"time"

	"github.com/AngeloParrinello/ccmon/internal/session"
)

func TestPrintSessionSummary(t *testing.T) {
	start := time.Date(2026, 4, 14, 10, 0, 0, 0, time.Local)
	end := start.Add(5 * time.Hour)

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

		var buf strings.Builder
		PrintSessionSummary(&buf, s)
		out := buf.String()

		if !strings.Contains(out, "[Active]") {
			t.Errorf("output missing %q\ngot:\n%s", "[Active]", out)
		}
		if !strings.Contains(out, "Tokens") {
			t.Errorf("output missing %q\ngot:\n%s", "Tokens", out)
		}
		if !strings.Contains(out, "9500 tokens") {
			t.Errorf("output missing %q\ngot:\n%s", "9500 tokens", out)
		}
		if !strings.Contains(out, "Cost") {
			t.Errorf("output missing %q\ngot:\n%s", "Cost", out)
		}
		if !strings.Contains(out, "$9.00") {
			t.Errorf("output missing %q\ngot:\n%s", "$9.00", out)
		}
		if !strings.Contains(out, "Messages") {
			t.Errorf("output missing %q\ngot:\n%s", "Messages", out)
		}
		if !strings.Contains(out, "125 messages") {
			t.Errorf("output missing %q\ngot:\n%s", "125 messages", out)
		}
	})

	t.Run("completed session shows Completed status", func(t *testing.T) {
		s := &session.Session{
			StartTime:     start,
			EndTime:       end,
			IsActive:      false,
			PerModelStats: map[string]session.ModelStats{},
		}

		var buf strings.Builder
		PrintSessionSummary(&buf, s)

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

		var buf strings.Builder
		PrintSessionSummary(&buf, s)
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

		var buf strings.Builder
		PrintSessionSummary(&buf, s)

		if strings.Contains(buf.String(), "Models") {
			t.Error("expected no Models section for empty PerModelStats")
		}
	})
}
