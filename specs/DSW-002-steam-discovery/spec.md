# Spec DSW-002 — Descubrimiento de Bibliotecas y Parser VDF

## 1. Contexto y Objetivo
Permitir que DeckSweep descubra de manera transparente todas las carpetas de bibliotecas de Steam en el sistema (disco interno, microSD, flatpak, windows) e indexe globalmente los juegos instalados a partir de los archivos `appmanifest_*.acf`.

## 2. Requisitos Funcionales
- **RF-1:** Parser para `libraryfolders.vdf` que extraiga todas las rutas de bibliotecas secundarias.
- **RF-2:** Parser para `appmanifest_<appid>.acf` que extraiga `appid`, `name`, `installdir` y `sizeondisk`.
- **RF-3:** Función de descubrimiento automático `DiscoverSteamLibraries` con soporte de rutas personalizadas manuales.
- **RF-4:** Construcción de registro global `InstalledAppRegistry` que agregue juegos instalados de todas las bibliotecas encontradas.

## 3. Criterios de Aceptación
- [x] **CA-1:** Los parsers leen VDFs y ACFs de Valve correctamente sin dependencias externas.
- [x] **CA-2:** `BuildGlobalAppRegistry` identifica juegos distribuidos en múltiples discos para evitar falsos huérfanos.
- [x] **CA-3:** Todos los tests pasan con detección de condiciones de carrera activa (`-race`).
