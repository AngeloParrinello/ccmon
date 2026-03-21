package pricing

import "github.com/AngeloParrinello/ccmon/internal/parser"

// Price Model price per millions tokens in USD
type Price struct {
	Input         float32
	Output        float32
	CacheCreation float32
	CacheRead     float32
}

// This could be loaded from a config file, but for the time being, hardcoding it here for simplicity
var models = map[string]Price{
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
	price, ok := models[model]
	if !ok {
		// Unknown model, default to sonnet pricing
		price = models["sonnet"]
	}

	inputCost := float32(usage.InputTokens) / 1_000_000 * price.Input
	outputCost := float32(usage.OutputTokens) / 1_000_000 * price.Output
	cacheCreationCost := float32(usage.CacheCreationInputTokens) / 1_000_000 * price.CacheCreation
	cacheReadCost := float32(usage.CacheReadInputTokens) / 1_000_000 * price.CacheRead

	return inputCost + outputCost + cacheCreationCost + cacheReadCost
}
