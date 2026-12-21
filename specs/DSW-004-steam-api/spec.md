# Spec DSW-004 — API Remota de Steam y Caché Local de Títulos

## 1. Contexto y Objetivo
Permitir que DeckSweep resuelva los nombres amigables de juegos huérfanos a partir de su AppID utilizando la API oficial de la tienda de Valve, persistiendo las respuestas en una caché local JSON para garantizar velocidad y soporte offline.

## 2. Requisitos Funcionales
- **RF-1:** Almacenamiento local seguro en `~/.cache/decksweep/appnames.json` gestionado por `JSONTitleCache`.
- **RF-2:** Consulta HTTP a `https://store.steampowered.com/api/appdetails?appids=<id>`.
- **RF-3:** Degeneración elegante (fallback): si no hay conexión a internet o el AppID no existe en la tienda, devolver `"AppID <id>"` sin error bloqueante.
- **RF-4:** Resolución concurrente acotada (`BatchResolve`) para evitar sobrecargar la API o bloquear el cliente.

## 3. Criterios de Aceptación
- [x] **CA-1:** La caché en disco se lee y se guarda de forma atómica y thread-safe.
- [x] **CA-2:** Las peticiones HTTP manejan timeouts y caídas sin provocar panics ni interrumpir el flujo.
- [x] **CA-3:** Todos los tests pasan con `-race`.
