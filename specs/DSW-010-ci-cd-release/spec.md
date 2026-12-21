# Spec DSW-010 — Pipeline CI/CD, Release Semántico Automatizado y Empaquetado Multiplataforma

## 1. Contexto y Objetivo
Automatizar la integración continua (CI) y el despliegue/entrega continua (CD) de DeckSweep mediante GitHub Actions.
El sistema debe validar automáticamente la calidad del código y la compilación cruzada en Pull Requests, calcular la siguiente versión semántica (`vX.Y.Z`) basada en Conventional Commits tras merges a `main`, generar paquetes portables optimizados para Linux (Steam Deck / SteamOS) y Windows de 64 bits con checksums SHA256, y publicar automáticamente GitHub Releases.

## 2. Requisitos Funcionales
- **RF-1 (CI PR Check):** Flujo de trabajo en GitHub Actions (`.github/workflows/ci.yml`) que se ejecute en Pull Requests dirigidas a `main` y `develop`, así como en pushes directos a `develop`. Debe ejecutar la suite de pruebas con detección de carreras (`go test -v -race ./...`) y validar la compilación nativa en matriz multiplataforma (`ubuntu-latest` y `windows-latest`).
- **RF-2 (Release Semántico con Conventional Commits):** Flujo de trabajo (`.github/workflows/release.yml`) activado exclusivamente tras commits o merges en la rama `main`. Evalúa el historial de commits según la especificación Conventional Commits (`fix:` -> parche, `feat:` -> menor, `BREAKING CHANGE:` / `feat!:` -> mayor) y calcula la etiqueta semántica (`vX.Y.Z`).
- **RF-3 (Control de Commits sin Bump / Gating):** Si los commits incorporados a `main` no contienen prefijos de bump (`feat:`, `fix:`, o cambios de ruptura, como `chore:`, `docs:`, `ci:`), el flujo de release finaliza con éxito sin crear etiquetas Git ni publicar releases vacías.
- **RF-4 (Empaquetado Multiplataforma y Checksums):** Compilación en matriz de runners nativos:
  - **Linux 64-bit (Steam Deck / SteamOS / escritorio):** Compilado en `ubuntu-latest` con dependencias OpenGL/X11 y empaquetado como archivo comprimido `.tar.gz` que incluye el ejecutable `decksweep` y el lanzador de escritorio `assets/decksweep.desktop`.
  - **Windows 64-bit:** Compilado en `windows-latest` con flags `-ldflags="-s -w -H=windowsgui"` y empaquetado como `.zip` conteniendo `decksweep.exe`.
  - Generación y publicación de archivo unificado `checksums.txt` con los hashes SHA256 de todos los artefactos.
- **RF-5 (Inyección de Metadatos y Flag CLI `--version`):** Soporte en `cmd/decksweep` para inyectar variables de versión (`Version`, `Commit`, `Date`) en tiempo de compilación mediante `-ldflags`. Soporte para los flags `--version`, `-v`, `-version` que devuelven la información por stdout y finalizan con código 0 sin levantar la interfaz gráfica ni requerir servidor X11.

## 3. Criterios de Aceptación (Verificables)
- [x] **CA-1:** La suite de pruebas de CI ejecuta `go test -v -race ./...` en `ubuntu-latest` y valida la compilación en Linux y Windows ante cualquier PR hacia `main` y `develop`.
- [x] **CA-2:** La acción de release en `main` calcula la versión semántica correcta según Conventional Commits y omite de forma limpia el etiquetado y publicación si no hay commits con impacto en versión.
- [x] **CA-3:** Los paquetes de release portables (`.tar.gz` para Linux y `.zip` para Windows) se generan con sus respectivos binarios compilados con optimizaciones de tamaño (`-s -w`), banderas GUI para Windows (`-H=windowsgui`) y archivo de integridad `checksums.txt` adjunto en la GitHub Release.
- [x] **CA-4:** La ejecución de `decksweep --version` o `decksweep -v` emite la información de versión, commit y fecha a la salida estándar y termina inmediatamente con código 0 sin inicializar el subsistema gráfico.
