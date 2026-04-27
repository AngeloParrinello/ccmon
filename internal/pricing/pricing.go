package pricing

import (
	"log/slog"
	"strings"

	"github.com/AngeloParrinello/ccmon/internal/parser"
)

// Price is the model price per million tokens in USD.
type Price struct {
	Input         float32
	Output        float32
	CacheCreation float32
	CacheRead     float32
}

// hardcoded is the fallback when LiteLLM is unavailable.
var hardcoded = map[string]Price{
	"opus": {
		Input:         15.0,
		Output:        75.0,
		CacheCreation: 18.75,
		CacheRead:     1.5,
	},
	"sonnet": {
		Input:         3.0,
		Output:        15.0,
		CacheCreation: 3.75,
		CacheRead:     0.3,
	},
	"haiku": {
		Input:         0.25,
		Output:        1.25,
		CacheCreation: 0.3,
		CacheRead:     0.03,
	},
}

func CalculateCost(usage *parser.Usage, model string) float32 {
	price := getPrice(model)

	inputCost := float32(usage.InputTokens) / 1_000_000 * price.Input
	outputCost := float32(usage.OutputTokens) / 1_000_000 * price.Output
	cacheCreationCost := float32(usage.CacheCreationInputTokens) / 1_000_000 * price.CacheCreation
	cacheReadCost := float32(usage.CacheReadInputTokens) / 1_000_000 * price.CacheRead

	return inputCost + outputCost + cacheCreationCost + cacheReadCost
}

func getPrice(model string) Price {
	// Try to get the liteLLM prices
	if liteLLMPrices != nil {
		if price, ok := lookupLiteLLMPrices(liteLLMPrices, model); ok {
			return price
		}
	}

	// Try to get hardcoded ones
	if price, ok := hardcoded[strings.ToLower(model)]; ok {
		return price
	}

	// Otherwise fallback on sonnet hardcoded prices
	slog.Warn("price not found for model, using sonnet as fallback", "model", model)
	return hardcoded["sonnet"]
}
