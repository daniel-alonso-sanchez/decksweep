# Spec DSW-003 — Escáner de Almacenamiento y Clasificación de Huérfanos

## 1. Contexto y Objetivo
Escanear concurrentemente las carpetas de almacenamiento (`shadercache` y `compatdata`) para calcular el espacio consumido por cada AppID y clasificarlos en instalados, huérfanos o juegos no-Steam.

## 2. Requisitos Funcionales
- **RF-1:** Cálculo concurrente y robusto del tamaño en bytes de directorios (`CalculateDirSize`).
- **RF-2:** Escaneo en paralelo de `shadercache/` y `compatdata/` en la biblioteca seleccionada.
- **RF-3:** Clasificación de cada juego:
  - `ItemStatusInstalled`: Si el AppID figura en el `InstalledAppRegistry`.
  - `ItemStatusOrphan`: Si no figura en el registro y es un AppID estándar de Steam.
  - `ItemStatusNonSteam`: Si es un ID sintético generado por Steam para accesos directos externos (> 2^31-1).

## 3. Criterios de Aceptación
- [x] **CA-1:** Los tamaños se calculan con exactitud y se manejan permisos y enlaces rotos sin detener el escaneo.
- [x] **CA-2:** La clasificación de estados es precisa según la presencia en el registro global de aplicaciones.
- [x] **CA-3:** Las pruebas pasan limpiamente con el detector de carreras de Go (`-race`).
