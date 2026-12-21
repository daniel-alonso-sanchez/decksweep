# Spec DSW-001 — Project Scaffolding & AI Governance Setup

## 1. Contexto y Objetivo
Establecer la estructura base del proyecto DeckSweep en Go, configurando el módulo Go oficial y los 3 niveles del modelo de gobernanza de IA adaptado (Normativo, Ejecutable y Prompt).

## 2. Requisitos Funcionales
- **RF-1:** Módulo Go inicializado con el path `github.com/daniel-alonso-sanchez/decksweep`.
- **RF-2:** Documentos normativos presentes: `CONSTITUTION.md`, `core/principles.md`, `core/process.md`.
- **RF-3:** Guardrails ejecutables configurados en `guardrails.yaml` con prefijo de proyecto `DSW`.
- **RF-4:** Directorios de plantillas en `specs/_templates/` y directorios de trazabilidad en `tracing/`.

## 3. Criterios de Aceptación
- [x] **CA-1:** `go.mod` existe y es válido sintácticamente.
- [x] **CA-2:** `guardrails.yaml` declara `task_prefix: DSW` y hereda de `core/guardrails-base.yaml`.
- [x] **CA-3:** Test automatizado en `test/governance_test.go` valida la presencia y consistencia de los guardrails y el módulo.
