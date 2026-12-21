package cleaner

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
)

// DeletionReport summarizes the outcome of a batch deletion operation.
type DeletionReport struct {
	DeletedItems   []scanner.GameStorageItem `json:"deleted_items"`
	FailedItems    map[string]error          `json:"failed_items"`
	ReclaimedBytes int64                     `json:"reclaimed_bytes"`
}

// Cleaner defines the interface for safely validating and deleting storage folders.
type Cleaner interface {
	ValidateItemPath(item scanner.GameStorageItem) error
	DeleteItems(items []scanner.GameStorageItem) (*DeletionReport, error)
}

// DefaultCleaner implements Cleaner.
type DefaultCleaner struct{}

// NewDefaultCleaner creates a new DefaultCleaner instance.
func NewDefaultCleaner() *DefaultCleaner {
	return &DefaultCleaner{}
}

// ValidateItemPath enforces that the target directory strictly belongs to shadercache or compatdata.
func (c *DefaultCleaner) ValidateItemPath(item scanner.GameStorageItem) error {
	cleanPath := filepath.Clean(item.Path)

	if cleanPath == "" || cleanPath == "/" || cleanPath == "." {
		return fmt.Errorf("invalid path: cannot target root or empty path")
	}

	// Target base name must match AppID
	baseName := filepath.Base(cleanPath)
	if baseName != item.AppID {
		return fmt.Errorf("path mismatch: folder name %q does not match appid %q", baseName, item.AppID)
	}

	// AppID must be strictly numeric
	if _, err := strconv.ParseUint(item.AppID, 10, 64); err != nil {
		return fmt.Errorf("safety violation: folder %q is not a numeric Steam AppID", item.AppID)
	}

	// Parent folder must be shadercache or compatdata
	parentDir := filepath.Base(filepath.Dir(cleanPath))
	switch item.Category {
	case scanner.CategoryShaderCache:
		if parentDir != "shadercache" {
			return fmt.Errorf("safety violation: folder %q is not in a shadercache directory", cleanPath)
		}
	case scanner.CategoryCompatData:
		if parentDir != "compatdata" {
			return fmt.Errorf("safety violation: folder %q is not in a compatdata directory", cleanPath)
		}
	default:
		return fmt.Errorf("unknown category: %s", item.Category)
	}

	// Grandparent must be strictly steamapps
	grandparentDir := filepath.Base(filepath.Dir(filepath.Dir(cleanPath)))
	if grandparentDir != "steamapps" {
		return fmt.Errorf("safety violation: folder %q is outside steamapps structure", cleanPath)
	}

	return nil
}

// DeleteItems permanently removes validated folders from disk and reports reclaimed space.
func (c *DefaultCleaner) DeleteItems(items []scanner.GameStorageItem) (*DeletionReport, error) {
	slog.Info("Starting item deletion batch", "count", len(items))
	report := &DeletionReport{
		DeletedItems: make([]scanner.GameStorageItem, 0, len(items)),
		FailedItems:  make(map[string]error),
	}

	for _, item := range items {
		if err := c.ValidateItemPath(item); err != nil {
			slog.Warn("Item validation failed", "app_id", item.AppID, "path", item.Path, "error", err)
			report.FailedItems[item.AppID] = fmt.Errorf("validation error: %w", err)
			continue
		}

		// Ensure directory actually exists before deletion
		info, err := os.Stat(item.Path)
		if err != nil {
			slog.Warn("Target does not exist", "app_id", item.AppID, "path", item.Path, "error", err)
			report.FailedItems[item.AppID] = fmt.Errorf("target does not exist: %w", err)
			continue
		}
		if !info.IsDir() {
			slog.Warn("Target is not a directory", "app_id", item.AppID, "path", item.Path)
			report.FailedItems[item.AppID] = fmt.Errorf("target is not a directory")
			continue
		}

		if err := os.RemoveAll(item.Path); err != nil {
			slog.Error("Failed to remove directory", "app_id", item.AppID, "path", item.Path, "error", err)
			report.FailedItems[item.AppID] = fmt.Errorf("failed to remove directory: %w", err)
			continue
		}

		slog.Info("Successfully removed directory", "app_id", item.AppID, "path", item.Path, "bytes", item.SizeBytes)
		report.DeletedItems = append(report.DeletedItems, item)
		report.ReclaimedBytes += item.SizeBytes
	}

	slog.Info("Finished deletion batch",
		"deleted_count", len(report.DeletedItems),
		"failed_count", len(report.FailedItems),
		"reclaimed_bytes", report.ReclaimedBytes,
	)

	return report, nil
}
