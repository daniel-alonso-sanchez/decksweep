# Diseño del Sistema: Navegación por Teclado y Gamepad (Steam Deck) — DSW-011

**Nombre del Proyecto:** DeckSweep — Gamepad & Keyboard Navigation  
**Código de Tarea:** DSW-011  
**Objetivo:** Permitir el control y navegación completos de las listas de juegos mediante la cruceta/stick (flechas Arriba/Abajo) y selección de casillas con el botón A (Enter / Espacio) para una experiencia óptima en Steam Deck y dispositivos portátiles.

---

## 1. Contexto e Intención

DeckSweep está diseñado principalmente para usuarios de Steam Deck (SteamOS) y sistemas de escritorio. Hasta ahora, la interacción con las tablas de juegos (`GameTable` en las pestañas de Shaders y Compatdata) depende del ratón o de la pantalla táctil para seleccionar elementos o pulsar checkboxes.

En la Steam Deck, el perfil estándar de Steam Input mapea la cruceta (D-pad) y el stick analógico izquierdo a las teclas de dirección del teclado (`KeyUp`, `KeyDown`), y el botón frontal **A** a `KeyReturn` (Enter) o `KeySpace` (Espacio).

La intención de esta mejora es hacer que DeckSweep sea 100% controlable desde los mandos físicos de la consola:
- Poder subir y bajar por la lista de juegos de forma fluida.
- Tener un foco visual evidente en la fila activa.
- Marcar y desmarcar el checkbox de la fila activa con una sola pulsación del botón A.
- Mantener la vista centrada en el elemento enfocado mediante scroll automático.

---

## 2. Objetivos, No-Objetivos y Anti-Objetivos

### Objetivos
- **Navegación Vertical por Teclado/Gamepad:** Soporte para flechas Arriba (`KeyUp`) y Abajo (`KeyDown`) para cambiar el elemento enfocado en la tabla visible.
- **Scroll Automático:** Desplazar la vista (`List.ScrollTo(id)`) automáticamente para asegurar que el elemento enfocado siempre esté visible en pantalla.
- **Conmutación con Botón A:** Al presionar `KeyReturn` o `KeySpace`, conmutar el estado del checkbox (`IsSelected = !IsSelected`) del elemento enfocado y actualizar inmediatamente los cálculos de espacio y botones de borrado.
- **Foco Visual Claro:** El elemento actualmente enfocado debe mostrar un resalte visual inequívoco (mediante la selección nativa de `widget.List` de Fyne y sincronización con el estado de la fila).
- **Límites Seguros:** Evitar desbordamientos de índice al llegar al inicio (0) o final de la lista, o cuando la lista está vacía tras aplicar un filtro.
- **Convivencia con Buscador:** La navegación con flechas y selección no debe interferir de manera anómala cuando el usuario está escribiendo activamente en la barra de búsqueda de texto.
- **Cero Dependencias Externas Adicionales:** Implementar el soporte aprovechando el sistema de eventos de lienzo (`Canvas().SetOnTypedKey` o manejadores de foco de Fyne), sin librerías CGO ni acceso directo a `/dev/input/event*`, garantizando máxima portabilidad.

### No-Objetivos
- No se implementa lectura de hardware de gamepad nativa de bajo nivel (libevdev / SDL / raw USB): Steam Input ya traduce el mando a eventos de teclado/ratón estándar con latencia nula en SteamOS.
- No se añade una interfaz gráfica de remapeo de teclas dentro de DeckSweep (los usuarios de Steam Deck pueden remapear directamente desde la interfaz de SteamOS).
- No se implementa navegación compleja en 2D por todos los botones de la ventana en esta primera fase; el foco principal es la lista de juegos y su selección.

### Anti-Objetivos
- **No romper la interacción táctil/ratón existente:** El usuario debe poder seguir pulsando directamente las casillas o haciendo clic con el ratón/pantalla táctil exactamente como antes.
- **No introducir estados inconsistentes:** El índice enfocado debe actualizarse coherentemente cuando se aplica un filtro de texto o cuando cambian los datos de la biblioteca.

---

## 3. Decisiones de Arquitectura y Diseño Técnico

### 3.1. Estado de Selección en `GameTable`
- `GameTable` mantendrá un campo `FocusedIndex int` (inicializado a `0` si hay elementos, o `-1` si está vacía).
- Métodos públicos en `GameTable`:
  - `FocusNext()`: Incrementa `FocusedIndex` sin pasar de `len(FilteredItems)-1`. Llama a `List.Select(FocusedIndex)` y `List.ScrollTo(FocusedIndex)`.
  - `FocusPrevious()`: Decrementa `FocusedIndex` sin bajar de `0`. Llama a `List.Select(FocusedIndex)` y `List.ScrollTo(FocusedIndex)`.
  - `ToggleFocusedSelection()`: Invierte `FilteredItems[FocusedIndex].IsSelected`, sincroniza con `Items`, refresca la fila/lista y dispara `OnSelection()`.
  - `ResetFocus()`: Ajusta `FocusedIndex` a `0` (o `-1` si no hay elementos) al filtrar o actualizar items (`SetItems`, `ApplyFilter`).

### 3.2. Captura de Eventos en `DashboardView`
- `DashboardView` configurará en la ventana (`w.Canvas().SetOnTypedKey`) la escucha global de teclas:
  - Si la tecla es `fyne.KeyUp`: invoca `ActiveTable().FocusPrevious()`.
  - Si la tecla es `fyne.KeyDown`: invoca `ActiveTable().FocusNext()`.
  - Si la tecla es `fyne.KeyReturn` o `fyne.KeySpace`: invoca `ActiveTable().ToggleFocusedSelection()`.
  - Si la tecla es `fyne.KeyTab`: opcionalmente permite alternar entre la pestaña de Shaders y Compatdata (o cambiar entre controles).
- `ActiveTable()` retorna `ShaderTable` o `CompatTable` según la pestaña activa en `AppTabs`.

---

## 4. Gobernanza y Plan de Pruebas (TDD)

- Pruebas unitarias en `pkg/ui/game_table_test.go`:
  - Test de `FocusNext` y `FocusPrevious` con límites y listas vacías.
  - Test de `ToggleFocusedSelection` verificando que invierte el flag `IsSelected` y dispara el callback de cálculo.
  - Test de reajuste de foco al aplicar filtros (`ApplyFilter`).
- Pruebas de integración en `test/governance_test.go` o `pkg/ui/` validando que la estructura cumple con las directrices del proyecto.
- Tarea formal: `specs/DSW-011-gamepad-navigation/` (spec.md, plan.md, tareas.md) y cierre en `tracing/tasks/DSW-011_closure.md`.
