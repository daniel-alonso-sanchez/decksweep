# Cierre de Tarea DSW-009 — Sistema de Logging Estructurado (slog)

- **ID de Tarea:** DSW-009
- **Fecha:** 2026-12-21
- **Estado:** Hecha

## Resumen del Trabajo
- Implementación de `pkg/logger` utilizando `log/slog` de Go estándar con salida dual simultánea (`io.MultiWriter`) hacia terminal (`os.Stdout`) y archivo persistente (`~/.cache/decksweep/decksweep.log` o `%LOCALAPPDATA%\decksweep\decksweep.log`).
- Soporte para niveles configurables mediante la variable de entorno `DECKSWEEP_LOG_LEVEL` (`DEBUG`, `INFO`, `WARN`, `ERROR`), con fallback seguro a nivel `INFO`.
- Manejo robusto de errores con tolerancia a fallos: creación segura de directorios (`0755`) y fallback automático a consola en caso de fallo al abrir el archivo de log.
- Instrumentación de trazas estructuradas con atributos clave-valor (`app_id`, `path`, `category`, `bytes`, etc.) en:
  - `pkg/steam`: descubrimiento de librerías y parseo de manifiestos.
  - `pkg/scanner`: inicio y fin de escaneo, cálculo de bytes y detección de huérfanos.
  - `pkg/steamapi`: resolución de títulos, aciertos/fallos de caché local y consultas a la API de Steam.
  - `pkg/cleaner`: validación de rutas y resultados de borrado de directorios.
  - `cmd/decksweep/main.go` y `pkg/ui`: ciclo de vida de la aplicación y acciones del usuario en la interfaz.
- Eliminación de patrones `_ = err` en llamadas a caché y utilidades en cumplimiento estricto con los guardrails del proyecto.
- Creación de pruebas unitarias exhaustivas en `pkg/logger/logger_test.go` y prueba de integración en `test/integration_test.go`.

## Evidencia de Tests
```
=== RUN   TestCleanerValidationAndDeletion
--- PASS: TestCleanerValidationAndDeletion (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/cleaner	1.017s
=== RUN   TestParseLevel
--- PASS: TestParseLevel (0.00s)
=== RUN   TestInitConsoleOnly
--- PASS: TestInitConsoleOnly (0.00s)
=== RUN   TestInitWithFile
--- PASS: TestInitWithFile (0.00s)
=== RUN   TestInitFallbackOnInvalidPath
--- PASS: TestInitFallbackOnInvalidPath (0.00s)
=== RUN   TestGetDefaultLogPath
--- PASS: TestGetDefaultLogPath (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/logger	1.014s
=== RUN   TestStorageScanner
--- PASS: TestStorageScanner (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/scanner	1.015s
=== RUN   TestBuildGlobalAppRegistry
--- PASS: TestBuildGlobalAppRegistry (0.00s)
=== RUN   TestDiscoverSteamLibrariesWithCustom
--- PASS: TestDiscoverSteamLibrariesWithCustom (0.00s)
=== RUN   TestParseLibraryFoldersVDF
--- PASS: TestParseLibraryFoldersVDF (0.00s)
=== RUN   TestParseAppManifest
--- PASS: TestParseAppManifest (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/steam	1.023s
=== RUN   TestJSONTitleCache
--- PASS: TestJSONTitleCache (0.01s)
=== RUN   TestSteamAPIClient
--- PASS: TestSteamAPIClient (0.01s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/steamapi	1.027s
=== RUN   TestFilterAndSelectionLogic
--- PASS: TestFilterAndSelectionLogic (0.00s)
=== RUN   TestStorageBarProportions
--- PASS: TestStorageBarProportions (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/ui	1.029s
=== RUN   TestGovernanceSetup
--- PASS: TestGovernanceSetup (0.00s)
=== RUN   TestFullWorkflowE2E
--- PASS: TestFullWorkflowE2E (0.00s)
=== RUN   TestStructuredLoggingIntegration
--- PASS: TestStructuredLoggingIntegration (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/test	1.021s
```
