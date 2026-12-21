# DeckSweep Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build DeckSweep, a native, lightweight, zero-dependency desktop application in Go with Fyne to scan, visualize, and permanently clean Steam shader caches and Proton compatdata on Steam Deck (SteamOS), standard Linux, and Windows.

**Architecture:** Clean modular architecture in Go decoupling core domain and I/O logic (`pkg/steam`, `pkg/scanner`, `pkg/steamapi`, `pkg/cleaner`) from the presentation layer (`pkg/ui` using Fyne). Uses goroutines and channels to keep the GUI responsive during heavy disk I/O and HTTP operations. Governed by a 3-layer AI governance framework adapted from the organization standard.

**Tech Stack:** Go 1.22+, Fyne v2, standard library (`os`, `path/filepath`, `net/http`, `sync`, `encoding/json`), Testify (`assert`, `require`).

**Spec:** `docs/superpowers/specs/2026-12-21-decksweep-design.md`

## Global Constraints

- **Language & Runtime:** Go 1.22+. Pure native compilation with no runtime virtual machines (no JVM, no Python) and zero embedded browsers (no Electron, no Chromium).
- **GUI Framework:** Fyne v2 (OpenGL-based canvas rendering, decoupled from business logic).
- **Task & Spec Naming:** All features, specs, and tracing records follow the project prefix `DSW-NNN`.
- **Change Scope Limits:** Max 3 files modified per AI change, max 100 new lines per step, diff-only edits.
- **SteamOS Compatibility:** Read-only rootfs compliant. All app data and caches live strictly in user space (`~/.cache/decksweep/`).
- **Safety Rule:** Deletions are strictly restricted to target paths ending in `<library>/steamapps/shadercache/<appid>` or `<library>/steamapps/compatdata/<appid>`. Path traversal outside these folders must be rejected. Non-Steam shortcuts must never be auto-selected by "Marcar solo huérfanos".

## Review Focus

1. **Path Traversal / Malformed AppIDs:** A malicious or corrupted folder name containing `../` or symlinks must never escape the `steamapps/shadercache` or `compatdata` directory during scan or delete operations.
2. **Missing Internet / API Failure:** When scanning uninstalled games without internet access or when Valve's API rate-limits/fails, the application must gracefully display `"AppID <id> (Desconocido)"` and continue operating without hanging or crashing.
3. **Cross-Library Manifest Aggregation:** Games installed on a MicroSD card while shaders are stored on internal SSD must be correctly tagged as *Instalado* and never flagged as *Huérfano*.
4. **Empty or Locked Files:** Locked files or permission errors during directory size calculation must be handled without panicking or halting the scan of other games.
5. **Accidental Deletion Cross-Tab:** The delete action on the Shader Cache tab must never delete items selected on the Compatdata tab, and vice versa.

---

### Task 1: DSW-001 — Project Scaffolding & AI Governance Setup

**Files:**
- Create: `go.mod`
- Create: `CONSTITUTION.md`
- Create: `guardrails.yaml`
- Create: `system-guardrails.md`
- Create: `AGENTS.md`
- Create: `core/guardrails-base.yaml`
- Create: `core/principles.md`
- Create: `core/process.md`
- Create: `tech-stacks/go-fyne.md`
- Create: `specs/_templates/spec.md`
- Create: `specs/_templates/plan.md`
- Create: `specs/_templates/tareas.md`
- Create: `specs/DSW-001-scaffolding/spec.md`
- Create: `specs/DSW-001-scaffolding/plan.md`
- Create: `specs/DSW-001-scaffolding/tareas.md`
- Create: `tracing/tasks/.gitkeep`
- Create: `tracing/sessions/.gitkeep`
- Test: `test/governance_test.go`

**Interfaces:**
- Produces: Base repository structure, Go module `github.com/daniel-alonso-sanchez/decksweep`, executable guardrails with `DSW` prefix, and spec templates.

- [ ] **Step 1: Initialize Git repo and Go module**
Run: `git init` and `go mod init github.com/daniel-alonso-sanchez/decksweep` in project root.

- [ ] **Step 2: Create governance documentation and guardrails**
Write `CONSTITUTION.md`, `core/principles.md`, `core/process.md`, `core/guardrails-base.yaml`, `guardrails.yaml` (configured with `task_prefix: DSW`), `system-guardrails.md`, `AGENTS.md`, and `tech-stacks/go-fyne.md`.

- [ ] **Step 3: Setup spec templates and tracing directory**
Create `specs/_templates/{spec,plan,tareas}.md` and create `specs/DSW-001-scaffolding/{spec,plan,tareas}.md` tracking Task 1.

- [ ] **Step 4: Write test verifying governance and module validity**
Create `test/governance_test.go` verifying that `guardrails.yaml` contains `task_prefix: DSW` and `go.mod` is parseable.
Run: `go test -v ./test/...`
Expected: PASS

- [ ] **Step 5: Generate closure doc and commit**
Write `tracing/tasks/DSW-001_closure.md`.
Run: `git add . && git commit -m "chore(governance): setup project scaffolding and AI governance rules"`

---

### Task 2: DSW-002 — Steam Library Discovery & VDF Parsing

**Files:**
- Create: `pkg/steam/types.go`
- Create: `pkg/steam/vdf.go`
- Create: `pkg/steam/discovery.go`
- Create: `specs/DSW-002-steam-discovery/spec.md`
- Create: `specs/DSW-002-steam-discovery/plan.md`
- Create: `specs/DSW-002-steam-discovery/tareas.md`
- Test: `pkg/steam/vdf_test.go`
- Test: `pkg/steam/discovery_test.go`

**Interfaces:**
- Produces:
  ```go
  type LibraryFolder struct {
      Path string
      Label string
      TotalBytes uint64
      FreeBytes uint64
  }
  type InstalledApp struct {
      AppID string
      Name string
      LibraryPath string
      InstallDir string
      SizeOnDisk uint64
  }
  type InstalledAppRegistry struct {
      Apps map[string]InstalledApp
  }
  func ParseLibraryFoldersVDF(content string) ([]string, error)
  func ParseAppManifest(content string) (InstalledApp, error)
  func DiscoverSteamLibraries(customPaths []string) ([]LibraryFolder, error)
  func BuildGlobalAppRegistry(libraries []LibraryFolder) (*InstalledAppRegistry, error)
  ```

- [ ] **Step 1: Write failing tests for VDF parsing**
In `pkg/steam/vdf_test.go`, test `ParseLibraryFoldersVDF` with standard Steam `libraryfolders.vdf` format and `ParseAppManifest` with `appmanifest_1091500.acf`.
Run: `go test -v ./pkg/steam/...`
Expected: FAIL (functions not implemented)

- [ ] **Step 2: Implement VDF and ACF parsing**
In `pkg/steam/vdf.go`, implement a lightweight parser for Valve KeyValues VDF format extracting library paths and `appmanifest` `"appid"`, `"name"`, `"installdir"`, and `"SizeOnDisk"`.

- [ ] **Step 3: Write failing tests for Steam library discovery**
In `pkg/steam/discovery_test.go`, test finding libraries on mock filesystem structures (simulating `~/.local/share/Steam/steamapps/libraryfolders.vdf` and SD card paths). Include test proving that `BuildGlobalAppRegistry` collects games across all folders.
Run: `go test -v ./pkg/steam/...`
Expected: FAIL

- [ ] **Step 4: Implement library discovery and global registry**
In `pkg/steam/discovery.go`, implement `DiscoverSteamLibraries` detecting native Linux, Flatpak, SD cards, Windows paths, and appending `customPaths`. Implement `BuildGlobalAppRegistry` scanning all manifests.

- [ ] **Step 5: Verify tests pass**
Run: `go test -v -race ./pkg/steam/...`
Expected: PASS

- [ ] **Step 6: Generate closure doc and commit**
Write `tracing/tasks/DSW-002_closure.md`.
Run: `git add pkg/steam specs/DSW-002* tracing/tasks/DSW-002* && git commit -m "feat(steam): implement library discovery and VDF parsing"`

---

### Task 3: DSW-003 — Storage Scanner & Orphan Classification

**Files:**
- Create: `pkg/scanner/types.go`
- Create: `pkg/scanner/scanner.go`
- Create: `specs/DSW-003-storage-scanner/spec.md`
- Create: `specs/DSW-003-storage-scanner/plan.md`
- Create: `specs/DSW-003-storage-scanner/tareas.md`
- Test: `pkg/scanner/scanner_test.go`

**Interfaces:**
- Consumes: `pkg/steam.LibraryFolder`, `pkg/steam.InstalledAppRegistry`
- Produces:
  ```go
  type StorageCategory string // "shadercache" | "compatdata"
  type ItemStatus string       // "installed" | "orphan" | "non-steam"

  type GameStorageItem struct {
      AppID       string
      Name        string
      Category    StorageCategory
      Path        string
      SizeBytes   int64
      Status      ItemStatus
      IsSelected  bool
  }
  type ScanResult struct {
      LibraryPath     string
      TotalShadersBytes int64
      TotalCompatBytes  int64
      ShaderItems     []GameStorageItem
      CompatItems     []GameStorageItem
  }
  type Scanner interface {
      ScanLibrary(lib steam.LibraryFolder, registry *steam.InstalledAppRegistry) (*ScanResult, error)
      CalculateDirSize(path string) (int64, error)
  }
  ```

- [ ] **Step 1: Write failing tests for scanner and directory size calculation**
In `pkg/scanner/scanner_test.go`, test scanning a temporary mock filesystem with dummy `shadercache/<appid>` and `compatdata/<appid>` folders. Test that:
  - An AppID present in `registry` is marked `ItemStatusInstalled`.
  - An AppID absent from `registry` is marked `ItemStatusOrphan`.
  - An AppID > 2,147,483,647 (synthetic ID) is marked `ItemStatusNonSteam`.
Run: `go test -v ./pkg/scanner/...`
Expected: FAIL

- [ ] **Step 2: Implement concurrent directory size calculator**
In `pkg/scanner/scanner.go`, implement `CalculateDirSize(path string) (int64, error)` using `filepath.WalkDir`, skipping unreadable symlinks safely.

- [ ] **Step 3: Implement `ScanLibrary`**
In `pkg/scanner/scanner.go`, scan `<library>/steamapps/shadercache` and `<library>/steamapps/compatdata`. For each subfolder:
  - Calculate size.
  - Determine status against `InstalledAppRegistry`.
  - Populate `ShaderItems` and `CompatItems`.

- [ ] **Step 4: Verify tests pass**
Run: `go test -v -race ./pkg/scanner/...`
Expected: PASS

- [ ] **Step 5: Generate closure doc and commit**
Write `tracing/tasks/DSW-003_closure.md`.
Run: `git add pkg/scanner specs/DSW-003* tracing/tasks/DSW-003* && git commit -m "feat(scanner): implement storage scanner and orphan detection"`

---

### Task 4: DSW-004 — Steam Remote API Client & Local Title Cache

**Files:**
- Create: `pkg/steamapi/cache.go`
- Create: `pkg/steamapi/client.go`
- Create: `specs/DSW-004-steam-api/spec.md`
- Create: `specs/DSW-004-steam-api/plan.md`
- Create: `specs/DSW-004-steam-api/tareas.md`
- Test: `pkg/steamapi/client_test.go`
- Test: `pkg/steamapi/cache_test.go`

**Interfaces:**
- Produces:
  ```go
  type TitleCache interface {
      Get(appID string) (string, bool)
      Set(appID string, name string) error
      Save() error
  }
  type SteamAPIClient struct {
      HTTPClient *http.Client
      Cache      TitleCache
      BaseURL    string
  }
  func NewSteamAPIClient(cachePath string) (*SteamAPIClient, error)
  func (c *SteamAPIClient) ResolveAppTitle(ctx context.Context, appID string) (string, error)
  func (c *SteamAPIClient) BatchResolve(ctx context.Context, appIDs []string) map[string]string
  ```

- [ ] **Step 1: Write failing tests for JSON local cache**
In `pkg/steamapi/cache_test.go`, test creating, writing, reloading, and reading `appnames.json` from a temporary directory.
Run: `go test -v ./pkg/steamapi/...`
Expected: FAIL

- [ ] **Step 2: Implement `TitleCache`**
In `pkg/steamapi/cache.go`, implement JSON file-backed cache stored in `~/.cache/decksweep/appnames.json` (or Windows `%LOCALAPPDATA%`). Include thread-safe `sync.RWMutex`.

- [ ] **Step 3: Write failing tests for `SteamAPIClient` using `httptest.Server`**
In `pkg/steamapi/client_test.go`, mock Valve API responses for `appdetails` (success response, game not found response, and server 500 error). Test that cache is checked first and fallback returns `"AppID <id>"`.
Run: `go test -v ./pkg/steamapi/...`
Expected: FAIL

- [ ] **Step 4: Implement `SteamAPIClient.ResolveAppTitle`**
In `pkg/steamapi/client.go`, implement HTTP GET to `https://store.steampowered.com/api/appdetails?appids=<id>`. Parse JSON response `[appID].data.name`. On network error, return friendly fallback without failing.

- [ ] **Step 5: Verify tests pass**
Run: `go test -v -race ./pkg/steamapi/...`
Expected: PASS

- [ ] **Step 6: Generate closure doc and commit**
Write `tracing/tasks/DSW-004_closure.md`.
Run: `git add pkg/steamapi specs/DSW-004* tracing/tasks/DSW-004* && git commit -m "feat(api): implement Steam public API client with local JSON cache"`

---

### Task 5: DSW-005 — Deletion Engine & Space Reclaim

**Files:**
- Create: `pkg/cleaner/cleaner.go`
- Create: `specs/DSW-005-deletion-engine/spec.md`
- Create: `specs/DSW-005-deletion-engine/plan.md`
- Create: `specs/DSW-005-deletion-engine/tareas.md`
- Test: `pkg/cleaner/cleaner_test.go`

**Interfaces:**
- Consumes: `pkg/scanner.GameStorageItem`
- Produces:
  ```go
  type DeletionReport struct {
      DeletedItems []scanner.GameStorageItem
      FailedItems  map[string]error
      ReclaimedBytes int64
  }
  type Cleaner interface {
      ValidateItemPath(item scanner.GameStorageItem) error
      DeleteItems(items []scanner.GameStorageItem) (*DeletionReport, error)
  }
  ```

- [ ] **Step 1: Write failing tests for path validation and deletion**
In `pkg/cleaner/cleaner_test.go`, test that:
  - Valid paths within `shadercache/<id>` and `compatdata/<id>` pass validation.
  - Paths attempting traversal (e.g. `../..` or root `/`) return strict validation errors.
  - Deleting mock files removes directory and reports exact reclaimed bytes.
Run: `go test -v ./pkg/cleaner/...`
Expected: FAIL

- [ ] **Step 2: Implement path safety validation**
In `pkg/cleaner/cleaner.go`, implement `ValidateItemPath` using `filepath.Clean` and verifying that the directory boundary strictly matches `<library>/steamapps/{shadercache,compatdata}/<id>`.

- [ ] **Step 3: Implement `DeleteItems`**
In `pkg/cleaner/cleaner.go`, iterate items, execute `os.RemoveAll`, accumulate deleted items and reclaimed bytes, and collect errors without stopping the batch.

- [ ] **Step 4: Verify tests pass**
Run: `go test -v -race ./pkg/cleaner/...`
Expected: PASS

- [ ] **Step 5: Generate closure doc and commit**
Write `tracing/tasks/DSW-005_closure.md`.
Run: `git add pkg/cleaner specs/DSW-005* tracing/tasks/DSW-005* && git commit -m "feat(cleaner): implement safe permanent deletion engine"`

---

### Task 6: DSW-006 — Fyne GUI: Storage Bar & Navigation Tabs

**Files:**
- Create: `pkg/ui/theme.go`
- Create: `pkg/ui/storage_bar.go`
- Create: `pkg/ui/tabs.go`
- Create: `specs/DSW-006-gui-storage-tabs/spec.md`
- Create: `specs/DSW-006-gui-storage-tabs/plan.md`
- Create: `specs/DSW-006-gui-storage-tabs/tareas.md`
- Test: `pkg/ui/storage_bar_test.go`

**Interfaces:**
- Produces:
  ```go
  func NewSteamDeckTheme() fyne.Theme
  type StorageBarWidget struct {
      widget.BaseWidget
      TotalBytes    int64
      GamesBytes    int64
      ShadersBytes  int64
      CompatBytes   int64
      FreeBytes     int64
  }
  func NewStorageBarWidget() *StorageBarWidget
  func (s *StorageBarWidget) UpdateUsage(total, games, shaders, compat, free int64)
  ```

- [ ] **Step 1: Write failing test for `StorageBarWidget` proportions**
In `pkg/ui/storage_bar_test.go`, test that segment percentage calculations sum correctly to 100% and clamp properly on edge cases (0 bytes or full disk).
Run: `go test -v ./pkg/ui/...`
Expected: FAIL

- [ ] **Step 2: Implement Steam Deck dark theme**
In `pkg/ui/theme.go`, implement `fyne.Theme` with `#1a1b26` background, Steam Deck blue accents (`#7aa2f7`), red/pink shader accents (`#f7768e`), and purple compatdata accents (`#bb9af7`).

- [ ] **Step 3: Implement custom `StorageBarWidget`**
In `pkg/ui/storage_bar.go`, implement a custom Fyne canvas renderer drawing colored segments with rounded corners and legend indicators.

- [ ] **Step 4: Implement tab containers**
In `pkg/ui/tabs.go`, create container with two distinct tabs (`⚡ Shader Cache` and `🍷 Compatdata`), each having its own isolated layout and event channels.

- [ ] **Step 5: Verify tests pass**
Run: `go test -v ./pkg/ui/...`
Expected: PASS

- [ ] **Step 6: Generate closure doc and commit**
Write `tracing/tasks/DSW-006_closure.md`.
Run: `git add pkg/ui specs/DSW-006* tracing/tasks/DSW-006* && git commit -m "feat(ui): implement Steam Deck dark theme and custom storage bar"`

---

### Task 7: DSW-007 — Fyne GUI: Game Table, Filtering & Deletion Modal

**Files:**
- Create: `pkg/ui/game_table.go`
- Create: `pkg/ui/modal.go`
- Create: `pkg/ui/dashboard.go`
- Create: `specs/DSW-007-gui-dashboard-modals/spec.md`
- Create: `specs/DSW-007-gui-dashboard-modals/plan.md`
- Create: `specs/DSW-007-gui-dashboard-modals/tareas.md`
- Test: `pkg/ui/game_table_test.go`

**Interfaces:**
- Consumes: `pkg/scanner.ScanResult`, `pkg/cleaner.Cleaner`, `pkg/steamapi.SteamAPIClient`
- Produces:
  ```go
  type DashboardView struct {
      Window fyne.Window
      // Controls & State
  }
  func NewDashboardView(w fyne.Window, cleaner cleaner.Cleaner, api *steamapi.SteamAPIClient) *DashboardView
  func (d *DashboardView) LoadScanResult(res *scanner.ScanResult)
  func (d *DashboardView) ShowConfirmDeleteDialog(tab scanner.StorageCategory, items []scanner.GameStorageItem, onConfirm func())
  ```

- [ ] **Step 1: Write test for table filtering logic**
In `pkg/ui/game_table_test.go`, test filter functions: filtering items by search term (case-insensitive name or AppID match) and "Marcar solo huérfanos" (marking only `ItemStatusOrphan`, ignoring `ItemStatusInstalled` and `ItemStatusNonSteam`).
Run: `go test -v ./pkg/ui/...`
Expected: FAIL

- [ ] **Step 2: Implement `GameTable` component**
In `pkg/ui/game_table.go`, implement scrollable list/table in Fyne displaying: Checkbox, Name with `[Huérfano]` badge, AppID, Status label, and Size.

- [ ] **Step 3: Implement confirmation modal with safety warning**
In `pkg/ui/modal.go`, create modal dialog displaying count of items to delete, total GB to reclaim, warning for compatdata (mentioning local saves), and Cancel/Confirm buttons.

- [ ] **Step 4: Assemble complete Dashboard view**
In `pkg/ui/dashboard.go`, connect the Library dropdown, Storage Bar, Tabs, Game Tables, Filter buttons ("Seleccionar todo", "Marcar solo huérfanos", "Deseleccionar"), Search entry, and Delete action button.

- [ ] **Step 5: Verify tests pass**
Run: `go test -v ./pkg/ui/...`
Expected: PASS

- [ ] **Step 6: Generate closure doc and commit**
Write `tracing/tasks/DSW-007_closure.md`.
Run: `git add pkg/ui specs/DSW-007* tracing/tasks/DSW-007* && git commit -m "feat(ui): implement game table, orphan filtering, and deletion confirmation modal"`

---

### Task 8: DSW-008 — End-to-End Integration, Desktop Entry & Multiplatform Build

**Files:**
- Create: `cmd/decksweep/main.go`
- Create: `scripts/build.sh`
- Create: `assets/decksweep.desktop`
- Create: `assets/icon.png`
- Create: `specs/DSW-008-e2e-packaging/spec.md`
- Create: `specs/DSW-008-e2e-packaging/plan.md`
- Create: `specs/DSW-008-e2e-packaging/tareas.md`
- Create: `README.md`
- Test: `test/integration_test.go`

**Interfaces:**
- Produces: Executable `decksweep` (Linux binary) and `decksweep.exe` (Windows binary), desktop launcher for SteamOS Desktop Mode.

- [ ] **Step 1: Write E2E integration test**
In `test/integration_test.go`, write test constructing an entire mock Steam environment (with 2 libraries, manifests, shader folders, and compatdata folders), running discovery, scanning, orphan resolution, and deletion. Verify that disk space is reclaimed and manifests remain untouched.
Run: `go test -v ./test/...`
Expected: FAIL

- [ ] **Step 2: Implement `cmd/decksweep/main.go`**
Wire together library discovery, scanner, Steam API client, cleaner, and Fyne dashboard window. Handle graceful shutdown on window close.

- [ ] **Step 3: Run integration test and verify success**
Run: `go test -v -race ./test/...`
Expected: PASS

- [ ] **Step 4: Create desktop entry and build script**
Create `assets/decksweep.desktop` (pointing to `Exec=decksweep` with `Categories=Utility;Game;`) and `scripts/build.sh` with targets for Linux (native Steam Deck binary) and Windows (`GOOS=windows go build`).

- [ ] **Step 5: Document project in `README.md`**
Document installation, usage, Steam Deck instructions, and architecture.

- [ ] **Step 6: Generate closure doc and commit**
Write `tracing/tasks/DSW-008_closure.md`.
Run: `git add cmd/ scripts/ assets/ test/ README.md specs/DSW-008* tracing/tasks/DSW-008* && git commit -m "feat(app): complete e2e integration, packaging scripts, and project documentation"`
