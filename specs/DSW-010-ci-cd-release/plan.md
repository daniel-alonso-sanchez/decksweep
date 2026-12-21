# Plan DSW-010 — Pipeline CI/CD, Release Semántico Automatizado y Empaquetado Multiplataforma

## Resumen
Implementar la infraestructura de integración y entrega continua en GitHub Actions para DeckSweep, incorporando inyección de metadatos de versión en Go mediante `-ldflags`, pruebas con detección de carreras, compilación en matriz multiplataforma (Linux y Windows), release semántico automático gobernado por Conventional Commits y empaquetado de artefactos con checksums SHA256.

## Ficheros afectados
- `cmd/decksweep/version.go` — crear: variables de versión (`Version`, `Commit`, `Date`) y lógica de manejo de flags `--version`/`-v`.
- `cmd/decksweep/version_test.go` — crear: pruebas unitarias de formateo e interceptación de flags de versión.
- `cmd/decksweep/main.go` — modificar: interceptar flag de versión antes de inicializar la UI y añadir traza estructurada de arranque con metadatos.
- `.github/workflows/ci.yml` — crear: flujo de trabajo para PRs a `main`/`develop` y push a `develop` con tests (`-race`) y matriz de compilación.
- `.github/workflows/release.yml` — crear: flujo de release en push a `main` con evaluación de Conventional Commits, build en matriz, checksums y publicación en GitHub Releases.
- `README.md` — modificar: documentar CI/CD, convención de commits, flag `--version` y distribución de binarios.
- `specs/DSW-010-ci-cd-release/spec.md` — crear: especificación formal de la tarea.
- `specs/DSW-010-ci-cd-release/plan.md` — crear: plan de implementación y checklist TDD.
- `specs/DSW-010-ci-cd-release/tareas.md` — crear: seguimiento del estado de la tarea.
- `tracing/tasks/DSW-010_closure.md` — crear: registro de auditoría y cierre con evidencia de pruebas.

## Pasos (Checklist TDD)
- [x] Tarea 1: Metadatos de versión y flag CLI (`cmd/decksweep/version.go`, `version_test.go`, `main.go`).
  - [x] Tests unitarios en `cmd/decksweep/version_test.go` (RED).
  - [x] Implementación en `cmd/decksweep/version.go` y llamada en `main.go` (GREEN).
  - [x] Verificación de inyección de metadatos vía `-ldflags`.
- [x] Tarea 2: Workflow CI con matriz de compilación (`.github/workflows/ci.yml`).
  - [x] Configuración de triggers en PRs y ramas base.
  - [x] Job de pruebas con `-race` e instalación de dependencias gráficas Linux.
  - [x] Job de comprobación de compilación en Linux y Windows.
- [x] Tarea 3: Workflow de release semántico y empaquetado (`.github/workflows/release.yml`).
  - [x] Evaluación de Conventional Commits y gating contra commits sin bump.
  - [x] Compilación y empaquetado multiplataforma (`.tar.gz` para Linux, `.zip` para Windows).
  - [x] Generación de `checksums.txt` unificado y publicación en GitHub Releases.
- [x] Tarea 4: Especificación, tracking, documentación y cierre.
  - [x] Crear `specs/DSW-010-ci-cd-release/spec.md`, `plan.md`, `tareas.md`.
  - [x] Actualizar `README.md` con guías de CI/CD, distribución y Conventional Commits.
  - [x] Ejecución del suite completo `go test -v ./...`.
  - [x] Generar documento de cierre `tracing/tasks/DSW-010_closure.md`.
