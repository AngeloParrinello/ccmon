package pricing

import (
	"testing"
)

func TestModelNameNormalized(t *testing.T) {
	var tests = []struct {
		name      string
		input     string
		expected  ModelName
		wantError bool
	}{
		{name: "opus", input: "claude-3-opus-20240229", expected: Opus},
		{name: "sonnet", input: "claude-3-5-sonnet-20241022", expected: Sonnet},
		{name: "sonnet latest variant", input: "Claude-3.7-Sonnet-Latest", expected: Sonnet},
		{name: "haiku", input: "claude-3-haiku-20240307", expected: Haiku},
		{name: "case-insensitive", input: "CLAUDE-3-OPUS", expected: Opus},
		{name: "unknown", input: "claude-4-lyric", wantError: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ModelNameNormalized(test.input)
			if test.wantError {
				if err == nil {
					t.Fatalf("ModelNameNormalized(%q) expected error, got nil", test.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("ModelNameNormalized(%q) returned error: %v", test.input, err)
			}

			if got != test.expected {
				t.Fatalf("ModelNameNormalized(%q) = %v, want %v", test.input, got, test.expected)
			}
		})
	}
}
