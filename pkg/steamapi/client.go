package steamapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// SteamAPIClient queries Valve's official public API to resolve game titles.
type SteamAPIClient struct {
	HTTPClient *http.Client
	Cache      TitleCache
	BaseURL    string
}

type appDetailsResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Name string `json:"name"`
	} `json:"data"`
}

// GetDefaultCachePath returns the standard persistent cache location for DeckSweep.
func GetDefaultCachePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "appnames.json"
	}
	return filepath.Join(home, ".cache", "decksweep", "appnames.json")
}

// NewSteamAPIClient creates a new SteamAPIClient backed by a local JSON cache.
func NewSteamAPIClient(cachePath string) (*SteamAPIClient, error) {
	if cachePath == "" {
		cachePath = GetDefaultCachePath()
	}

	cache, err := NewJSONTitleCache(cachePath)
	if err != nil {
		return nil, fmt.Errorf("failed to init cache: %w", err)
	}

	return &SteamAPIClient{
		HTTPClient: &http.Client{Timeout: 8 * time.Second},
		Cache:      cache,
		BaseURL:    "https://store.steampowered.com/api/appdetails",
	}, nil
}

// ResolveAppTitle resolves an AppID to its title, checking cache first, then API.
func (c *SteamAPIClient) ResolveAppTitle(ctx context.Context, appID string) (string, error) {
	fallback := fmt.Sprintf("AppID %s", appID)

	// 1. Check local cache
	if name, found := c.Cache.Get(appID); found && name != "" {
		return name, nil
	}

	// 2. Query Valve public API
	reqURL := fmt.Sprintf("%s?appids=%s", c.BaseURL, url.QueryEscape(appID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return fallback, nil
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fallback, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fallback, nil
	}

	var rawMap map[string]appDetailsResponse
	if err := json.NewDecoder(resp.Body).Decode(&rawMap); err != nil {
		return fallback, nil
	}

	entry, ok := rawMap[appID]
	if !ok || !entry.Success || entry.Data.Name == "" {
		return fallback, nil
	}

	// 3. Cache result and save
	_ = c.Cache.Set(appID, entry.Data.Name)
	_ = c.Cache.Save()

	return entry.Data.Name, nil
}

// BatchResolve resolves multiple AppIDs concurrently.
func (c *SteamAPIClient) BatchResolve(ctx context.Context, appIDs []string) map[string]string {
	results := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Concurrency limiter to be polite to Valve API
	sem := make(chan struct{}, 5)

	for _, id := range appIDs {
		wg.Add(1)
		go func(appID string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			name, _ := c.ResolveAppTitle(ctx, appID)
			mu.Lock()
			results[appID] = name
			mu.Unlock()
		}(id)
	}

	wg.Wait()
	return results
}
