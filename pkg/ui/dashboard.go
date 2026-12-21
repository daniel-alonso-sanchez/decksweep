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
	shaderSearch := widget.NewEntry()
	shaderSearch.SetPlaceHolder("🔍 Filtrar juegos o AppID...")
	shaderSearch.OnChanged = d.ShaderTable.ApplyFilter

	shaderActionToolbar := container.NewHBox(
		widget.NewButton("Seleccionar todo", func() { d.ShaderTable.SelectAll(true) }),
		widget.NewButton("✨ Marcar solo huérfanos", func() { d.ShaderTable.SelectOrphansOnly() }),
		widget.NewButton("Deseleccionar", func() { d.ShaderTable.SelectAll(false) }),
		shaderSearch,
	)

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
	compatSearch := widget.NewEntry()
	compatSearch.SetPlaceHolder("🔍 Filtrar juegos o AppID...")
	compatSearch.OnChanged = d.CompatTable.ApplyFilter

	compatActionToolbar := container.NewHBox(
		widget.NewButton("Seleccionar todo", func() { d.CompatTable.SelectAll(true) }),
		widget.NewButton("✨ Marcar solo huérfanos", func() { d.CompatTable.SelectOrphansOnly() }),
		widget.NewButton("Deseleccionar", func() { d.CompatTable.SelectAll(false) }),
		compatSearch,
	)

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
	tabs := container.NewAppTabs(
		container.NewTabItem("⚡ Shader Cache", shaderContent),
		container.NewTabItem("🍷 Compatdata (Prefijos Proton)", compatContent),
	)

	// Full Screen Border Layout
	return container.NewBorder(
		container.NewVBox(topBar, storageSection, widget.NewSeparator()),
		d.StatusLabel,
		nil, nil,
		tabs,
	)
}
