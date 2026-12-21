# Principios de Desarrollo — DeckSweep

Este documento detalla los 9 principios innegociables de la CONSTITUTION:

1. **Documentos como Fuente de Verdad:** Toda decisión de diseño y alcance se plasma en `docs/superpowers/specs/` y en `specs/DSW-NNN-*/`.
2. **Simplicidad sobre Complejidad:** Código limpio, tipado estricto y funciones directas en Go. Sin sobreingeniería.
3. **Todo Cambio es Testeable:** Cobertura de tests unitarios usando `testing` estándar de Go y `testify/assert`.
4. **Auditoría Total:** Registro de cierres de tareas en `tracing/tasks/`.
5. **Seguridad por Defecto:** Nunca eliminar rutas sin sanitización con `filepath.Clean` y verificación de prefijo de directorio.
6. **IA como Acelerador:** El desarrollador mantiene el control de la arquitectura.
7. **Aislamiento de Cambios:** Flujo Git estándar: `feature/DSW-NNN-*` -> `develop`.
8. **Observabilidad por Defecto:** Errores envueltos con contexto (`fmt.Errorf("...: %w", err)`).
9. **YAGNI:** Implementar únicamente lo que pide la tarea actual.
