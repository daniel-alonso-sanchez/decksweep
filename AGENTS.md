# AGENTS.md — DeckSweep

> Punto de entrada para Agentes IA en DeckSweep.

## Ciclo de Trabajo
1. Seleccionar la tarea secuencial en `specs/DSW-NNN-<tema>/tareas.md`.
2. Trabajar en rama `feature/DSW-NNN-<tema>` desde `develop`.
3. Seguir TDD riguroso (`go test -v ./...`).
4. Generar `tracing/tasks/DSW-NNN_closure.md` antes de dar por cerrada la tarea.

## Los 3 Niveles de Protección
- **Normativo:** `CONSTITUTION.md` + `core/principles.md`.
- **Ejecutable:** `guardrails.yaml` (hereda `core/guardrails-base.yaml`).
- **Prompt:** `system-guardrails.md` + skills en `~/.agents/skills/`.

**Cadena de mando:** `guardrails.yaml` > `CONSTITUTION.md` > `system-guardrails.md`
