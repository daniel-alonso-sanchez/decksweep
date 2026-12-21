package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/daniel-alonso-sanchez/decksweep/pkg/steam"
)

func TestStorageScanner(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "decksweep_scanner_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	steamapps := filepath.Join(tempDir, "steamapps")
	shaderDir := filepath.Join(steamapps, "shadercache")
	compatDir := filepath.Join(steamapps, "compatdata")

	// Create test folders:
	// 1. Installed game: 1091500 (Cyberpunk) in shadercache
	cyberpunkShader := filepath.Join(shaderDir, "1091500")
	if err := os.MkdirAll(cyberpunkShader, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(cyberpunkShader, "dxvk.cache"), make([]byte, 1024), 0644); err != nil {
		t.Fatalf("failed to write dummy file: %v", err)
	}

	// 2. Orphaned game: 990080 (Hogwarts Legacy) in shadercache
	hogwartsShader := filepath.Join(shaderDir, "990080")
	if err := os.MkdirAll(hogwartsShader, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(hogwartsShader, "mesa.cache"), make([]byte, 2048), 0644); err != nil {
		t.Fatalf("failed to write dummy file: %v", err)
	}

	// 3. Non-Steam synthetic shortcut: 2500000000 in compatdata
	nonSteamCompat := filepath.Join(compatDir, "2500000000")
	if err := os.MkdirAll(nonSteamCompat, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nonSteamCompat, "pfx.reg"), make([]byte, 4096), 0644); err != nil {
		t.Fatalf("failed to write dummy file: %v", err)
	}

	// 4. Non-numeric system cache folder (mesa_shader_cache) in shadercache
	systemCache := filepath.Join(shaderDir, "mesa_shader_cache")
	if err := os.MkdirAll(systemCache, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(systemCache, "mesa.bin"), make([]byte, 1024), 0644); err != nil {
		t.Fatalf("failed to write dummy: %v", err)
	}

	// Registry only contains 1091500 as installed
	registry := steam.NewInstalledAppRegistry()
	registry.Apps["1091500"] = steam.InstalledApp{
		AppID: "1091500",
		Name:  "Cyberpunk 2077",
	}

	scanner := NewDefaultScanner()
	result, err := scanner.ScanLibrary(steam.LibraryFolder{Path: tempDir}, registry)
	if err != nil {
		t.Fatalf("ScanLibrary failed: %v", err)
	}

	if result.TotalShadersBytes != 4096 {
		t.Errorf("expected 4096 total shader bytes, got %d", result.TotalShadersBytes)
	}
	if result.TotalCompatBytes != 4096 {
		t.Errorf("expected 4096 total compat bytes, got %d", result.TotalCompatBytes)
	}

	// Verify items
	var foundCyberpunk, foundHogwarts, foundNonSteam bool
	for _, item := range result.ShaderItems {
		if item.AppID == "1091500" {
			foundCyberpunk = true
			if item.Status != ItemStatusInstalled {
				t.Errorf("expected 1091500 status to be installed, got %s", item.Status)
			}
			if item.Name != "Cyberpunk 2077" {
				t.Errorf("expected name Cyberpunk 2077, got %s", item.Name)
			}
		}
		if item.AppID == "990080" {
			foundHogwarts = true
			if item.Status != ItemStatusOrphan {
				t.Errorf("expected 990080 status to be orphan, got %s", item.Status)
			}
		}
		if item.AppID == "mesa_shader_cache" {
			if item.Status == ItemStatusOrphan {
				t.Errorf("non-numeric folder mesa_shader_cache must NOT be orphan (got %s)", item.Status)
			}
		}
	}

	for _, item := range result.CompatItems {
		if item.AppID == "2500000000" {
			foundNonSteam = true
			if item.Status != ItemStatusNonSteam {
				t.Errorf("expected 2500000000 status to be non-steam, got %s", item.Status)
			}
		}
	}

	if !foundCyberpunk || !foundHogwarts || !foundNonSteam {
		t.Errorf("missing scanned items: cyberpunk=%v, hogwarts=%v, nonSteam=%v", foundCyberpunk, foundHogwarts, foundNonSteam)
	}
}
