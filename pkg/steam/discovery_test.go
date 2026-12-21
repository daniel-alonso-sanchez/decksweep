package steam

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildGlobalAppRegistry(t *testing.T) {
	// Create a mock filesystem with two libraries:
	// Lib 1: Internal SSD
	// Lib 2: MicroSD
	tempDir, err := os.MkdirTemp("", "decksweep_discovery_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	lib1 := filepath.Join(tempDir, "internal")
	lib2 := filepath.Join(tempDir, "microsd")

	steamapps1 := filepath.Join(lib1, "steamapps")
	steamapps2 := filepath.Join(lib2, "steamapps")

	if err := os.MkdirAll(steamapps1, 0755); err != nil {
		t.Fatalf("failed to create steamapps1: %v", err)
	}
	if err := os.MkdirAll(steamapps2, 0755); err != nil {
		t.Fatalf("failed to create steamapps2: %v", err)
	}

	// Add manifest to Lib 1: Cyberpunk 2077 (1091500)
	manifest1 := `"AppState"
{
	"appid"		"1091500"
	"name"		"Cyberpunk 2077"
	"installdir"		"Cyberpunk 2077"
	"SizeOnDisk"		"70000000000"
}`
	if err := os.WriteFile(filepath.Join(steamapps1, "appmanifest_1091500.acf"), []byte(manifest1), 0644); err != nil {
		t.Fatalf("failed to write manifest 1: %v", err)
	}

	// Add manifest to Lib 2: Elden Ring (1245620)
	manifest2 := `"AppState"
{
	"appid"		"1245620"
	"name"		"Elden Ring"
	"installdir"		"ELDEN RING"
	"SizeOnDisk"		"50000000000"
}`
	if err := os.WriteFile(filepath.Join(steamapps2, "appmanifest_1245620.acf"), []byte(manifest2), 0644); err != nil {
		t.Fatalf("failed to write manifest 2: %v", err)
	}

	libs := []LibraryFolder{
		{Path: lib1, Label: "Internal"},
		{Path: lib2, Label: "MicroSD"},
	}

	registry, err := BuildGlobalAppRegistry(libs)
	if err != nil {
		t.Fatalf("BuildGlobalAppRegistry failed: %v", err)
	}

	if len(registry.Apps) != 2 {
		t.Fatalf("expected 2 apps in registry, got %d", len(registry.Apps))
	}

	if !registry.IsInstalled("1091500") {
		t.Errorf("expected 1091500 (Cyberpunk 2077) to be marked as installed")
	}

	if !registry.IsInstalled("1245620") {
		t.Errorf("expected 1245620 (Elden Ring) to be marked as installed")
	}

	if registry.IsInstalled("999999") {
		t.Errorf("uninstalled app 999999 should not be marked as installed")
	}
}

func TestDiscoverSteamLibrariesWithCustom(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "decksweep_custom_lib_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	customLib := filepath.Join(tempDir, "custom_steam")
	if err := os.MkdirAll(filepath.Join(customLib, "steamapps"), 0755); err != nil {
		t.Fatalf("failed to create custom steamapps: %v", err)
	}

	libs, err := DiscoverSteamLibraries([]string{customLib})
	if err != nil {
		t.Fatalf("DiscoverSteamLibraries failed: %v", err)
	}

	found := false
	for _, l := range libs {
		if l.Path == customLib {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("expected custom library %q to be in discovered libraries", customLib)
	}
}
