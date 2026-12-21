# Tech Stack: Go + Fyne (DeckSweep)

## Estándares de Código Go

- **Versión de Go:** 1.22 o superior.
- **Formateo:** Estricto según `go fmt`.
- **Manejo de Errores:**
  - Los errores siempre se propagan o se tratan: `if err != nil { return fmt.Errorf("context: %w", err) }`.
  - Prohibido `_ = err` silencioso.
  - Prohibido `panic()` en lógica de negocio.
- **Concurrencia:**
  - Usar goroutines y canales para tareas de I/O de disco (escaneo de carpetas grandes) y llamadas HTTP.
  - Asegurar la no existencia de carreras (`go test -race`).
- **Separación UI / Lógica:**
  - Los paquetes de dominio (`pkg/steam`, `pkg/scanner`, `pkg/cleaner`, `pkg/steamapi`) no deben importar `fyne.io/fyne/v2`.
  - La capa `pkg/ui` orquesta la vista y consume el dominio enviando eventos a través del bucle principal de Fyne (`fyne.Do` o callbacks de hilo).
