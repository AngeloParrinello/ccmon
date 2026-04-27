package pricing

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "litellm-pricing.json")

	models := map[string]Price{
		"claude-3-opus-20240229": {Input: 15.0, Output: 75.0, CacheCreation: 18.75, CacheRead: 1.5},
	}
	saveCache(path, models)

	cached, err := readCache(path)
	if err != nil {
		t.Fatalf("readCache: %v", err)
	}
	if time.Since(cached.FetchedAt) > time.Second {
		t.Error("FetchedAt should be recent")
	}
	price, ok := cached.Models["claude-3-opus-20240229"]
	if !ok {
		t.Fatal("model missing from cache")
	}
	if price.Input != 15.0 {
		t.Errorf("Input = %v, want 15.0", price.Input)
	}
}

func TestCacheExpiry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "litellm-pricing.json")

	expiredCache := pricingCache{
		FetchedAt: time.Now().Add(-25 * time.Hour),
		Models:    map[string]Price{"stale": {Input: 1.0}},
	}
	data, _ := json.Marshal(expiredCache)
	_ = os.WriteFile(path, data, 0o644)

	cached, err := readCache(path)
	if err != nil {
		t.Fatalf("readCache: %v", err)
	}
	if time.Since(cached.FetchedAt) <= cacheTTL {
		t.Error("expected cache to be expired")
	}
}

func TestReadCache_MissingFile(t *testing.T) {
	_, err := readCache(filepath.Join(t.TempDir(), "nonexistent.json"))
	if err == nil {
		t.Error("expected error for missing file")
	}
}
