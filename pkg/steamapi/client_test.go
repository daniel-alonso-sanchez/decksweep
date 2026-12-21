package steamapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSteamAPIClient(t *testing.T) {
	// Mock Steam Store API server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appID := r.URL.Query().Get("appids")

		switch appID {
		case "1091500":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{
				"1091500": {
					"success": true,
					"data": {
						"type": "game",
						"name": "Cyberpunk 2077"
					}
				}
			}`))
		case "404":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{
				"404": {
					"success": false
				}
			}`))
		default:
			http.Error(w, "server error", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	tempDir, err := os.MkdirTemp("", "decksweep_client_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	client, err := NewSteamAPIClient(filepath.Join(tempDir, "cache.json"))
	if err != nil {
		t.Fatalf("NewSteamAPIClient failed: %v", err)
	}
	client.BaseURL = server.URL

	ctx := context.Background()

	// 1. Successful lookup
	name, err := client.ResolveAppTitle(ctx, "1091500")
	if err != nil {
		t.Fatalf("unexpected error resolving 1091500: %v", err)
	}
	if name != "Cyberpunk 2077" {
		t.Errorf("expected 'Cyberpunk 2077', got %s", name)
	}

	// Verify it was cached
	cachedName, found := client.Cache.Get("1091500")
	if !found || cachedName != "Cyberpunk 2077" {
		t.Errorf("expected 1091500 to be in cache, got %s (found=%v)", cachedName, found)
	}

	// 2. Unsuccessful lookup (success: false) should return fallback without error
	name404, err := client.ResolveAppTitle(ctx, "404")
	if err != nil {
		t.Fatalf("unexpected error resolving 404: %v", err)
	}
	if name404 != "AppID 404" {
		t.Errorf("expected fallback 'AppID 404', got %s", name404)
	}

	// 3. Batch resolve
	batchResults := client.BatchResolve(ctx, []string{"1091500", "404"})
	if batchResults["1091500"] != "Cyberpunk 2077" {
		t.Errorf("expected batch 1091500 'Cyberpunk 2077', got %s", batchResults["1091500"])
	}
	if batchResults["404"] != "AppID 404" {
		t.Errorf("expected batch 404 'AppID 404', got %s", batchResults["404"])
	}
}
