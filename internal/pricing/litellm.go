package pricing

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var liteLLMURL = "https://raw.githubusercontent.com/BerriAI/litellm/main/model_prices_and_context_window.json"

const cacheTTL = 24 * time.Hour

type liteLLMRawEntry struct {
	InputCostPerToken       float64 `json:"input_cost_per_token"`
	OutputCostPerToken      float64 `json:"output_cost_per_token"`
	CacheCreationInputToken float64 `json:"cache_creation_input_token_cost"`
	CacheReadInputToken     float64 `json:"cache_read_input_token_cost"`
}

// liteLLMPrices holds the loaded pricing data. nil means use hardcoded fallback.
var liteLLMPrices map[string]Price

// LoadPrices fetches model pricing from LiteLLM (24h local cache) and stores
// it for use by CalculateCost. On any failure it logs a debug message and
// leaves liteLLMPrices nil, so CalculateCost falls back to hardcoded prices.
func LoadPrices() {
	var cachePath string
	if cacheDir, err := os.UserCacheDir(); err == nil {
		cachePath = filepath.Join(cacheDir, "ccmon", "litellm-pricing.json")
	}
	liteLLMPrices = loadPrices(cachePath)
}

func loadPrices(cachePath string) map[string]Price {
	if cachePath != "" {
		if cached, err := readCache(cachePath); err == nil && time.Since(cached.FetchedAt) <= cacheTTL {
			return cached.Models
		}
	}

	prices, err := fetchLiteLLMPrices()
	if err != nil {
		slog.Debug("litellm pricing unavailable, using hardcoded fallback", "err", err)
		return nil
	}
	if cachePath != "" {
		saveCache(cachePath, prices)
	}
	return prices
}

func fetchLiteLLMPrices() (map[string]Price, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, liteLLMURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var raw map[string]liteLLMRawEntry
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	return parsePrices(raw), nil
}

func parsePrices(raw map[string]liteLLMRawEntry) map[string]Price {
	prices := make(map[string]Price, len(raw))
	for name, e := range raw {
		if isClaudeModel(name) {
			prices[name] = Price{
				Input:         float32(e.InputCostPerToken * 1_000_000),
				Output:        float32(e.OutputCostPerToken * 1_000_000),
				CacheCreation: float32(e.CacheCreationInputToken * 1_000_000),
				CacheRead:     float32(e.CacheReadInputToken * 1_000_000),
			}
		}
	}
	return prices
}

func isClaudeModel(model string) bool {
	return strings.HasPrefix(model, "claude-") ||
		strings.HasPrefix(model, "anthropic.claude-") ||
		strings.HasPrefix(model, "anthropic/claude-")
}

// lookupLiteLLMPrices tries to find a price for model in the LiteLLM map.
func lookupLiteLLMPrices(prices map[string]Price, model string) (Price, bool) {
	// Try exact match first...
	if price, ok := prices[model]; ok {
		return price, true
	}

	// ... then I try to strip provider prefixes like "anthropic/" and match again
	if idx := strings.LastIndex(model, "/"); idx >= 0 {
		if price, ok := prices[model[idx+1:]]; ok {
			return price, true
		}
	}

	// ... then I try to strip provider prefixes like "anthropic." and match again
	if idx := strings.LastIndex(model, "."); idx >= 0 {
		if price, ok := prices[model[idx+1:]]; ok {
			return price, true
		}
	}

	// ... then I try a case-insensitive family scan. For example "claude-3-sonnet-20241022"
	// should match "sonnet" in the prices map.
	lower := strings.ToLower(model)
	for key, price := range prices {
		if strings.Contains(strings.ToLower(key), lower) {
			return price, true
		}
	}

	return Price{}, false
}
