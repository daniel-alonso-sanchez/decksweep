# Plan DSW-002 — Parser VDF y Descubrimiento de Bibliotecas

## Resumen
Implementación del parser KeyValues y el detector de rutas de bibliotecas de Steam en el paquete `pkg/steam`.

## Ficheros afectados
- `pkg/steam/types.go`
- `pkg/steam/vdf.go`
- `pkg/steam/discovery.go`
- `pkg/steam/vdf_test.go`
- `pkg/steam/discovery_test.go`

## Pasos (Checklist TDD)
- [x] Test VDF & ACF parsing (RED).
- [x] Implementación `vdf.go` (GREEN).
- [x] Test descubrimiento y agregación global (RED).
- [x] Implementación `discovery.go` (GREEN).
- [x] Verificación completa con `go test -v -race ./pkg/steam/...`.
- [x] Generar documento de cierre `tracing/tasks/DSW-002_closure.md`.
