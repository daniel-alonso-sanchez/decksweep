# Proceso de Trabajo — DeckSweep

## Ciclo por Tarea (DSW-NNN)

1. **Creación de Spec & Tareas:**
   - Crear carpeta `specs/DSW-NNN-<tema>/` con `spec.md`, `plan.md` y `tareas.md`.
2. **Rama de Trabajo:**
   - Crear rama `feature/DSW-NNN-<tema>` desde `develop`.
3. **Desarrollo TDD:**
   - Escribir test unitario que falle (`go test ./...` -> FAIL).
   - Escribir código mínimo que lo haga pasar (`go test ./...` -> PASS).
   - Refactorizar si procede manteniendo el suite en verde.
4. **Verificación y Cierre:**
   - Ejecutar suite completo de pruebas: `go test -v -race ./...`.
   - Generar documento de cierre: `tracing/tasks/DSW-NNN_closure.md`.
   - Commit atómico y merge a `develop`.
