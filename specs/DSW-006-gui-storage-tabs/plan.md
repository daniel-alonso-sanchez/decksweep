# Plan DSW-006 — Barra de Disco y Pestañas UI

## Resumen
Implementación de componentes base de Fyne en `pkg/ui` (tema personalizado, StorageBarWidget y pestañas independientes).

## Ficheros afectados
- `pkg/ui/theme.go`
- `pkg/ui/storage_bar.go`
- `pkg/ui/tabs.go`
- `pkg/ui/storage_bar_test.go`

## Pasos (Checklist TDD)
- [x] Test de cálculo de proporciones de barra de almacenamiento (RED).
- [x] Implementación `SteamDeckTheme` y `StorageBarWidget` (GREEN).
- [x] Implementación de contenedor de pestañas `tabs.go`.
- [x] Verificación completa con `go test -v ./pkg/ui/...`.
- [x] Generar documento de cierre `tracing/tasks/DSW-006_closure.md`.
