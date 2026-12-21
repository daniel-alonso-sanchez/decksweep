# Plan DSW-005 — Motor de Borrado Seguro

## Resumen
Implementación del paquete `pkg/cleaner` con validación de seguridad de ruta y borrado físico permanente.

## Ficheros afectados
- `pkg/cleaner/cleaner.go`
- `pkg/cleaner/cleaner_test.go`

## Pasos (Checklist TDD)
- [x] Test de validación de seguridad y borrado (RED).
- [x] Implementación `ValidateItemPath` y `DeleteItems` (GREEN).
- [x] Verificación completa con `go test -v -race ./pkg/cleaner/...`.
- [x] Generar documento de cierre `tracing/tasks/DSW-005_closure.md`.
