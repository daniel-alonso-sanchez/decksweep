package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
)

// ShowConfirmDeleteDialog presents a confirmation modal before permanent deletion.
func ShowConfirmDeleteDialog(
	w fyne.Window,
	category scanner.StorageCategory,
	items []scanner.GameStorageItem,
	onConfirm func(),
) {
	var totalBytes int64
	for _, it := range items {
		totalBytes += it.SizeBytes
	}

	title := "Confirmar Eliminación de Shaders"
	warningText := "Esta acción es definitiva y liberará el espacio de almacenamiento seleccionado."

	if category == scanner.CategoryCompatData {
		title = "⚠️ Confirmar Eliminación de Compatdata (Prefijos)"
		warningText = "ATENCIÓN: Algunos juegos antiguos o indies sin Steam Cloud almacenan sus partidas guardadas locales dentro de compatdata. Si eliminas el prefijo de un juego sin guardado en la nube, podrías perder tu progreso."
	}

	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Vas a eliminar %d carpeta(s) seleccionada(s).", len(items))),
		widget.NewLabel(fmt.Sprintf("Espacio total a liberar: %s", FormatBytes(totalBytes))),
		widget.NewSeparator(),
		widget.NewLabel(warningText),
	)

	dlg := dialog.NewCustomConfirm(
		title,
		"Eliminar definitivamente",
		"Cancelar",
		content,
		func(confirmed bool) {
			if confirmed && onConfirm != nil {
				onConfirm()
			}
		},
		w,
	)

	dlg.Resize(fyne.NewSize(450, 220))
	dlg.Show()
}
