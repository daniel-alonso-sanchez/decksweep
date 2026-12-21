# Plan DSW-007 — Dashboard, Tabla de Juegos y Modal

## Resumen
Implementación de componentes de interacción de usuario en `pkg/ui` (GameTable, Modal de confirmación y DashboardView).

## Ficheros afectados
- `pkg/ui/game_table.go`
- `pkg/ui/modal.go`
- `pkg/ui/dashboard.go`
- `pkg/ui/game_table_test.go`

## Pasos (Checklist TDD)
- [x] Test de lógica de filtrado y selección de huérfanos (RED).
- [x] Implementación `GameTable` (GREEN).
- [x] Implementación de diálogo modal `ShowConfirmDeleteDialog`.
- [x] Implementación y orquestación `DashboardView`.
- [x] Verificación completa con `go test -v ./pkg/ui/...`.
- [x] Generar documento de cierre `tracing/tasks/DSW-007_closure.md`.
