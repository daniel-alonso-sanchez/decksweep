package steamapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJSONTitleCache(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "decksweep_cache_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	cacheFile := filepath.Join(tempDir, "appnames.json")

	cache, err := NewJSONTitleCache(cacheFile)
	if err != nil {
		t.Fatalf("NewJSONTitleCache failed: %v", err)
	}

	// 1. Initial lookup should be missing
	if _, found := cache.Get("1091500"); found {
		t.Errorf("expected 1091500 to be missing")
	}

	// 2. Set item and check
	if err := cache.Set("1091500", "Cyberpunk 2077"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	if name, found := cache.Get("1091500"); !found || name != "Cyberpunk 2077" {
		t.Errorf("expected 'Cyberpunk 2077', got %s (found=%v)", name, found)
	}

	// 3. Save to disk
	if err := cache.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 4. Reload from disk with fresh cache instance
	cache2, err := NewJSONTitleCache(cacheFile)
	if err != nil {
		t.Fatalf("NewJSONTitleCache reload failed: %v", err)
	}

	if name, found := cache2.Get("1091500"); !found || name != "Cyberpunk 2077" {
		t.Errorf("expected reloaded name 'Cyberpunk 2077', got %s", name)
	}
}
