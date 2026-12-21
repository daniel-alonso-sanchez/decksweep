# CONSTITUTION — DeckSweep AI Governance

**Versión:** 1.0.0  
**Proyecto:** DeckSweep (`DSW`)  
**Ámbito:** Desarrollo asistido por IA  

> Las reglas aquí son innegociables. Todo lo demás es parametrizable.

---

## I. Cadena de Autoridad

```
guardrails.yaml       ←  Ejecutable. Prevalece sobre todo.
CONSTITUTION.md       ←  Normativo. Define principios y proceso.
system-guardrails.md  ←  Inyectable en prompts de IA.
```

**Regla de sincronización:** si se modifica este documento, `guardrails.yaml` se actualiza en el mismo commit.

---

## II. Los 9 Principios (innegociables)

**P1 — Documentos como Fuente de Verdad**  
Nada se implementa sin estar documentado. Si cambia, primero el documento, luego el código. Cada tarea nace de una spec aprobada en `specs/DSW-NNN-*/spec.md`.

**P2 — Simplicidad sobre Complejidad**  
Solo el alcance actual. Sin abstracciones anticipadas. Código muerto = deuda técnica. Se elimina.

**P3 — Todo Cambio es Testeable**  
Ningún cambio sin tests. Se sigue TDD estricto (rojo → verde → refactor). Todo commit debe pasar `go test ./...`.

**P4 — Auditoría Total**  
Toda operación que modifica estado deja traza inmutable en `tracing/sessions/`. Cada tarea completada genera su `tracing/tasks/DSW-NNN_closure.md`.

**P5 — Seguridad por Defecto**  
Validación estricta de rutas de borrado: solo se eliminan subcarpetas en `shadercache/<appid>` o `compatdata/<appid>`. Jamás se ejecutan comandos destructivos fuera de estas rutas.

**P6 — IA como Acelerador, No como Sustituto**  
La IA genera bajo supervisión. El desarrollador revisa, entiende y se responsabiliza.

**P7 — Aislamiento de Cambios**  
Nunca se trabaja sobre ramas maestras (`main` o `develop`). Todo cambio nace en `feature/DSW-NNN-*` o `fix/DSW-NNN-*`.

**P8 — Observabilidad por Defecto**  
Manejo exhaustivo de errores en Go. Se prohíbe ignorar errores (`_ = err`) y el uso de `panic` en producción. Logs estructurados claros.

**P9 — YAGNI: El Mejor Código es el que No se Escribe**  
No construir funcionalidades que no figuren en la especificación activa.

---

## III. Límites de Modificación de la IA

- Máximo 3 archivos modificados por paso de cambio de IA.
- Máximo 100 líneas nuevas por paso.
- Edición quirúrgica exclusivamente (diff-only). Si un fichero requiere modificar > 50 líneas, se divide en pasos.
- No reescribir ficheros enteros sin motivo justificado.
