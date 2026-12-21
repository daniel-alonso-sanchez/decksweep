# Cierre de Tarea DSW-007 — Dashboard, Tabla de Juegos y Modal

- **ID de Tarea:** DSW-007
- **Fecha:** 2026-12-21
- **Estado:** Hecha

## Resumen del Trabajo
- `FilterItems`: filtrado insensible a mayúsculas por nombre o AppID.
- `SelectOnlyOrphans`: selector seguro que excluye juegos instalados y no-Steam.
- `GameTable`: lista interactiva de Fyne con checkboxes, formato en bytes legible y badges de estado.
- `ShowConfirmDeleteDialog`: modal nativo con advertencia crítica en caso de manipulación de `compatdata`.
- `DashboardView`: vista unificada que orquesta selector de librerías, barra gráfica, tablas y borrado asíncrono.
- Pruebas unitarias completas pasando con éxito.

## Evidencia de Tests
```
=== RUN   TestFilterAndSelectionLogic
--- PASS: TestFilterAndSelectionLogic (0.00s)
=== RUN   TestStorageBarProportions
--- PASS: TestStorageBarProportions (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/ui	0.008s
```
