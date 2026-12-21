# Spec DSW-005 — Motor de Borrado Físico Seguro

## 1. Contexto y Objetivo
Proporcionar un motor de borrado definitivo para carpetas de `shadercache` y `compatdata` con validación estricta contra ataques de path traversal y recálculo acumulado del espacio liberado en disco.

## 2. Requisitos Funcionales
- **RF-1:** Validación rigurosa de rutas (`ValidateItemPath`) asegurando que el directorio a eliminar coincida con el AppID y se encuentre estrictamente dentro de `steamapps/shadercache` o `steamapps/compatdata`.
- **RF-2:** Rechazo absoluto de rutas fuera de los límites de Steam (raíz `/`, directorios de juegos en `common/`, etc.).
- **RF-3:** Eliminación física permanente mediante `os.RemoveAll`.
- **RF-4:** Generación de `DeletionReport` con detalle de elementos borrados, errores y bytes recuperados.

## 3. Criterios de Aceptación
- [x] **CA-1:** Los intentos de path traversal son rechazados con error de validación explícito.
- [x] **CA-2:** La eliminación física libera el espacio y calcula con precisión los bytes recuperados.
- [x] **CA-3:** Las pruebas pasan con `-race`.
