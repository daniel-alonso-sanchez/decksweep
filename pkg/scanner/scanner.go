package scanner

import (
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/daniel-alonso-sanchez/decksweep/pkg/steam"
)

// DefaultScanner implements the Scanner interface.
type DefaultScanner struct{}

// NewDefaultScanner creates a new instance of DefaultScanner.
func NewDefaultScanner() *DefaultScanner {
	return &DefaultScanner{}
}

// CalculateDirSize walks the directory tree at path and calculates the total byte size.
func (s *DefaultScanner) CalculateDirSize(path string) (int64, error) {
	var totalSize int64

	err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			// Skip unreadable files or directories safely without halting walk
			return nil
		}
		if !d.IsDir() {
			info, err := d.Info()
			if err == nil {
				totalSize += info.Size()
			}
		}
		return nil
	})

	if err != nil {
		return 0, fmt.Errorf("failed to walk directory %s: %w", path, err)
	}

	return totalSize, nil
}

// ScanLibrary scans both shadercache and compatdata in the given library folder.
func (s *DefaultScanner) ScanLibrary(lib steam.LibraryFolder, registry *steam.InstalledAppRegistry) (*ScanResult, error) {
	slog.Info("Starting library scan", "path", lib.Path, "label", lib.Label)

	result := &ScanResult{
		LibraryPath: lib.Path,
		ShaderItems: make([]GameStorageItem, 0),
		CompatItems: make([]GameStorageItem, 0),
	}

	steamappsDir := filepath.Join(lib.Path, "steamapps")
	if _, err := os.Stat(steamappsDir); os.IsNotExist(err) {
		if filepath.Base(lib.Path) == "steamapps" {
			steamappsDir = lib.Path
		}
	}

	shaderDir := filepath.Join(steamappsDir, "shadercache")
	compatDir := filepath.Join(steamappsDir, "compatdata")

	var wg sync.WaitGroup
	var mu sync.Mutex

	// Scan Shaders
	wg.Add(1)
	go func() {
		defer wg.Done()
		items, total := s.scanCategoryDir(shaderDir, CategoryShaderCache, registry)
		mu.Lock()
		result.ShaderItems = items
		result.TotalShadersBytes = total
		mu.Unlock()
	}()

	// Scan Compatdata
	wg.Add(1)
	go func() {
		defer wg.Done()
		items, total := s.scanCategoryDir(compatDir, CategoryCompatData, registry)
		mu.Lock()
		result.CompatItems = items
		result.TotalCompatBytes = total
		mu.Unlock()
	}()

	wg.Wait()

	orphanCount := 0
	for _, it := range result.ShaderItems {
		if it.Status == ItemStatusOrphan {
			orphanCount++
		}
	}
	for _, it := range result.CompatItems {
		if it.Status == ItemStatusOrphan {
			orphanCount++
		}
	}

	slog.Info("Finished library scan",
		"path", lib.Path,
		"shader_items", len(result.ShaderItems),
		"compat_items", len(result.CompatItems),
		"orphans_detected", orphanCount,
		"shaders_bytes", result.TotalShadersBytes,
		"compat_bytes", result.TotalCompatBytes,
	)

	return result, nil
}

func (s *DefaultScanner) scanCategoryDir(dir string, category StorageCategory, registry *steam.InstalledAppRegistry) ([]GameStorageItem, int64) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0
	}

	type subResult struct {
		item GameStorageItem
	}

	resChan := make(chan subResult, len(entries))
	var wg sync.WaitGroup

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		appID := entry.Name()
		folderPath := filepath.Join(dir, appID)

		wg.Add(1)
		go func(id, path string) {
			defer wg.Done()
			size, sizeErr := s.CalculateDirSize(path)
			if sizeErr != nil {
				slog.Warn("Failed to calculate directory size", "path", path, "error", sizeErr)
			}

			status := ItemStatusOrphan
			name := fmt.Sprintf("AppID %s", id)

			// Check if numeric AppID
			parsedID, err := strconv.ParseUint(id, 10, 64)
			if err != nil {
				// Non-numeric system/driver folder (e.g. mesa_shader_cache, .cache)
				status = ItemStatusNonSteam
				name = fmt.Sprintf("Caché Sistema / No-Steam (%s)", id)
			} else if parsedID > 2147483647 {
				// Synthetic non-Steam shortcut ID
				status = ItemStatusNonSteam
				name = fmt.Sprintf("No-Steam (%s)", id)
			} else if registry != nil && registry.IsInstalled(id) {
				status = ItemStatusInstalled
				if app, ok := registry.Apps[id]; ok && app.Name != "" {
					name = app.Name
				}
			}

			resChan <- subResult{
				item: GameStorageItem{
					AppID:     id,
					Name:      name,
					Category:  category,
					Path:      path,
					SizeBytes: size,
					Status:    status,
				},
			}
		}(appID, folderPath)
	}

	wg.Wait()
	close(resChan)

	var items []GameStorageItem
	var totalSize int64
	for r := range resChan {
		items = append(items, r.item)
		totalSize += r.item.SizeBytes
	}

	slog.Debug("Completed scanning category directory",
		"category", category,
		"dir", dir,
		"count", len(items),
		"bytes", totalSize,
	)

	return items, totalSize
}
