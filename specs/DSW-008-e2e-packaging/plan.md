# Plan DSW-008 — Integración E2E y Packaging

## Resumen
Integración final de todos los componentes, verificación con test E2E y empaquetado del proyecto.

## Ficheros afectados
- `cmd/decksweep/main.go`
- `scripts/build.sh`
- `assets/decksweep.desktop`
- `README.md`
- `test/integration_test.go`

## Pasos (Checklist TDD)
- [x] Test de integración E2E completo (RED).
- [x] Implementación `main.go` e integración de paquetes (GREEN).
- [x] Lanzador `.desktop` y script `build.sh`.
- [x] Documentación en `README.md`.
- [x] Verificación completa con `go test -v -race ./...`.
- [x] Generar documento de cierre `tracing/tasks/DSW-008_closure.md`.
