package steam

import (
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Default Steam paths to probe for libraryfolders.vdf
func getCandidateVDFPaths() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}

	var candidates []string

	if runtime.GOOS == "windows" {
		candidates = append(candidates,
			`C:\Program Files (x86)\Steam\steamapps\libraryfolders.vdf`,
			`C:\Program Files\Steam\steamapps\libraryfolders.vdf`,
			`D:\SteamLibrary\steamapps\libraryfolders.vdf`,
		)
	} else {
		// Linux & SteamOS
		if home != "" {
			candidates = append(candidates,
				filepath.Join(home, ".local/share/Steam/steamapps/libraryfolders.vdf"),
				filepath.Join(home, ".steam/steam/steamapps/libraryfolders.vdf"),
				filepath.Join(home, ".var/app/com.valvesoftware.Steam/.local/share/Steam/steamapps/libraryfolders.vdf"),
			)
		}
		// SteamOS MicroSD default mount
		candidates = append(candidates,
			"/run/media/mmcblk0p1/steamapps/libraryfolders.vdf",
		)
	}

	return candidates
}

// DiscoverSteamLibraries detects all available Steam libraries on the system.
func DiscoverSteamLibraries(customPaths []string) ([]LibraryFolder, error) {
	slog.Info("Discovering Steam libraries", "custom_count", len(customPaths))
	seenPaths := make(map[string]bool)
	var libraries []LibraryFolder

	addLib := func(path string, label string) {
		clean := filepath.Clean(path)
		if seenPaths[clean] {
			return
		}

		// Ensure it has steamapps subfolder or is already pointing to steamapps
		info, err := os.Stat(clean)
		if err != nil || !info.IsDir() {
			return
		}

		total, free, diskErr := GetDiskUsage(clean)
		if diskErr != nil {
			slog.Debug("Failed to get disk usage for library", "path", clean, "error", diskErr)
		}

		seenPaths[clean] = true
		libraries = append(libraries, LibraryFolder{
			Path:       clean,
			Label:      label,
			TotalBytes: total,
			FreeBytes:  free,
		})
		slog.Debug("Steam library detected", "path", clean, "label", label, "total_bytes", total, "free_bytes", free)
	}

	// 1. Process custom paths first
	for _, cp := range customPaths {
		addLib(cp, "Personalizada")
	}

	// 2. Scan candidate libraryfolders.vdf files
	candidates := getCandidateVDFPaths()
	for _, vdfPath := range candidates {
		data, err := os.ReadFile(vdfPath)
		if err != nil {
			continue
		}

		// Add the directory containing the vdf's steamapps parent
		vdfDir := filepath.Dir(filepath.Dir(vdfPath))
		addLib(vdfDir, "Principal")

		// Parse sub-libraries from the VDF
		paths, err := ParseLibraryFoldersVDF(string(data))
		if err == nil {
			for _, p := range paths {
				label := "Secundaria"
				if strings.Contains(p, "mmcblk") || strings.Contains(p, "media") {
					label = "MicroSD / Extra"
				}
				addLib(p, label)
			}
		}
	}

	slog.Info("Finished library discovery", "found_count", len(libraries))
	return libraries, nil
}

// BuildGlobalAppRegistry scans all libraries for appmanifest_*.acf and builds a global registry.
func BuildGlobalAppRegistry(libraries []LibraryFolder) (*InstalledAppRegistry, error) {
	slog.Info("Building global app registry", "libraries_count", len(libraries))
	registry := NewInstalledAppRegistry()

	for _, lib := range libraries {
		steamappsDir := filepath.Join(lib.Path, "steamapps")
		if _, err := os.Stat(steamappsDir); os.IsNotExist(err) {
			// Some paths might already point to steamapps
			if filepath.Base(lib.Path) == "steamapps" {
				steamappsDir = lib.Path
			} else {
				continue
			}
		}

		entries, err := os.ReadDir(steamappsDir)
		if err != nil {
			slog.Warn("Failed to read steamapps directory", "path", steamappsDir, "error", err)
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			name := entry.Name()
			if strings.HasPrefix(name, "appmanifest_") && strings.HasSuffix(name, ".acf") {
				filePath := filepath.Join(steamappsDir, name)
				data, err := os.ReadFile(filePath)
				if err != nil {
					slog.Warn("Failed to read appmanifest file", "path", filePath, "error", err)
					continue
				}

				app, err := ParseAppManifest(string(data))
				if err == nil && app.AppID != "" {
					app.LibraryPath = lib.Path
					registry.Apps[app.AppID] = app
					slog.Debug("Parsed app manifest", "app_id", app.AppID, "name", app.Name, "library", lib.Path)
				}
			}
		}
	}

	slog.Info("Finished building global app registry", "apps_count", len(registry.Apps))
	return registry, nil
}
