package pricing

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type pricingCache struct {
	FetchedAt time.Time        `json:"fetched_at"`
	Models    map[string]Price `json:"models"`
}

func readCache(path string) (*pricingCache, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cache pricingCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil, err
	}
	return &cache, nil
}

func saveCache(path string, models map[string]Price) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	data, err := json.Marshal(pricingCache{FetchedAt: time.Now(), Models: models})
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o644)
}
