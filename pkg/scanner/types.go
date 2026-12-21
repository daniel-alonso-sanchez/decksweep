package scanner

import "github.com/daniel-alonso-sanchez/decksweep/pkg/steam"

// StorageCategory identifies whether the data is shadercache or compatdata.
type StorageCategory string

const (
	CategoryShaderCache StorageCategory = "shadercache"
	CategoryCompatData  StorageCategory = "compatdata"
)

// ItemStatus classifies the installation state of the game folder.
type ItemStatus string

const (
	ItemStatusInstalled ItemStatus = "installed"
	ItemStatusOrphan    ItemStatus = "orphan"
	ItemStatusNonSteam  ItemStatus = "non-steam"
)

// GameStorageItem represents an individual AppID folder discovered on disk.
type GameStorageItem struct {
	AppID      string          `json:"appid"`
	Name       string          `json:"name"`
	Category   StorageCategory `json:"category"`
	Path       string          `json:"path"`
	SizeBytes  int64           `json:"size_bytes"`
	Status     ItemStatus      `json:"status"`
	IsSelected bool            `json:"is_selected"`
}

// ScanResult contains all scanned items and totals for a given Steam library.
type ScanResult struct {
	LibraryPath       string            `json:"library_path"`
	TotalShadersBytes int64             `json:"total_shaders_bytes"`
	TotalCompatBytes  int64             `json:"total_compat_bytes"`
	ShaderItems       []GameStorageItem `json:"shader_items"`
	CompatItems       []GameStorageItem `json:"compat_items"`
}

// Scanner defines the interface for scanning Steam storage folders.
type Scanner interface {
	ScanLibrary(lib steam.LibraryFolder, registry *steam.InstalledAppRegistry) (*ScanResult, error)
	CalculateDirSize(path string) (int64, error)
}
