package plan_test

import (
	"testing"

	"github.com/AngeloParrinello/ccmon/internal/plan"
)

func TestGetPlan_KnownPlans(t *testing.T) {
	tests := []struct {
		name             string
		expectedName     string
		expectedTokens   int
		expectedCost     float64
		expectedMessages int
	}{
		{"pro", "Pro", 19_000, 18.00, 250},
		{"max5", "Max5", 88_000, 35.00, 1_000},
		{"max20", "Max20", 220_000, 140.00, 2_000},
		{"custom", "Custom", 19_000, 50.00, 250},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p, err := plan.GetPlan(test.name)
			if err != nil {
				t.Fatalf("GetPlan(%q) unexpected error: %v", test.name, err)
			}
			if p.Name != test.expectedName {
				t.Errorf("Name = %q, want %q", p.Name, test.expectedName)
			}
			if p.TokenLimit != test.expectedTokens {
				t.Errorf("TokenLimit = %d, want %d", p.TokenLimit, test.expectedTokens)
			}
			if p.CostLimitUSD != test.expectedCost {
				t.Errorf("CostLimitUSD = %.2f, want %.2f", p.CostLimitUSD, test.expectedCost)
			}
			if p.MessageLimit != test.expectedMessages {
				t.Errorf("MessageLimit = %d, want %d", p.MessageLimit, test.expectedMessages)
			}
		})
	}
}

func TestGetPlan_UnknownReturnsError(t *testing.T) {
	_, err := plan.GetPlan("unknown")
	if err == nil {
		t.Fatal("expected error for unknown plan, got nil")
	}
}

func TestCustomPlan_OverridesTokenLimit(t *testing.T) {
	p := plan.CustomPlan(50_000, 50.00, 250)
	if p.TokenLimit != 50_000 {
		t.Errorf("TokenLimit = %d, want 50000", p.TokenLimit)
	}
	if p.Name != "Custom" {
		t.Errorf("Name = %q, want \"Custom\"", p.Name)
	}
}
