# Spec DSW-006 — Interfaz Fyne: Barra de Disco y Pestañas

## 1. Contexto y Objetivo
Crear los componentes de interfaz en Fyne que definen la identidad visual de DeckSweep: tema oscuro Steam Deck, widget de barra de almacenamiento proporcional segmentada y contenedor de pestañas independientes para Shaders y Compatdata.

## 2. Requisitos Funcionales
- **RF-1:** Implementación de `SteamDeckTheme` con paleta oscura `#1a1b26`, azul `#7aa2f7`, rojo/rosa `#f7768e` y púrpura `#bb9af7`.
- **RF-2:** Widget personalizado `StorageBarWidget` que renderice rectángulos proporcionales para juegos, shaders, compatdata y espacio libre.
- **RF-3:** Cálculo seguro y acotado de proporciones (`CalculateProportions`) con manejo de disco vacío o saturado.
- **RF-4:** Estructura de pestañas aisladas en `NewTabsContainer` que separa la vista de shaders de compatdata.

## 3. Criterios de Aceptación
- [x] **CA-1:** Las proporciones de la barra suman 1.0 y se ajustan dinámicamente según el tamaño del widget.
- [x] **CA-2:** El tema aplica los colores acordados sin errores de contraste.
- [x] **CA-3:** Las pruebas unitarias de renderizado y proporciones pasan limpiamente.
