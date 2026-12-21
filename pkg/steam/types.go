package steam

// LibraryFolder represents a detected Steam library directory on disk.
type LibraryFolder struct {
	Path       string `json:"path"`
	Label      string `json:"label"`
	TotalBytes uint64 `json:"total_bytes"`
	FreeBytes  uint64 `json:"free_bytes"`
}

// InstalledApp represents an installed game parsed from an appmanifest_*.acf file.
type InstalledApp struct {
	AppID       string `json:"appid"`
	Name        string `json:"name"`
	LibraryPath string `json:"library_path"`
	InstallDir  string `json:"installdir"`
	SizeOnDisk  uint64 `json:"size_on_disk"`
}

// InstalledAppRegistry aggregates all installed apps discovered across all libraries.
type InstalledAppRegistry struct {
	Apps map[string]InstalledApp `json:"apps"`
}

// NewInstalledAppRegistry creates a new empty InstalledAppRegistry.
func NewInstalledAppRegistry() *InstalledAppRegistry {
	return &InstalledAppRegistry{
		Apps: make(map[string]InstalledApp),
	}
}

// IsInstalled returns true if the AppID exists in any library.
func (r *InstalledAppRegistry) IsInstalled(appID string) bool {
	if r == nil || r.Apps == nil {
		return false
	}
	_, found := r.Apps[appID]
	return found
}
