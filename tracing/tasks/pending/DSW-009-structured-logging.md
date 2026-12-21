# Tarea Pendiente: DSW-009 — Sistema de Logging Estructurado (slog)

- **ID de Tarea:** DSW-009
- **Estado:** Pendiente
- **Prioridad:** Media / Observabilidad

## Descripción del Requisito
Implementar un sistema de logging estructurado utilizando la librería estándar **`log/slog`** (introducida en Go 1.21+), con salida dual simultánea:
1. **Consola / Terminal (`os.Stdout`):** En formato texto legible para depuración durante el desarrollo o al ejecutar desde consola.
2. **Archivo persistente en disco (`~/.cache/decksweep/decksweep.log` o `%LOCALAPPDATA%\decksweep\decksweep.log`):** Para que los usuarios de Steam Deck o PC puedan revisar el historial de operaciones o enviar reportes de diagnóstico si algo falla.

## Alcance Técnico
- **Paquete:** `pkg/logger`
- **Trazas a instrumentar:**
  - Descubrimiento de librerías (`pkg/steam`): rutas encontradas, manifiestos parseados.
  - Escaneo (`pkg/scanner`): inicio y fin de escaneo, total de bytes calculados, número de huérfanos detectados.
  - API de Steam (`pkg/steamapi`): peticiones HTTP realizadas, aciertos de caché local (`cache hit/miss`), errores de red o rate limit.
  - Motor de borrado (`pkg/cleaner`): validación de seguridad de cada ruta, carpetas eliminadas exitosamente, bytes recuperados y errores encontrados.
- **Configuración de niveles:** Soporte de niveles de log `DEBUG`, `INFO`, `WARN` y `ERROR`, configurable mediante variable de entorno (ej. `DECKSWEEP_LOG_LEVEL=debug`).

## Criterios de Aceptación
- [ ] Módulo `pkg/logger` inicializa `slog` con salida en consola y archivo de rotación/historial en `~/.cache/decksweep/`.
- [ ] No añade dependencias externas pesadas (aprovecha `log/slog` de Go estándar).
- [ ] Se reemplazan los `log.Printf` informales por `slog.Info`, `slog.Warn`, `slog.Error` estructurados con atributos (`app_id`, `path`, `bytes`, `elapsed_ms`).
- [ ] Pruebas unitarias para verificar la creación del archivo de logs y formato correcto de los eventos.
- [ ] Documento de cierre `tracing/tasks/DSW-009_closure.md` al completarse.
