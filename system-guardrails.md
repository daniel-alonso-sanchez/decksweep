# System Guardrails — DeckSweep

Extracto de reglas inyectables para agentes IA trabajando en DeckSweep:

- **Prefijo de Tarea:** Todas las tareas usan el prefijo `DSW-NNN`.
- **Límites de Edición:** Máximo 3 archivos modificados por paso, máximo 100 líneas por paso, edición diff quirúrgica.
- **TDD Obligatorio:** Test que falla -> Implementación mínima -> Test pasa -> Refactor.
- **Seguridad en Borrado:** Validación estricta con `filepath.Clean` antes de cualquier `os.RemoveAll`.
- **Ramas:** No trabajar en `main` ni `develop`. Trabajar en `feature/DSW-NNN-*`.
- **Cierre Obligatorio:** Toda tarea completada debe generar `tracing/tasks/DSW-NNN_closure.md`.
