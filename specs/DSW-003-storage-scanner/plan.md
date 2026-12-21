# Plan DSW-003 — Escáner de Almacenamiento

## Resumen
Implementación del paquete `pkg/scanner` utilizando goroutines concurrentes para cálculo rápido de directorios y clasificación de estados.

## Ficheros afectados
- `pkg/scanner/types.go`
- `pkg/scanner/scanner.go`
- `pkg/scanner/scanner_test.go`

## Pasos (Checklist TDD)
- [x] Test de escaneo y cálculo de tamaño (RED).
- [x] Implementación `CalculateDirSize` y `ScanLibrary` concurrente (GREEN).
- [x] Verificación completa con `go test -v -race ./pkg/scanner/...`.
- [x] Generar documento de cierre `tracing/tasks/DSW-003_closure.md`.
