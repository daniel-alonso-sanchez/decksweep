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

También es posible compilar inyectando metadatos de versión mediante `-ldflags`:
```bash
go build -ldflags="-s -w -X main.Version=v1.0.0 -X main.Commit=$(git rev-parse --short HEAD) -X main.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o bin/decksweep ./cmd/decksweep
```

### Ejecutar
```bash
./bin/decksweep
```

Para consultar los metadatos de versión y compilación sin inicializar el entorno gráfico:
```bash
./bin/decksweep --version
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

## CI/CD, Releases y Distribución Multiplataforma

### Pipeline de Integración Continua (CI)
El repositorio cuenta con integración continua automatizada mediante **GitHub Actions** (`.github/workflows/ci.yml`):
- **Triggers:** Pull Requests hacia `main` o `develop`, y pushes directos a `develop`.
- **Suite de Pruebas:** Ejecuta `go test -v -race ./...` con detección de condiciones de carrera en Linux (`ubuntu-latest`).
- **Matriz de Compilación Cruzada:** Verifica la compilación limpia sin advertencias en entornos nativos:
  - Linux (`ubuntu-latest`) con soporte gráfico OpenGL/X11.
  - Windows (`windows-latest`) con flags desacoplados de consola (`-H=windowsgui`).

### Versionado Semántico y Releases Automatizadas
El proceso de entrega continua (`.github/workflows/release.yml`) se dispara exclusivamente al realizar merge o push en la rama `main`:
- **Gating por Conventional Commits:** El flujo analiza el historial de commits recientes:
  - `fix:` incrementa la versión de parche (`PATCH`, v0.1.X).
  - `feat:` incrementa la versión menor (`MINOR`, v0.X.0).
  - `BREAKING CHANGE:` o `feat!:` / `fix!:` incrementa la versión mayor (`MAJOR`, vX.0.0).
  - Commits sin impacto funcional (`chore:`, `docs:`, `ci:`, etc.) son detectados y **omiten automáticamente la creación de tags y la publicación de releases**, evitando versiones vacías.
- **Etiquetado y Publicación:** Tras detectar un cambio que amerita bump, crea la etiqueta Git correspondiente y genera un nuevo **GitHub Release** con notas de cambios automáticas.

### Descarga de Binarios y Empaquetado
En cada release de GitHub se publican paquetes portables listos para descomprimir y ejecutar, sin dependencias externas:
- 🐧 **Linux / Steam Deck (SteamOS):** `decksweep-vX.Y.Z-linux-amd64.tar.gz`
  - Contiene el binario ejecutable `decksweep` optimizado (`-s -w`) y el acceso directo de escritorio `assets/decksweep.desktop`.
- 🪟 **Windows 64-bit:** `decksweep-vX.Y.Z-windows-amd64.zip`
  - Contiene `decksweep.exe` compilado con `-H=windowsgui` para arrancar directamente en modo GUI sin ventana de terminal secundaria.
- 🔒 **Integridad (`checksums.txt`):** Archivo con las sumas de verificación SHA256 para comprobar la autenticidad e integridad de las descargas..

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
