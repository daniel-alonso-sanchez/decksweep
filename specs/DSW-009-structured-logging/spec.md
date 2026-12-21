# Spec DSW-009 — Sistema de Logging Estructurado

## 1. Contexto y Objetivo
Añadir observabilidad y trazabilidad a DeckSweep mediante logs estructurados, permitiendo monitorizar el escaneo de bibliotecas, la resolución de títulos y el borrado seguro tanto en terminal como en archivo persistente.

## 2. Requisitos Funcionales
- **RF-1:** Implementación de `pkg/logger` usando la librería estándar `log/slog` de Go.
- **RF-2:** Salida dual (MultiWriter): terminal (`os.Stdout`) y archivo en disco (`~/.cache/decksweep/decksweep.log`).
- **RF-3:** Niveles configurables mediante variable de entorno `DECKSWEEP_LOG_LEVEL`.
- **RF-4:** Instrumentación de eventos clave en `steam`, `scanner`, `steamapi`, `cleaner` y `ui`.

## 3. Criterios de Aceptación
- [x] **CA-1:** Los eventos se registran con atributos estructurados (clave-valor).
- [x] **CA-2:** Si el directorio de caché no existe, se crea automáticamente con permisos seguros.
- [x] **CA-3:** Las operaciones no fallan si hay un error al escribir en el archivo de log (tolerancia a fallos).
