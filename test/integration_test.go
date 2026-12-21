package test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daniel-alonso-sanchez/decksweep/pkg/cleaner"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/logger"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/steam"
)

func TestFullWorkflowE2E(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "decksweep_e2e_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Setup Lib 1 (Internal) and Lib 2 (MicroSD)
	lib1 := filepath.Join(tempDir, "internal")
	lib2 := filepath.Join(tempDir, "microsd")

	steamapps1 := filepath.Join(lib1, "steamapps")
	steamapps2 := filepath.Join(lib2, "steamapps")

	if err := os.MkdirAll(steamapps1, 0755); err != nil {
		t.Fatalf("failed to mkdir: %v", err)
	}
	if err := os.MkdirAll(steamapps2, 0755); err != nil {
		t.Fatalf("failed to mkdir: %v", err)
	}

	// 1. Manifests: Cyberpunk on Lib1, Elden Ring on Lib2
	manifestCyberpunk := `"AppState"
{
	"appid"		"1091500"
	"name"		"Cyberpunk 2077"
	"installdir"	"Cyberpunk 2077"
	"SizeOnDisk"	"70000000000"
}`
	manifestElden := `"AppState"
{
	"appid"		"1245620"
	"name"		"Elden Ring"
	"installdir"	"ELDEN RING"
	"SizeOnDisk"	"50000000000"
}`

	_ = os.WriteFile(filepath.Join(steamapps1, "appmanifest_1091500.acf"), []byte(manifestCyberpunk), 0644)
	_ = os.WriteFile(filepath.Join(steamapps2, "appmanifest_1245620.acf"), []byte(manifestElden), 0644)

	// 2. Storage on Lib1:
	// - 1091500 (Installed on Lib1)
	// - 1245620 (Installed on Lib2, but shaders live on Lib1 - Steam Deck behavior!)
	// - 990080 (Orphaned - uninstalled game)
	shaderDir1 := filepath.Join(steamapps1, "shadercache")
	compatDir1 := filepath.Join(steamapps1, "compatdata")

	_ = os.MkdirAll(filepath.Join(shaderDir1, "1091500"), 0755)
	_ = os.WriteFile(filepath.Join(shaderDir1, "1091500", "cache.bin"), make([]byte, 5000), 0644)

	_ = os.MkdirAll(filepath.Join(shaderDir1, "1245620"), 0755)
	_ = os.WriteFile(filepath.Join(shaderDir1, "1245620", "cache.bin"), make([]byte, 3000), 0644)

	_ = os.MkdirAll(filepath.Join(shaderDir1, "990080"), 0755)
	_ = os.WriteFile(filepath.Join(shaderDir1, "990080", "cache.bin"), make([]byte, 8000), 0644)

	_ = os.MkdirAll(filepath.Join(compatDir1, "990080"), 0755)
	_ = os.WriteFile(filepath.Join(compatDir1, "990080", "pfx.bin"), make([]byte, 12000), 0644)

	// Run Step 1: Discover
	libs, err := steam.DiscoverSteamLibraries([]string{lib1, lib2})
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}

	// Run Step 2: Global Registry
	registry, err := steam.BuildGlobalAppRegistry(libs)
	if err != nil {
		t.Fatalf("BuildGlobalAppRegistry failed: %v", err)
	}

	// Verify both games are registered as installed
	if !registry.IsInstalled("1091500") || !registry.IsInstalled("1245620") {
		t.Fatalf("both games must be registered as installed")
	}

	// Run Step 3: Scan Lib1
	sc := scanner.NewDefaultScanner()
	scanResult, err := sc.ScanLibrary(steam.LibraryFolder{Path: lib1}, registry)
	if err != nil {
		t.Fatalf("ScanLibrary failed: %v", err)
	}

	// Verify that Elden Ring (1245620) is NOT marked as orphan, even though it was installed on Lib2!
	for _, item := range scanResult.ShaderItems {
		if item.AppID == "1245620" && item.Status != scanner.ItemStatusInstalled {
			t.Errorf("cross-library game 1245620 must be ItemStatusInstalled, got %s", item.Status)
		}
		if item.AppID == "990080" && item.Status != scanner.ItemStatusOrphan {
			t.Errorf("uninstalled game 990080 must be ItemStatusOrphan, got %s", item.Status)
		}
	}

	// Run Step 4: Delete orphans
	var toDelete []scanner.GameStorageItem
	for _, item := range scanResult.ShaderItems {
		if item.Status == scanner.ItemStatusOrphan {
			toDelete = append(toDelete, item)
		}
	}
	for _, item := range scanResult.CompatItems {
		if item.Status == scanner.ItemStatusOrphan {
			toDelete = append(toDelete, item)
		}
	}

	cl := cleaner.NewDefaultCleaner()
	report, err := cl.DeleteItems(toDelete)
	if err != nil {
		t.Fatalf("DeleteItems failed: %v", err)
	}

	// Expected reclaimed: 8000 (shader) + 12000 (compat) = 20000 bytes
	if report.ReclaimedBytes != 20000 {
		t.Errorf("expected 20000 reclaimed bytes, got %d", report.ReclaimedBytes)
	}

	// Verify files removed
	if _, err := os.Stat(filepath.Join(shaderDir1, "990080")); !os.IsNotExist(err) {
		t.Errorf("orphan shader 990080 should be deleted")
	}
	if _, err := os.Stat(filepath.Join(compatDir1, "990080")); !os.IsNotExist(err) {
		t.Errorf("orphan compat 990080 should be deleted")
	}

	// Verify installed game files remain untouched
	if _, err := os.Stat(filepath.Join(shaderDir1, "1091500", "cache.bin")); err != nil {
		t.Errorf("Cyberpunk shaders must remain intact: %v", err)
	}
	if _, err := os.Stat(filepath.Join(shaderDir1, "1245620", "cache.bin")); err != nil {
		t.Errorf("Elden Ring shaders must remain intact: %v", err)
	}
	if _, err := os.Stat(filepath.Join(steamapps1, "appmanifest_1091500.acf")); err != nil {
		t.Errorf("Cyberpunk manifest must remain intact: %v", err)
	}
}

func TestStructuredLoggingIntegration(t *testing.T) {
	tempDir := t.TempDir()
	logPath := filepath.Join(tempDir, "decksweep.log")

	var consoleBuf bytes.Buffer
	l, cleanup, err := logger.Init(logger.Options{
		Level:       "DEBUG",
		LogFilePath: logPath,
		ConsoleOut:  &consoleBuf,
	})
	if err != nil {
		t.Fatalf("failed to init logger: %v", err)
	}
	defer cleanup()

	// Verify logger works directly
	l.Info("integration test started", "test_id", "dsw-009")

	// Trigger library discovery and cleaning to generate logs
	if _, discErr := steam.DiscoverSteamLibraries(nil); discErr != nil {
		t.Logf("DiscoverSteamLibraries notice: %v", discErr)
	}

	// Clean a dummy folder to verify cleaner logs
	dummyDir := filepath.Join(tempDir, "steamapps", "shadercache", "12345")
	if err := os.MkdirAll(dummyDir, 0755); err != nil {
		t.Fatalf("failed to create dummy dir: %v", err)
	}
	cl := cleaner.NewDefaultCleaner()
	if _, delErr := cl.DeleteItems([]scanner.GameStorageItem{
		{
			AppID:     "12345",
			Path:      dummyDir,
			Category:  scanner.CategoryShaderCache,
			SizeBytes: 100,
		},
	}); delErr != nil {
		t.Fatalf("DeleteItems failed: %v", delErr)
	}

	output := consoleBuf.String()
	if !strings.Contains(output, "integration test started") {
		t.Errorf("expected console log to contain test marker")
	}
	if !strings.Contains(output, "Starting item deletion batch") {
		t.Errorf("expected console log to contain cleaner deletion batch")
	}

	// Verify file log persistence
	fileBytes, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}
	fileStr := string(fileBytes)
	if !strings.Contains(fileStr, "Starting item deletion batch") {
		t.Errorf("expected file log to contain deletion batch log")
	}
	if !strings.Contains(fileStr, "Successfully removed directory") {
		t.Errorf("expected file log to contain successful removal log")
	}
}
