package steamapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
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
		slog.Debug("Resolved app title from local cache", "app_id", appID, "title", name)
		return name, nil
	}

	slog.Debug("Local cache miss, querying Steam API", "app_id", appID)

	// 2. Query Valve public API
	reqURL := fmt.Sprintf("%s?appids=%s", c.BaseURL, url.QueryEscape(appID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		slog.Warn("Failed to create Steam API request", "app_id", appID, "error", err)
		return fallback, nil
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		slog.Warn("Steam API request error", "app_id", appID, "error", err)
		return fallback, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Warn("Steam API returned non-OK status", "app_id", appID, "status", resp.StatusCode)
		return fallback, nil
	}

	var rawMap map[string]appDetailsResponse
	if err := json.NewDecoder(resp.Body).Decode(&rawMap); err != nil {
		slog.Warn("Failed to decode Steam API response", "app_id", appID, "error", err)
		return fallback, nil
	}

	entry, ok := rawMap[appID]
	if !ok || !entry.Success || entry.Data.Name == "" {
		slog.Debug("Steam API returned no data or unsuccessful response", "app_id", appID)
		return fallback, nil
	}

	// 3. Cache result and save
	if setErr := c.Cache.Set(appID, entry.Data.Name); setErr != nil {
		slog.Warn("Failed to update title cache", "app_id", appID, "error", setErr)
	}
	if saveErr := c.Cache.Save(); saveErr != nil {
		slog.Warn("Failed to persist title cache", "app_id", appID, "error", saveErr)
	}

	slog.Info("Resolved app title from Steam API", "app_id", appID, "title", entry.Data.Name)
	return entry.Data.Name, nil
}

// BatchResolve resolves multiple AppIDs concurrently.
func (c *SteamAPIClient) BatchResolve(ctx context.Context, appIDs []string) map[string]string {
	slog.Info("Starting batch resolve for app titles", "count", len(appIDs))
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

			name, err := c.ResolveAppTitle(ctx, appID)
			if err != nil {
				slog.Debug("ResolveAppTitle returned error", "app_id", appID, "error", err)
			}
			mu.Lock()
			results[appID] = name
			mu.Unlock()
		}(id)
	}

	wg.Wait()
	slog.Info("Completed batch resolve for app titles", "resolved_count", len(results))
	return results
}
