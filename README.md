# DeckSweep 🧹

**DeckSweep** es una herramienta de escritorio ligera, rápida y nativa escrita en **Go + Fyne** para escanear, visualizar y limpiar de forma permanente los gigabytes residuales de **Shader Cache** (`shadercache`) y **Prefijos de Proton** (`compatdata`) en la **Steam Deck (SteamOS)**, distribuciones Linux y Windows.

---

## Características Principales

- **Detección Automática de Bibliotecas:** Lee automáticamente el archivo `libraryfolders.vdf` para descubrir tanto el almacenamiento interno como tarjetas MicroSD montadas y discos secundarios.
- **Detección de Huérfanos Cross-Library:** Agrega todas las bibliotecas de Steam en un catálogo global para garantizar que los juegos instalados en la tarjeta MicroSD nunca se confundan con huérfanos en el almacenamiento interno.
- **Resolución Automática de Títulos:** Identifica el nombre real del juego mediante los archivos locales `appmanifest_*.acf` y consulta la API oficial pública de Valve para juegos desinstalados (huérfanos), cacheando los resultados en disco (`~/.cache/decksweep/appnames.json`).
- **Aislamiento Total por Pestañas:**
  - **⚡ Shader Cache:** Limpieza rápida y 100% segura.
  - **🍷 Compatdata (Prefijos Proton):** Aislado en su propia pestaña con aviso de advertencia para proteger posibles partidas guardadas locales sin Steam Cloud.
- **Acción Rápida «Marcar solo huérfanos»:** Selecciona de un clic únicamente los datos de juegos ya desinstalados, excluyendo juegos activos y accesos directos no-Steam.
- **Barra de Almacenamiento Gráfica:** Representación segmentada del espacio en disco al estilo de SteamOS.
- **Cero Dependencias Pesadas:** Binario nativo único compilado en Go; no requiere Electron, NodeJS, Python ni Java.

---

## Compilación y Ejecución

### Requisitos
- Go 1.22 o superior
- Compilador C (GCC) y cabeceras OpenGL/X11 (habitualmente preinstalados en sistemas de escritorio).

### Compilar
```bash
./scripts/build.sh
```
El binario ejecutable quedará generado en `bin/decksweep`.

### Ejecutar
```bash
./bin/decksweep
```

---

## Uso en Steam Deck (SteamOS)

1. Cambia al **Modo Escritorio** en tu Steam Deck.
2. Copia el binario `decksweep` a tu consola (por ejemplo en `~/Desktop` o `/home/deck/bin/decksweep`).
3. Dale permisos de ejecución:
   ```bash
   chmod +x decksweep
   ```
4. Haz doble clic para ejecutarlo, o añádelo a Steam como juego no-Steam para lanzarlo directamente desde el Modo Juego (Gaming Mode).

---

## Arquitectura del Proyecto

```
decksweep/
├── cmd/
│   └── decksweep/         # Punto de entrada de la aplicación
├── pkg/
│   ├── steam/             # Detección de bibliotecas, parsing VDF y ACF
│   ├── scanner/           # Escaneo concurrente de almacenamiento y clasificación
│   ├── steamapi/          # Cliente API pública de Valve y caché local JSON
│   ├── cleaner/           # Motor de borrado seguro con validación de rutas
│   └── ui/                # Interfaz Fyne (tema Steam Deck, barra y tablas)
├── specs/                 # Especificaciones y planes de cada tarea (DSW-NNN)
├── tracing/               # Registro inmutable de auditoría y cierres
└── test/                  # Pruebas de integración E2E y de gobernanza
```

---

## Modelo de Gobernanza de IA

El desarrollo de DeckSweep sigue un modelo estricto de gobernanza asistida por IA:
- **`CONSTITUTION.md`**: Los 9 principios innegociables del proyecto.
- **`guardrails.yaml`**: Reglas ejecutables y límites por cambio (prefijo `DSW`).
- **`system-guardrails.md`**: Guías inyectables para agentes de código.
