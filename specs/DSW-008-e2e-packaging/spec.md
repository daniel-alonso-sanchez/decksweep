# Spec DSW-008 — Integración E2E, Lanzador de Escritorio y Compilación Multiplataforma

## 1. Contexto y Objetivo
Completar la integración de extremo a extremo de todos los módulos de DeckSweep (`pkg/steam`, `pkg/scanner`, `pkg/steamapi`, `pkg/cleaner` y `pkg/ui`) en el ejecutable principal `cmd/decksweep/main.go`, crear el archivo lanzador `.desktop` y proporcionar el script de compilación multiplataforma.

## 2. Requisitos Funcionales
- **RF-1:** Punto de entrada `cmd/decksweep/main.go` que configure la ventana Fyne, aplique el tema Steam Deck, inicialice servicios y orqueste el dashboard.
- **RF-2:** Prueba de integración E2E (`test/integration_test.go`) que simule un ecosistema Steam multidisco completo (juegos instalados, huérfanos, shaders cruzados entre SSD y microSD) y verifique el flujo íntegro de escaneo y borrado.
- **RF-3:** Archivo de integración de escritorio para Linux/SteamOS (`assets/decksweep.desktop`).
- **RF-4:** Script de compilación `scripts/build.sh` con flags de optimización (`-ldflags="-s -w"`).
- **RF-5:** Documentación completa en `README.md`.

## 3. Criterios de Aceptación
- [x] **CA-1:** El test E2E pasa al 100% con detección de carreras (`-race`).
- [x] **CA-2:** El binario compila limpiamente sin advertencias ni errores.
- [x] **CA-3:** Todos los entregables y especificaciones quedan documentados.
