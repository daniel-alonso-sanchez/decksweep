# Spec DSW-011 — Navegación de Lista por Teclado y Gamepad (Steam Deck)

## 1. Contexto y Objetivo
Habilitar la navegación fluida y la selección de elementos en las listas de juegos (`GameTable`) usando la cruceta/stick (flechas Arriba/Abajo) y el botón frontal A (Enter / Espacio) de la Steam Deck, permitiendo operar la aplicación sin requerir pantalla táctil ni trackpads.

## 2. Requisitos Funcionales
- **RF-1:** Control de foco vertical en `GameTable` mediante `FocusNext()` y `FocusPrevious()`, con resalte visual y llamada a `ScrollTo()` para mantener la fila visible.
- **RF-2:** Conmutación de selección (`ToggleFocusedSelection`) en la fila con foco activo mediante las teclas `KeyReturn` o `KeySpace`, recalculando inmediatamente los contadores de espacio a liberar.
- **RF-3:** Protección de límites segura: navegación contenida entre `0` y `len-1`, y manejo elegante de listas vacías sin panics.
- **RF-4:** Restablecimiento automático de foco (`ResetFocus()`) al aplicar filtros o cargar nuevos elementos.
- **RF-5:** Enrutamiento centralizado de eventos de teclado en `DashboardView.HandleKeyEvent` hacia la tabla de la pestaña activa en pantalla.

## 3. Criterios de Aceptación
- [ ] **CA-1:** `GameTable` mantiene el índice enfocado correcto y permite navegar arriba y abajo de forma circular o delimitada.
- [ ] **CA-2:** La pulsación de Enter/Espacio conmuta `IsSelected` de la fila enfocada y notifica a `OnSelection`.
- [ ] **CA-3:** Las pruebas unitarias pasan limpiamente sin entorno gráfico y con `go test -race -v ./...`.
