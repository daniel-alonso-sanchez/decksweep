# Cierre de Tarea DSW-011 — Navegación de Lista por Teclado y Gamepad

- **ID de Tarea:** DSW-011
- **Fecha:** 2026-12-21
- **Estado:** Hecha

## Resumen del Trabajo
- `GameTable.FocusedIndex`: control del índice enfocado con soporte de navegación vertical (`FocusNext`, `FocusPrevious`).
- `GameTable.ToggleFocusedSelection`: conmutación del estado de selección (`IsSelected`) de la fila activa, sincronizando con el slice original y disparando recálculo en la UI.
- `GameTable.ResetFocus`: reseteo automático de límites al cambiar la lista de elementos o aplicar filtros (`ApplyFilter`, `SetItems`).
- `DashboardView.ActiveTable`: resolución de la tabla activa según la pestaña seleccionada (`Shader Cache` o `Compatdata`).
- `DashboardView.HandleKeyEvent`: captura centralizada de eventos de teclado (`KeyUp`, `KeyDown`, `KeyReturn`, `KeySpace`) mapeados al D-pad / stick analógico y botón A de la Steam Deck, ignorando eventos si el usuario escribe en una caja de texto (`widget.Entry`).
- Conexión con `d.Window.Canvas().SetOnTypedKey` en `BuildUI()`.
- Pruebas unitarias completas pasando con éxito y con detector de carreras (`go test -race`).

## Evidencia de Tests
```
=== RUN   TestDashboardView_ActiveTable
--- PASS: TestDashboardView_ActiveTable (0.10s)
=== RUN   TestDashboardView_HandleKeyEvent
--- PASS: TestDashboardView_HandleKeyEvent (0.16s)
=== RUN   TestDashboardView_HandleKeyEvent_IgnoresWhenEntryFocused
--- PASS: TestDashboardView_HandleKeyEvent_IgnoresWhenEntryFocused (0.12s)
=== RUN   TestGameTable_FocusNavigation
--- PASS: TestGameTable_FocusNavigation (0.10s)
=== RUN   TestGameTable_ToggleFocusedSelection
--- PASS: TestGameTable_ToggleFocusedSelection (0.11s)
=== RUN   TestGameTable_FocusBoundaries_EmptyList
--- PASS: TestGameTable_FocusBoundaries_EmptyList (0.11s)
=== RUN   TestGameTable_FocusResetOnFilter
--- PASS: TestGameTable_FocusResetOnFilter (0.11s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/ui	2.628s
```
