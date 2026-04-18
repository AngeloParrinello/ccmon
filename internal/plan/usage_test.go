package plan

import (
	"math"
	"testing"

	"github.com/AngeloParrinello/ccmon/internal/session"
)

func TestComputeUsage(t *testing.T) {
	pro, _ := GetPlan("pro")

	t.Run("correct percentages for all three metrics", func(t *testing.T) {
		s := &session.Session{
			TokenCounts: session.TokenCounts{
				Input:  22_000,
				Output: 0,
			},
			CostUSD:           9.00,
			SentMessagesCount: 125,
		}
		got := ComputeUsage(s, pro)

		if got.TokenUsagePercent != 50.0 {
			t.Errorf("got %f, want %f", got.TokenUsagePercent, 50.0)
		}

		if got.CostUsagePercent != 50.0 {
			t.Errorf("got %f, want %f", got.CostUsagePercent, 50.0)
		}

		if got.MessageUsagePercent != 50.0 {
			t.Errorf("got %f, want %f", got.MessageUsagePercent, 50.0)
		}
	})

	t.Run("values can exceed 100%", func(t *testing.T) {
		s := &session.Session{
			TokenCounts: session.TokenCounts{
				Input:  50_000,
				Output: 0,
			},
			CostUSD:           36.00,
			SentMessagesCount: 500,
		}
		got := ComputeUsage(s, pro)

		if got.TokenUsagePercent <= 100 {
			t.Errorf("expected TokenUsagePercent > 100, got %.2f", got.TokenUsagePercent)
		}
		if got.CostUsagePercent <= 100 {
			t.Errorf("expected CostUsagePercent > 100, got %.2f", got.CostUsagePercent)
		}
		if got.MessageUsagePercent <= 100 {
			t.Errorf("expected MessageUsagePercent > 100, got %.2f", got.MessageUsagePercent)
		}
	})

	t.Run("all token types contribute to total", func(t *testing.T) {
		s := &session.Session{
			TokenCounts: session.TokenCounts{
				Input:         2_000,
				Output:        2_000,
				CacheCreation: 2_000,
				CacheRead:     2_000,
			},
		}
		// 8_000 / 44_000 * 100 ≈ 18.18
		got := ComputeUsage(s, pro)
		if math.Floor(got.TokenUsagePercent*100)/100 != 18.18 {
			t.Errorf("got %.2f, want 18.18", got.TokenUsagePercent)
		}
	})
}
