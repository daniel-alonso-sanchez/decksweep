# Plan DSW-011 — Navegación de Lista por Teclado y Gamepad

## Resumen
Extender `GameTable` con control de foco y selección mediante teclado/gamepad, e integrar el manejador global de eventos en `DashboardView`.

## Ficheros afectados
- `pkg/ui/game_table.go`
- `pkg/ui/game_table_test.go`
- `pkg/ui/dashboard.go`
- `pkg/ui/dashboard_test.go`

## Pasos (Checklist TDD)
- [ ] TDD: Pruebas unitarias de navegación y selección de foco en `GameTable` (RED).
- [ ] Implementación de `FocusedIndex`, `FocusNext`, `FocusPrevious`, `ToggleFocusedSelection` y `ResetFocus` en `GameTable` (GREEN).
- [ ] TDD: Pruebas unitarias de enrutamiento de teclas en `DashboardView` (RED).
- [ ] Implementación de `ActiveTable` y `HandleKeyEvent` en `DashboardView` (GREEN).
- [ ] Verificación completa con `go test -race -v ./...`.
- [ ] Generar documento de cierre `tracing/tasks/DSW-011_closure.md`.
