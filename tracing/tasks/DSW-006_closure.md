# Cierre de Tarea DSW-006 — Barra de Disco y Pestañas UI

- **ID de Tarea:** DSW-006
- **Fecha:** 2026-12-21
- **Estado:** Hecha

## Resumen del Trabajo
- Tema personalizado `SteamDeckTheme` con soporte para paleta oscura nativa de SteamOS.
- Componente `StorageBarWidget` con renderer personalizado que calcula proporciones clamped y dibuja los segmentos de uso.
- Función de formateo de bytes legible (`FormatBytes`).
- Contenedor de pestañas independientes `NewTabsContainer`.
- Pruebas unitarias de cálculo de proporciones pasando con éxito.

## Evidencia de Tests
```
=== RUN   TestStorageBarProportions
--- PASS: TestStorageBarProportions (0.00s)
PASS
ok  	github.com/daniel-alonso-sanchez/decksweep/pkg/ui	0.008s
```
