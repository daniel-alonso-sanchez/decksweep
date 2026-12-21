# Spec DSW-007 — Tabla de Juegos, Filtrado y Modal de Borrado

## 1. Contexto y Objetivo
Implementar la vista completa del Dashboard de DeckSweep (`DashboardView`), integrando la lista interactiva de juegos (`GameTable`), filtrado dinámico por texto y AppID, selección rápida de huérfanos y ventana modal de confirmación con advertencia de partidas locales.

## 2. Requisitos Funcionales
- **RF-1:** Filtrado en tiempo real insensible a mayúsculas/minúsculas por nombre de juego y AppID (`FilterItems`).
- **RF-2:** Botón de acción rápida «Marcar solo huérfanos» (`SelectOnlyOrphans`) que seleccione únicamente juegos huérfanos y descarte instalados y no-Steam.
- **RF-3:** Componente `GameTable` en Fyne con casillas de selección, etiquetas de estado, AppID y tamaño legible.
- **RF-4:** Modal de confirmación `ShowConfirmDeleteDialog` con texto explícito de prevención en la pestaña de compatdata.
- **RF-5:** Ensamble del dashboard general conectando selector de bibliotecas, barra de disco, pestañas y resolución asíncrona de títulos.

## 3. Criterios de Aceptación
- [x] **CA-1:** Los filtros de búsqueda y selección de huérfanos funcionan según las especificaciones.
- [x] **CA-2:** La confirmación de borrado muestra el espacio exacto y emite advertencia en compatdata.
- [x] **CA-3:** Las pruebas unitarias pasan limpiamente.
