package pricing

import (
	"testing"

	"github.com/AngeloParrinello/ccmon/internal/parser"
)

func TestCalculateCost(t *testing.T) {
	tests := []struct {
		name     string
		usage    *parser.Usage
		model    string
		expected float32
	}{
		{
			name: "opus full formula",
			usage: &parser.Usage{
				InputTokens:              1_000_000,
				OutputTokens:             2_000_000,
				CacheCreationInputTokens: 500_000,
				CacheReadInputTokens:     100_000,
			},
			model:    "opus",
			expected: 174.525,
		},
		{
			name: "unknown model falls back to sonnet",
			usage: &parser.Usage{
				InputTokens:              1_000_000,
				OutputTokens:             2_000_000,
				CacheCreationInputTokens: 500_000,
				CacheReadInputTokens:     100_000,
			},
			model:    "unknown-model",
			expected: 34.905,
		},
		{
			name: "sonnet full formula",
			usage: &parser.Usage{
				InputTokens:              2_000_000,
				OutputTokens:             500_000,
				CacheCreationInputTokens: 1_000_000,
				CacheReadInputTokens:     250_000,
			},
			model:    "sonnet",
			expected: 17.325,
		},
		{
			name: "haiku",
			usage: &parser.Usage{
				InputTokens:              2_000_000,
				OutputTokens:             500_000,
				CacheCreationInputTokens: 1_000_000,
				CacheReadInputTokens:     250_000,
			},
			model:    "haiku",
			expected: 1.4325,
		},
		{
			name:     "zero usage returns zero",
			usage:    &parser.Usage{},
			model:    "sonnet",
			expected: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := CalculateCost(test.usage, test.model)
			if got != test.expected {
				t.Fatalf("CalculateCost(%v, %q) = %f, want %f", test.usage, test.model, got, test.expected)
			}
		})
	}
}
