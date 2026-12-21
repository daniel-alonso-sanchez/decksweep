package cleaner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
)

func TestCleanerValidationAndDeletion(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "decksweep_cleaner_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	steamapps := filepath.Join(tempDir, "steamapps")
	shaderDir := filepath.Join(steamapps, "shadercache")
	compatDir := filepath.Join(steamapps, "compatdata")

	// 1. Valid shader folder
	validShaderPath := filepath.Join(shaderDir, "1091500")
	if err := os.MkdirAll(validShaderPath, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(validShaderPath, "data.bin"), make([]byte, 2048), 0644); err != nil {
		t.Fatalf("failed to write dummy: %v", err)
	}

	// 2. Valid compat folder
	validCompatPath := filepath.Join(compatDir, "1245620")
	if err := os.MkdirAll(validCompatPath, 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(validCompatPath, "pfx.bin"), make([]byte, 4096), 0644); err != nil {
		t.Fatalf("failed to write dummy: %v", err)
	}

	cleaner := NewDefaultCleaner()

	// Validation tests
	validItem1 := scanner.GameStorageItem{
		AppID:     "1091500",
		Category:  scanner.CategoryShaderCache,
		Path:      validShaderPath,
		SizeBytes: 2048,
	}
	validItem2 := scanner.GameStorageItem{
		AppID:     "1245620",
		Category:  scanner.CategoryCompatData,
		Path:      validCompatPath,
		SizeBytes: 4096,
	}
	maliciousItem1 := scanner.GameStorageItem{
		AppID:     "1091500",
		Category:  scanner.CategoryShaderCache,
		Path:      filepath.Join(tempDir, "steamapps", "common", "Cyberpunk"),
		SizeBytes: 1000,
	}
	maliciousItem2 := scanner.GameStorageItem{
		AppID:     "root",
		Category:  scanner.CategoryShaderCache,
		Path:      "/",
		SizeBytes: 1000,
	}
	traversalItem := scanner.GameStorageItem{
		AppID:     "../escape",
		Category:  scanner.CategoryShaderCache,
		Path:      filepath.Join(shaderDir, "..", "..", "important_dir"),
		SizeBytes: 1000,
	}

	if err := cleaner.ValidateItemPath(validItem1); err != nil {
		t.Errorf("expected validItem1 to pass validation, got: %v", err)
	}
	if err := cleaner.ValidateItemPath(validItem2); err != nil {
		t.Errorf("expected validItem2 to pass validation, got: %v", err)
	}
	if err := cleaner.ValidateItemPath(maliciousItem1); err == nil {
		t.Errorf("expected maliciousItem1 (in common/) to fail validation")
	}
	if err := cleaner.ValidateItemPath(maliciousItem2); err == nil {
		t.Errorf("expected maliciousItem2 (root) to fail validation")
	}
	if err := cleaner.ValidateItemPath(traversalItem); err == nil {
		t.Errorf("expected traversalItem to fail validation")
	}

	// Test Critical 1: Nested folder with steamapps in parent but wrong grandparent
	fakeNestedItem := scanner.GameStorageItem{
		AppID:     "1091500",
		Category:  scanner.CategoryShaderCache,
		Path:      filepath.Join(tempDir, "steamapps", "custom_folder", "sub", "shadercache", "1091500"),
		SizeBytes: 100,
	}
	if err := cleaner.ValidateItemPath(fakeNestedItem); err == nil {
		t.Errorf("expected fakeNestedItem (grandparent != steamapps) to fail validation")
	}

	// Test Critical 2: Non-numeric folder name
	nonNumericItem := scanner.GameStorageItem{
		AppID:     "mesa_shader_cache",
		Category:  scanner.CategoryShaderCache,
		Path:      filepath.Join(shaderDir, "mesa_shader_cache"),
		SizeBytes: 100,
	}
	if err := cleaner.ValidateItemPath(nonNumericItem); err == nil {
		t.Errorf("expected non-numeric folder to fail validation")
	}

	// Deletion test
	report, err := cleaner.DeleteItems([]scanner.GameStorageItem{validItem1, validItem2})
	if err != nil {
		t.Fatalf("DeleteItems failed: %v", err)
	}

	if report.ReclaimedBytes != 6144 {
		t.Errorf("expected 6144 reclaimed bytes, got %d", report.ReclaimedBytes)
	}
	if len(report.DeletedItems) != 2 {
		t.Errorf("expected 2 deleted items, got %d", len(report.DeletedItems))
	}
	if len(report.FailedItems) != 0 {
		t.Errorf("expected 0 failed items, got %v", report.FailedItems)
	}

	// Verify paths physically removed
	if _, err := os.Stat(validShaderPath); !os.IsNotExist(err) {
		t.Errorf("expected validShaderPath to be removed from disk")
	}
	if _, err := os.Stat(validCompatPath); !os.IsNotExist(err) {
		t.Errorf("expected validCompatPath to be removed from disk")
	}
}
