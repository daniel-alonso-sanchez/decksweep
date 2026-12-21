# Plan DSW-004 — API Remota de Steam y Caché Local

## Resumen
Implementación del cliente HTTP de Steam Store en `pkg/steamapi` con caché atómica basada en JSON.

## Ficheros afectados
- `pkg/steamapi/cache.go`
- `pkg/steamapi/client.go`
- `pkg/steamapi/cache_test.go`
- `pkg/steamapi/client_test.go`

## Pasos (Checklist TDD)
- [x] Test de caché JSON (RED).
- [x] Implementación `JSONTitleCache` (GREEN).
- [x] Test de cliente API con `httptest.Server` (RED).
- [x] Implementación `SteamAPIClient` y resolución concurrente (GREEN).
- [x] Verificación completa con `go test -v -race ./pkg/steamapi/...`.
- [x] Generar documento de cierre `tracing/tasks/DSW-004_closure.md`.
