# Diseño del Sistema: DeckSweep (Steam Shader & Compatdata Cleaner)

**Nombre del Proyecto:** DeckSweep  
**Objetivo:** Limpiador ligero y nativo de Shader Cache y Compatdata para Steam Deck, Linux y Windows.

---

## 1. Contexto e Intención

En SteamOS (Steam Deck) y en sistemas de escritorio (Linux y Windows), Steam descarga y genera gigabytes de datos complementarios para cada juego:
- **`shadercache/<AppID>`:** Shaders precompilados (Vulkan/DXVK pipelines).
- **`compatdata/<AppID>`:** Prefijos de Proton/Wine con entornos Windows emulados (C: drive, dependencias DirectX/VC++).

Al desinstalar un juego, Steam con frecuencia deja intactas estas carpetas, provocando una acumulación «fantasma» de decenas de gigabytes en el disco interno o en tarjetas MicroSD.

La intención de este proyecto es construir una herramienta gráfica de escritorio **ligera, rápida, portátil y sin dependencias externas pesadas**, que permita a cualquier usuario identificar al instante el espacio consumido por shaders y prefijos Proton, distinguir juegos instalados de huérfanos, y eliminar lo que desee de forma definitiva para liberar espacio de almacenamiento.

---

## 2. Objetivos, No-Objetivos y Anti-Objetivos

### Objetivos
- **Autodetección transparente de librerías Steam:** Encontrar automáticamente todas las bibliotecas configuradas (disco interno, tarjetas MicroSD y particiones secundarias) leyendo `libraryfolders.vdf`.
- **Soporte multiplataforma prioritario:** Diseñado pensando en Steam Deck (SteamOS), pero compatible de forma nativa con distribuciones Linux tradicionales y Windows.
- **Identificación amigable de nombres de juegos:** Resolver el nombre real del juego asociado a cada carpeta numérica de AppID (tanto para juegos instalados como para huérfanos).
- **Separación estricta entre Shaders y Compatdata:** Mantener la gestión de shaders (100% segura) en una pestaña y la de prefijos Proton (riesgo de partidas locales sin Steam Cloud) en otra.
- **Visualización clara del almacenamiento:** Barra de uso de disco segmentada tipo Steam Deck para entender la proporción de espacio recuperable.
- **Acción rápida para huérfanos:** Botón para marcar de un solo clic todos los shaders de juegos que ya no están instalados.
- **Borrado definitivo y feedback inmediato:** Liberación física de espacio al instante con recálculo automático de la barra de disco.

### No-Objetivos
- No es una herramienta de ajustes de rendimiento del sistema (no altera configuración de swap, swappiness, trim ni TDP).
- No gestiona emuladores ni lanzadores no-Steam (Heroic, Lutris, etc.), aunque permite seleccionar carpetas manuales si siguen la convención de Steam.
- No sincroniza ni respalda partidas en la nube de forma autónoma.
- No crea enlaces simbólicos (symlinks) para mover shaders entre discos; su foco exclusivo es auditar y limpiar.

### Anti-Objetivos
- **Cero bloatware / Cero Electron:** No empaquetar navegadores web completos ni entornos pesados. La app debe abrir al instante y consumir muy poca memoria RAM (< 50 MB).
- **Sin instalaciones invasivas en SteamOS:** No requerir desactivar el modo de solo lectura del sistema (`steamos-readonly disable`) ni instalar paquetes mediante `pacman`.

---

## 3. Arquitectura y Tecnologías Decididas

- **Lenguaje:** Go (Golang) 1.22+.
- **Interfaz Gráfica:** **Fyne (v2)**.
  - Renderizado directo mediante OpenGL.
  - Compilación a un **binario único estático/autocontenido**.
  - En Linux/SteamOS: un simple archivo ejecutable que corre en modo escritorio (o añadido como juego no-Steam).
  - En Windows: un único `.exe`.
- **Registro Global de Aplicaciones (Detección de Huérfanos Precisa):**
  - En SteamOS (Steam Deck), Steam almacena habitualmente todo el `shadercache` y `compatdata` en el almacenamiento interno, incluso cuando el juego está instalado en la tarjeta MicroSD.
  - Por ello, el escáner implementa una agregación global (`InstalledAppRegistry`): un juego se considera *Instalado* si su `appmanifest_<appid>.acf` existe en **cualquiera** de las bibliotecas de Steam detectadas. Solo se clasifica como *Huérfano* si no existe en ninguna de ellas.
- **Resolución de Nombres (AppIDs):**
  - **Juegos oficiales instalados (Local):** Lectura directa y análisis del archivo `appmanifest_<appid>.acf` (formato KeyValues / VDF de Valve) presente en cualquier biblioteca detectada.
  - **Juegos oficiales huérfanos (Remoto):** Consulta HTTP a la API pública oficial de Valve:
    - `https://store.steampowered.com/api/appdetails?appids=<AppID>`
  - **Juegos No-Steam / Acceso Directo:** Para IDs sintéticos (juegos añadidos manualmente a Steam que no existen en la tienda oficial), se intentará resolver el nombre mediante `shortcuts.vdf` (si está disponible) o se etiquetarán como *«Juego No-Steam / ID Personalizado»*. Por seguridad, **nunca se auto-marcarán** al pulsar «Marcar solo huérfanos».
  - **Caché persistente local:** Guardado de nombres en JSON (`~/.cache/steam-shader-cleaner/appnames.json` en Linux o `%LOCALAPPDATA%\steam-shader-cleaner\appnames.json` en Windows) para garantizar funcionamiento offline y evitar peticiones repetidas.

---

## 4. Diseño Funcional y de Interfaz (Opción A: Vista Unificada)

### 4.1. Encabezado y Selección de Biblioteca
- **Selector Desplegable:** Muestra las bibliotecas encontradas automáticamente (ej. `Disco Interno [~/.local/share/Steam]`, `MicroSD [/run/media/...]`).
- **Botón «Examinar otra ruta...»:** Diálogo de selección de directorio para carpetas no estándar o discos externos.
- **Botón «Volver a escanear»:** Refresca el estado de disco y directorios.

### 4.2. Barra Gráfica de Almacenamiento
- Representación visual horizontal con segmentos proporcionales de colores:
  - Espacio ocupado por Juegos instalados (Azul).
  - Espacio ocupado por Shaders (Rojo/Rosa).
  - Espacio ocupado por Compatdata (Púrpura).
  - Espacio Libre en el volumen (Gris oscuro).
- Etiquetas numéricas indicando GB totales, libres y recuperables.

### 4.3. Pestañas Separadas con Ciclo de Vida Independiente
Cada pestaña mantiene su propio estado de casillas seleccionadas, su propio contador de espacio a liberar y su propio botón de borrado:
1. **Pestaña «Shader Cache» (Por defecto):**
   - Lista carpetas en `<libreria>/steamapps/shadercache/`.
   - Considerado 100% seguro de borrar en cualquier momento.
2. **Pestaña «Compatdata (Prefijos Proton)»:**
   - Lista carpetas en `<libreria>/steamapps/compatdata/`.
   - Muestra un banner informativo de advertencia: *«Atención: Algunos juegos sin Steam Cloud pueden guardar partidas en sus prefijos. Comprueba que no necesitas los datos antes de eliminarlos.»*
   - Las selecciones realizadas en esta pestaña **nunca se mezclan** con la de shaders; la acción de borrado solo afecta a los elementos seleccionados dentro de la pestaña visible.

### 4.4. Controles de Filtrado y Selección
- **«Marcar solo huérfanos»:** Selecciona automáticamente todas las filas cuyo estado sea *Desinstalado* (excluyendo automáticamente prefijos no-Steam o desconocidos por seguridad).
- **«Seleccionar todo» / «Deseleccionar todo»**.
- **Filtro de búsqueda por texto:** Búsqueda en tiempo real por nombre de juego o AppID.

### 4.5. Tabla de Juegos
Columnas:
1. `[x]` Casilla de selección.
2. **Nombre del juego** (con etiqueta visual destacada si es *[Huérfano]* o *[No-Steam]*).
3. **AppID** numérico.
4. **Estado:** *Instalado* (verde) o *Desinstalado* (ámbar).
5. **Tamaño:** Calculado recursivamente en GB o MB con 2 decimales.

### 4.6. Barra Inferior y Proceso de Borrado (Por Pestaña)
- Texto de resumen: *«X carpetas seleccionadas en esta sección (Y.Z GB a liberar)»*.
- Botón destacado: **«Eliminar seleccionados»**.
- **Modal de Confirmación:**
  - Lista de carpetas que van a ser destruidas.
  - Espacio exacto a liberar.
  - Si se está en la pestaña Compatdata, recordatorio expreso sobre partidas guardadas.
  - Botones: *«Cancelar»* y *«Eliminar definitivamente»*.
- **Borrado:** Eliminación física permanente (`os.RemoveAll`) en hilo en segundo plano con barra de progreso. Tras completarse, reescaneo automático.

---

## 5. Detección de Rutas por Plataforma

### SteamOS / Linux:
1. Nativo: `~/.local/share/Steam/steamapps/libraryfolders.vdf`
2. Flatpak: `~/.var/app/com.valvesoftware.Steam/.local/share/Steam/steamapps/libraryfolders.vdf`
3. Montajes estándar de tarjeta SD en Steam Deck: `/run/media/mmcblk0p1/steamapps/`

### Windows:
1. Registro de Windows: `HKCU\Software\Valve\Steam\SteamPath`
2. Rutas estándar: `C:\Program Files (x86)\Steam\steamapps\libraryfolders.vdf` y unidades lógicas descubiertas.

---

## 6. Decisiones que quedan a criterio del Desarrollador (Builder)
- Estructura interna de paquetes Go (ej. `pkg/steam`, `pkg/scanner`, `pkg/ui`).
- Algoritmo de cálculo de tamaño concurrente (uso de goroutines con `filepath.WalkDir` o canales para escanear directorios en paralelo y mantener la interfaz reactiva).
- Tema personalizado en Fyne para emular fielmente la paleta oscura de Steam Deck (`#1a1b26`, acentos azules y rojos).
