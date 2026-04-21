package pricing

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestParsePrices(t *testing.T) {
	raw := map[string]liteLLMRawEntry{
		"claude-3-opus-20240229": {
			InputCostPerToken:       0.000015,
			OutputCostPerToken:      0.000075,
			CacheCreationInputToken: 0.00001875,
			CacheReadInputToken:     0.0000015,
		},
		"no-price-model": {},
	}

	prices := parsePrices(raw)

	p, ok := prices["claude-3-opus-20240229"]
	if !ok {
		t.Fatal("expected claude-3-opus-20240229 in parsed prices")
	}
	if p.Input != 15.0 {
		t.Errorf("Input = %v, want 15.0", p.Input)
	}
	if p.Output != 75.0 {
		t.Errorf("Output = %v, want 75.0", p.Output)
	}
	if p.CacheCreation != 18.75 {
		t.Errorf("CacheCreation = %v, want 18.75", p.CacheCreation)
	}
	if p.CacheRead != 1.5 {
		t.Errorf("CacheRead = %v, want 1.5", p.CacheRead)
	}
	if _, ok := prices["no-price-model"]; ok {
		t.Error("model with no pricing should be excluded")
	}
}

func TestLookupLiteLLM(t *testing.T) {
	prices := map[string]Price{
		"claude-3-opus-20240229":            {Input: 15.0, Output: 75.0},
		"claude-3-5-sonnet-20241022":        {Input: 3.0, Output: 15.0},
		"anthropic/claude-3-haiku-20240307": {Input: 0.25, Output: 1.25},
	}

	tests := []struct {
		name      string
		model     string
		wantInput float32
		wantOk    bool
	}{
		{"exact match", "claude-3-opus-20240229", 15.0, true},
		{"strip provider prefix", "anthropic/claude-3-opus-20240229", 15.0, true},
		{"family scan for opus", "opus", 15.0, true},
		{"family scan for sonnet", "sonnet", 3.0, true},
		{"unknown model", "lyric", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, ok := lookupLiteLLMPrices(prices, tt.model)
			if ok != tt.wantOk {
				t.Fatalf("lookupLiteLLM(%q) ok = %v, want %v", tt.model, ok, tt.wantOk)
			}
			if ok && p.Input != tt.wantInput {
				t.Errorf("Input = %v, want %v", p.Input, tt.wantInput)
			}
		})
	}
}

func TestFetchLiteLLM(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := map[string]liteLLMRawEntry{
			"claude-3-5-sonnet-20241022": {
				InputCostPerToken:  0.000003,
				OutputCostPerToken: 0.000015,
			},
		}
		_ = json.NewEncoder(w).Encode(raw)
	}))
	defer mockServer.Close()

	// Temporary overriding package-level variable
	originalLiteLLMURL := liteLLMURL
	liteLLMURL = mockServer.URL
	// restores the original value when the test function returns
	defer func() { liteLLMURL = originalLiteLLMURL }()

	prices, err := fetchLiteLLMPrices()
	if err != nil {
		t.Fatalf("fetchLiteLLM: %v", err)
	}
	price, ok := prices["claude-3-5-sonnet-20241022"]
	if !ok {
		t.Fatal("expected claude-3-5-sonnet-20241022 in fetched prices")
	}
	if price.Input != 3.0 {
		t.Errorf("Input = %v, want 3.0", price.Input)
	}
}

func TestFetchLiteLLM_NetworkFailure(t *testing.T) {
	// Temporary overriding package-level variable
	originalLiteLLMURL := liteLLMURL
	liteLLMURL = "http://127.0.0.1:1/nonexistent"
	// restores the original value when the test function returns
	defer func() { liteLLMURL = originalLiteLLMURL }()

	_, err := fetchLiteLLMPrices()
	if err == nil {
		t.Error("expected error on network failure, got nil")
	}
}

func TestLoadPrices_SetsLiteLLMPrices(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := map[string]liteLLMRawEntry{
			"claude-test-model": {
				InputCostPerToken:  0.000003,
				OutputCostPerToken: 0.000015,
			},
		}
		_ = json.NewEncoder(w).Encode(raw)
	}))
	defer mockServer.Close()

	// Temporary overriding package-level variable
	originalLiteLLMURL := liteLLMURL
	liteLLMURL = mockServer.URL
	// restores the original value when the test function returns
	defer func() { liteLLMURL = originalLiteLLMURL }()

	cachePath := filepath.Join(t.TempDir(), "litellm-pricing.json")
	prices := loadPrices(cachePath)

	if prices == nil {
		t.Fatal("loadPrices should have returned prices")
	}
	if _, ok := prices["claude-test-model"]; !ok {
		t.Error("expected claude-test-model in prices")
	}
}

func TestLoadPrices_UsesCache(t *testing.T) {
	dir := t.TempDir()
	cachePath := filepath.Join(dir, "litellm-pricing.json")

	cached := map[string]Price{
		"claude-cached-model": {Input: 5.0, Output: 25.0},
	}
	saveCache(cachePath, cached)

	// network would fail if hit
	originalLiteLLMURL := liteLLMURL
	liteLLMURL = "http://127.0.0.1:1/nonexistent"
	// restores the original value when the test function returns
	defer func() { liteLLMURL = originalLiteLLMURL }()

	prices := loadPrices(cachePath)

	if _, ok := prices["claude-cached-model"]; !ok {
		t.Error("expected cached model, got network call instead")
	}
}

func TestLoadPrices_FailureLeavesNil(t *testing.T) {
	// Temporary overriding package-level variable
	orig := liteLLMURL
	liteLLMURL = "http://127.0.0.1:1/nonexistent"
	// restores the original value when the test function returns
	defer func() { liteLLMURL = orig }()

	cachePath := filepath.Join(t.TempDir(), "litellm-pricing.json")
	prices := loadPrices(cachePath)

	if prices != nil {
		t.Error("expected nil on network failure with empty cache")
	}
}
