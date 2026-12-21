package ui

import (
	"context"
	"fmt"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/cleaner"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/steam"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/steamapi"
)

// DashboardView coordinates the primary user interface.
type DashboardView struct {
	Window       fyne.Window
	Cleaner      cleaner.Cleaner
	APIClient    *steamapi.SteamAPIClient
	StorageBar   *StorageBarWidget
	StorageLabel *widget.Label
	Libraries    []steam.LibraryFolder
	CurrentLib   steam.LibraryFolder
	Registry     *steam.InstalledAppRegistry

	ShaderTable *GameTable
	CompatTable *GameTable

	ShaderSummaryLabel *widget.Label
	CompatSummaryLabel *widget.Label

	ShaderDeleteBtn *widget.Button
	CompatDeleteBtn *widget.Button

	StatusLabel *widget.Label
	Tabs        *container.AppTabs
}

// NewDashboardView builds the main Dashboard view.
func NewDashboardView(
	w fyne.Window,
	c cleaner.Cleaner,
	api *steamapi.SteamAPIClient,
) *DashboardView {
	dv := &DashboardView{
		Window:       w,
		Cleaner:      c,
		APIClient:    api,
		StorageBar:   NewStorageBarWidget(),
		StorageLabel: widget.NewLabel("Almacenamiento: Calculando..."),
		StatusLabel:  widget.NewLabel("Listo"),
	}

	dv.ShaderSummaryLabel = widget.NewLabel("0 seleccionados (0 MB a liberar)")
	dv.CompatSummaryLabel = widget.NewLabel("0 seleccionados (0 MB a liberar)")

	dv.ShaderTable = NewGameTable(dv.updateShaderSummary)
	dv.CompatTable = NewGameTable(dv.updateCompatSummary)

	dv.ShaderDeleteBtn = widget.NewButton("🗑️ Eliminar Shaders Seleccionados", func() {
		dv.handleDelete(scanner.CategoryShaderCache, dv.ShaderTable)
	})
	dv.CompatDeleteBtn = widget.NewButton("🗑️ Eliminar Compatdata Seleccionados", func() {
		dv.handleDelete(scanner.CategoryCompatData, dv.CompatTable)
	})

	return dv
}

func (d *DashboardView) updateShaderSummary() {
	selected := d.ShaderTable.GetSelectedItems()
	var total int64
	for _, it := range selected {
		total += it.SizeBytes
	}
	d.ShaderSummaryLabel.SetText(fmt.Sprintf("%d seleccionados (%s a liberar)", len(selected), FormatBytes(total)))
	d.ShaderDeleteBtn.Enable()
	if len(selected) == 0 {
		d.ShaderDeleteBtn.Disable()
	}
}

func (d *DashboardView) updateCompatSummary() {
	selected := d.CompatTable.GetSelectedItems()
	var total int64
	for _, it := range selected {
		total += it.SizeBytes
	}
	d.CompatSummaryLabel.SetText(fmt.Sprintf("%d seleccionados (%s a liberar)", len(selected), FormatBytes(total)))
	d.CompatDeleteBtn.Enable()
	if len(selected) == 0 {
		d.CompatDeleteBtn.Disable()
	}
}

func (d *DashboardView) handleDelete(category scanner.StorageCategory, table *GameTable) {
	selected := table.GetSelectedItems()
	if len(selected) == 0 {
		return
	}

	ShowConfirmDeleteDialog(d.Window, category, selected, func() {
		slog.Info("User confirmed deletion action", "category", category, "count", len(selected))
		d.StatusLabel.SetText("Eliminando archivos...")
		go func() {
			report, err := d.Cleaner.DeleteItems(selected)
			if err != nil {
				slog.Error("Cleaner DeleteItems returned error", "error", err)
				dialog.ShowError(err, d.Window)
				return
			}
			msg := fmt.Sprintf("¡Éxito! Se liberaron %s en %d carpeta(s).",
				FormatBytes(report.ReclaimedBytes), len(report.DeletedItems))
			if len(report.FailedItems) > 0 {
				msg += fmt.Sprintf(" (Fallaron %d carpetas)", len(report.FailedItems))
			}
			dialog.ShowInformation("Limpieza Completada", msg, d.Window)
			d.RescanCurrentLibrary()
		}()
	})
}

// RescanCurrentLibrary re-scans storage for current library.
func (d *DashboardView) RescanCurrentLibrary() {
	if d.CurrentLib.Path == "" {
		return
	}

	slog.Info("Triggering rescan for current library", "path", d.CurrentLib.Path)
	d.StatusLabel.SetText("Escaneando biblioteca...")
	go func() {
		s := scanner.NewDefaultScanner()
		res, err := s.ScanLibrary(d.CurrentLib, d.Registry)
		if err != nil {
			slog.Error("ScanLibrary failed during UI rescan", "path", d.CurrentLib.Path, "error", err)
			dialog.ShowError(err, d.Window)
			return
		}

		// Update UI on main thread
		d.ShaderTable.SetItems(res.ShaderItems)
		d.CompatTable.SetItems(res.CompatItems)

		d.StorageBar.UpdateUsage(
			int64(d.CurrentLib.TotalBytes),
			int64(d.CurrentLib.TotalBytes)-int64(d.CurrentLib.FreeBytes),
			res.TotalShadersBytes,
			res.TotalCompatBytes,
			int64(d.CurrentLib.FreeBytes),
		)
		d.StorageLabel.SetText(fmt.Sprintf("Shaders: %s | Compatdata: %s",
			FormatBytes(res.TotalShadersBytes), FormatBytes(res.TotalCompatBytes)))

		d.updateShaderSummary()
		d.updateCompatSummary()
		d.StatusLabel.SetText("Escaneo completado")
		slog.Info("UI rescan completed successfully", "path", d.CurrentLib.Path)

		// Asynchronously resolve orphan names via Steam API
		d.resolveOrphanNames(res.ShaderItems, d.ShaderTable)
		d.resolveOrphanNames(res.CompatItems, d.CompatTable)
	}()
}

func (d *DashboardView) resolveOrphanNames(items []scanner.GameStorageItem, table *GameTable) {
	if d.APIClient == nil {
		return
	}

	var orphanIDs []string
	for _, it := range items {
		if it.Status == scanner.ItemStatusOrphan {
			orphanIDs = append(orphanIDs, it.AppID)
		}
	}

	if len(orphanIDs) == 0 {
		return
	}

	go func() {
		resolved := d.APIClient.BatchResolve(context.Background(), orphanIDs)
		updated := false
		for i := range table.Items {
			if title, ok := resolved[table.Items[i].AppID]; ok && title != "" {
				table.Items[i].Name = title
				updated = true
			}
		}
		for i := range table.FilteredItems {
			if title, ok := resolved[table.FilteredItems[i].AppID]; ok && title != "" {
				table.FilteredItems[i].Name = title
				updated = true
			}
		}
		if updated {
			table.List.Refresh()
		}
	}()
}

// NewActionToolbar creates a toolbar with selection buttons on the left and an expanding search entry.
func NewActionToolbar(table *GameTable) (fyne.CanvasObject, *widget.Entry) {
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("🔍 Filtrar juegos o AppID...")
	searchEntry.OnChanged = table.ApplyFilter

	buttons := container.NewHBox(
		widget.NewButton("Seleccionar todo", func() { table.SelectAll(true) }),
		widget.NewButton("✨ Marcar solo huérfanos", func() { table.SelectOrphansOnly() }),
		widget.NewButton("Deseleccionar", func() { table.SelectAll(false) }),
	)

	toolbar := container.NewBorder(
		nil, nil,
		buttons, nil,
		searchEntry,
	)

	return toolbar, searchEntry
}

// BuildUI constructs the main Fyne CanvasObject layout.
func (d *DashboardView) BuildUI() fyne.CanvasObject {
	// Top Header: Library selector
	libOptions := make([]string, len(d.Libraries))
	for i, l := range d.Libraries {
		libOptions[i] = fmt.Sprintf("%s (%s)", l.Label, l.Path)
	}

	libSelect := widget.NewSelect(libOptions, func(s string) {
		for _, l := range d.Libraries {
			if fmt.Sprintf("%s (%s)", l.Label, l.Path) == s {
				d.CurrentLib = l
				d.RescanCurrentLibrary()
				break
			}
		}
	})
	if len(libOptions) > 0 {
		libSelect.SetSelectedIndex(0)
	}

	browseBtn := widget.NewButton("📂 Añadir ruta...", func() {
		dialog.ShowFolderOpen(func(lu fyne.ListableURI, err error) {
			if err == nil && lu != nil {
				total, free, _ := steam.GetDiskUsage(lu.Path())
				newLib := steam.LibraryFolder{
					Path:       lu.Path(),
					Label:      "Manual",
					TotalBytes: total,
					FreeBytes:  free,
				}
				d.Libraries = append(d.Libraries, newLib)
				d.CurrentLib = newLib
				if reg, err := steam.BuildGlobalAppRegistry(d.Libraries); err == nil {
					d.Registry = reg
				}
				d.RescanCurrentLibrary()
			}
		}, d.Window)
	})

	rescanBtn := widget.NewButton("🔄 Re-escanear", func() {
		d.RescanCurrentLibrary()
	})

	topBar := container.NewBorder(nil, nil, widget.NewLabel("Biblioteca:"), container.NewHBox(browseBtn, rescanBtn), libSelect)

	// Storage Bar Section
	storageSection := container.NewVBox(
		d.StorageLabel,
		d.StorageBar,
	)

	// Build Tab 1: Shader Cache
	shaderActionToolbar, _ := NewActionToolbar(d.ShaderTable)

	shaderBottomBar := container.NewBorder(
		nil, nil,
		d.ShaderSummaryLabel,
		d.ShaderDeleteBtn,
	)

	shaderContent := container.NewBorder(
		shaderActionToolbar,
		shaderBottomBar,
		nil, nil,
		d.ShaderTable.Container,
	)

	// Build Tab 2: Compatdata
	compatActionToolbar, _ := NewActionToolbar(d.CompatTable)

	compatWarningBanner := widget.NewLabel("⚠️ Aviso: Los prefijos de compatdata pueden contener partidas guardadas si el juego no usa Steam Cloud.")
	compatWarningBanner.Importance = widget.WarningImportance

	compatTop := container.NewVBox(
		compatWarningBanner,
		compatActionToolbar,
	)

	compatBottomBar := container.NewBorder(
		nil, nil,
		d.CompatSummaryLabel,
		d.CompatDeleteBtn,
	)

	compatContent := container.NewBorder(
		compatTop,
		compatBottomBar,
		nil, nil,
		d.CompatTable.Container,
	)

	// Tabs
	d.Tabs = container.NewAppTabs(
		container.NewTabItem("⚡ Shader Cache", shaderContent),
		container.NewTabItem("🍷 Compatdata (Prefijos Proton)", compatContent),
	)

	if d.Window != nil && d.Window.Canvas() != nil {
		d.Window.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
			d.HandleKeyEvent(ev)
		})
	}

	// Full Screen Border Layout
	return container.NewBorder(
		container.NewVBox(topBar, storageSection, widget.NewSeparator()),
		d.StatusLabel,
		nil, nil,
		d.Tabs,
	)
}

// ActiveTable returns the GameTable corresponding to the currently active tab.
func (d *DashboardView) ActiveTable() *GameTable {
	if d.Tabs != nil && d.Tabs.SelectedIndex() == 1 {
		return d.CompatTable
	}
	return d.ShaderTable
}

// HandleKeyEvent handles global key events for gamepad and keyboard list navigation.
func (d *DashboardView) HandleKeyEvent(ev *fyne.KeyEvent) bool {
	if ev == nil {
		return false
	}

	if d.Window != nil && d.Window.Canvas() != nil {
		// Ignore keys if an overlay or modal dialog is currently displayed
		if d.Window.Canvas().Overlays() != nil && d.Window.Canvas().Overlays().Top() != nil {
			return false
		}
		// Do not intercept if a text entry widget currently has canvas focus
		if _, isEntry := d.Window.Canvas().Focused().(*widget.Entry); isEntry {
			return false
		}
	}

	table := d.ActiveTable()
	if table == nil {
		return false
	}

	switch ev.Name {
	case fyne.KeyDown:
		table.FocusNext()
		return true
	case fyne.KeyUp:
		table.FocusPrevious()
		return true
	case fyne.KeyReturn, fyne.KeySpace:
		table.ToggleFocusedSelection()
		return true
	default:
		return false
	}
}
