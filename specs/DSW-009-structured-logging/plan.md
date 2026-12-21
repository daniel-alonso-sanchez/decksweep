# Plan DSW-009 — Sistema de Logging Estructurado

## Resumen
Creación de `pkg/logger` utilizando `log/slog` de Go con `io.MultiWriter` para consola y archivo local, e instrumentación de las llamadas en el resto de paquetes.

## Ficheros afectados
- `pkg/logger/logger.go` — crear: configuración e inicialización de `slog.Logger`.
- `pkg/logger/logger_test.go` — crear: pruebas unitarias del logger.
- `cmd/decksweep/main.go` — modificar: inicializar logger al arrancar.
- `pkg/cleaner/cleaner.go` — modificar: añadir trazas estructuradas de validación y borrado.
- `pkg/scanner/scanner.go` — modificar: añadir trazas de inicio/fin de escaneo.
- `pkg/steamapi/client.go` — modificar: añadir trazas de acierto/fallo de API y caché.

## Pasos (Checklist TDD)
- [x] Test de inicialización de logger y escritura dual (RED).
- [x] Implementación de `pkg/logger/logger.go` (GREEN).
- [x] Instrumentación en paquetes de dominio.
- [x] Verificación completa con `go test -v -race ./...`.
- [x] Generar documento de cierre `tracing/tasks/DSW-009_closure.md`.
