# Cierre de Tarea DSW-010 — Pipeline CI/CD, Release Semántico Automatizado y Empaquetado Multiplataforma

- **ID de Tarea:** DSW-010
- **Fecha:** 2026-12-21
- **Estado:** Hecha

## Resumen del Trabajo
- **Metadatos e Inyección de Versión (`cmd/decksweep`):**
  - Creación de `cmd/decksweep/version.go` definiendo variables públicas `Version`, `Commit` y `Date` sobreescribibles en compilación mediante `-ldflags`.
  - Implementación de `FormatVersionInfo()` y soporte de interceptación de CLI para `--version`, `-v` y `-version` (`HandleVersionFlagWithWriter`), garantizando que la salida se imprima por stdout y la aplicación termine limpiamente (código 0) sin levantar el entorno gráfico.
  - Actualización de `cmd/decksweep/main.go` para emitir la versión en la traza estructurada de arranque (`slog.Info`).
  - Cobertura de pruebas unitarias en `cmd/decksweep/version_test.go`.
- **Pipeline de Integración Continua (`.github/workflows/ci.yml`):**
  - Automatización disparada ante Pull Requests dirigidas a `main` y `develop`, y pushes directos a `develop`.
  - Job `test`: Configura entorno Go con caché de módulos, instala librerías gráficas de Linux (`libgl1-mesa-dev`, `xorg-dev`) y ejecuta la suite completa con detección de carreras (`go test -v -race ./...`).
  - Job `build-check`: Matriz de compilación cruzada en runners nativos (`ubuntu-latest` y `windows-latest`) verificando compilación limpia con flags de producción (`-s -w` y `-H=windowsgui` en Windows).
- **Release Semántico y Empaquetado Multiplataforma (`.github/workflows/release.yml`):**
  - Automatización disparada exclusivamente ante commits o merges en la rama `main`.
  - Job `evaluate-version`: Inspección profunda de commits mediante `paulhatch/semantic-version` y filtrado estricto por Conventional Commits (`feat:`, `fix:`, `BREAKING CHANGE:`). Implementa un mecanismo de guarda (gating) que aborta el flujo con éxito si los cambios no corresponden a un incremento de versión (evitando releases vacías ante cambios en documentación, chore o CI).
  - Job `build-artifacts`: Compila de forma nativa en matriz Linux y Windows inyectando metadatos de versión, commit Git y fecha UTC:
    - **Linux (Steam Deck / SteamOS):** Empaquetado en `.tar.gz` conteniendo el binario `decksweep` y el lanzador `assets/decksweep.desktop`.
    - **Windows 64-bit:** Compilado desacoplado de consola (`-H=windowsgui`) y empaquetado en `.zip`.
    - Generación de hashes individuales SHA256 para cada artefacto.
  - Job `publish-release`: Unifica los checksums en `checksums.txt`, genera la etiqueta Git semántica (`vX.Y.Z`) y publica la GitHub Release adjuntando los binarios portables y notas de versión autogeneradas.
- **Documentación del Proyecto:**
  - Creación de especificación, plan y seguimiento formal en `specs/DSW-010-ci-cd-release/`.
  - Actualización de `README.md` detallando el flujo de CI/CD, convención de commits, inyección de metadatos y distribución de ejecutables portables.

## Evidencia de Tests
```
=== RUN   TestVersion
=== RUN   TestVersion/FormatVersionInfo
=== RUN   TestVersion/HandleVersionFlag
--- PASS: TestVersion (0.00s)
    --- PASS: TestVersion/FormatVersionInfo (0.00s)
    --- PASS: TestVersion/HandleVersionFlag (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/cmd/decksweep	0.014s
=== RUN   TestCleanerValidationAndDeletion
2026/12/21 11:46:51 INFO Starting item deletion batch count=2
2026/12/21 11:46:51 INFO Successfully removed directory app_id=1091500 path=/tmp/decksweep_cleaner_test_2319607240/steamapps/shadercache/1091500 bytes=2048
2026/12/21 11:46:51 INFO Successfully removed directory app_id=1245620 path=/tmp/decksweep_cleaner_test_2319607240/steamapps/compatdata/1245620 bytes=4096
2026/12/21 11:46:51 INFO Finished deletion batch deleted_count=2 failed_count=0 reclaimed_bytes=6144
--- PASS: TestCleanerValidationAndDeletion (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/cleaner	0.005s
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
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/logger	0.005s
=== RUN   TestStorageScanner
2026/12/21 11:46:51 INFO Starting library scan path=/tmp/decksweep_scanner_test_3208626184 label=""
2026/12/21 11:46:51 INFO Finished library scan path=/tmp/decksweep_scanner_test_3208626184 shader_items=3 compat_items=1 orphans_detected=1 shaders_bytes=4096 compat_bytes=4096
--- PASS: TestStorageScanner (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/scanner	0.004s
=== RUN   TestBuildGlobalAppRegistry
2026/12/21 11:46:51 INFO Building global app registry libraries_count=2
2026/12/21 11:46:51 INFO Finished building global app registry apps_count=2
--- PASS: TestBuildGlobalAppRegistry (0.00s)
=== RUN   TestDiscoverSteamLibrariesWithCustom
2026/12/21 11:46:51 INFO Discovering Steam libraries custom_count=1
2026/12/21 11:46:51 INFO Finished library discovery found_count=1
--- PASS: TestDiscoverSteamLibrariesWithCustom (0.00s)
=== RUN   TestParseLibraryFoldersVDF
--- PASS: TestParseLibraryFoldersVDF (0.00s)
=== RUN   TestParseAppManifest
--- PASS: TestParseAppManifest (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/steam	0.005s
=== RUN   TestJSONTitleCache
--- PASS: TestJSONTitleCache (0.00s)
=== RUN   TestSteamAPIClient
2026/12/21 11:46:51 INFO Resolved app title from Steam API app_id=1091500 title="Cyberpunk 2077"
2026/12/21 11:46:51 INFO Starting batch resolve for app titles count=2
2026/12/21 11:46:51 INFO Completed batch resolve for app titles resolved_count=2
--- PASS: TestSteamAPIClient (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/steamapi	0.010s
=== RUN   TestFilterAndSelectionLogic
--- PASS: TestFilterAndSelectionLogic (0.00s)
=== RUN   TestStorageBarProportions
--- PASS: TestStorageBarProportions (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/ui	0.008s
=== RUN   TestGovernanceSetup
--- PASS: TestGovernanceSetup (0.00s)
=== RUN   TestFullWorkflowE2E
2026/12/21 11:46:51 INFO Discovering Steam libraries custom_count=2
2026/12/21 11:46:51 INFO Finished library discovery found_count=2
2026/12/21 11:46:51 INFO Building global app registry libraries_count=2
2026/12/21 11:46:51 INFO Finished building global app registry apps_count=2
2026/12/21 11:46:51 INFO Starting library scan path=/tmp/decksweep_e2e_3231692997/internal label=""
2026/12/21 11:46:51 INFO Finished library scan path=/tmp/decksweep_e2e_3231692997/internal shader_items=3 compat_items=1 orphans_detected=2 shaders_bytes=16000 compat_bytes=12000
2026/12/21 11:46:51 INFO Starting item deletion batch count=2
2026/12/21 11:46:51 INFO Successfully removed directory app_id=990080 path=/tmp/decksweep_e2e_3231692997/internal/steamapps/shadercache/990080 bytes=8000
2026/12/21 11:46:51 INFO Successfully removed directory app_id=990080 path=/tmp/decksweep_e2e_3231692997/internal/steamapps/compatdata/990080 bytes=12000
2026/12/21 11:46:51 INFO Finished deletion batch deleted_count=2 failed_count=0 reclaimed_bytes=20000
--- PASS: TestFullWorkflowE2E (0.00s)
=== RUN   TestStructuredLoggingIntegration
--- PASS: TestStructuredLoggingIntegration (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/test	0.005s
```
