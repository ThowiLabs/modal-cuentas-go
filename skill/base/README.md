# modal-base-image

Imagen base reutilizable para proyectos en Modal (CPU y GPU), con el
fix de almacenamiento para los Volumes incluido.

## Para qué sirve

Si vas a crear un proyecto nuevo en Modal (tú o otra IA), copia esta
carpeta junto a tu app e importa la imagen base en vez de definir una
desde cero. Ya trae resuelto el problema de los hard links en los
Volumes y una lista de presets de GPU y CPU (sin precios: cambian,
consúltalos en vivo en modal.com/pricing).

## El problema del almacenamiento (el fix)

Los Volumes de Modal son filesystems de red y NO soportan hard links.
Programas que crean snapshots con `link()` (por ejemplo neo-tts/Piper
al crear `voice-snapshot.ckpt`) fallan con:

    filesystem error: cannot create hard link: Operation not permitted

El fix es `link_shim.c` (compilado a `link2copy.so`): un shim LD_PRELOAD
que intercepta `link()` y `linkat()`. Primero intenta el hard link real;
si el filesystem lo rechaza (EPERM, EOPNOTSUPP, EXDEV o EINVAL), copia
el archivo en su lugar. El resultado es el mismo archivo con otro
nombre; solo se pierde que ambos nombres compartan el mismo inodo
(un snapshot no necesita eso).

La imagen base ya compila el shim con gcc y lo activa con LD_PRELOAD,
así que cualquier función que use la imagen ya tiene el fix sin hacer
nada más.

Límites:
- Si el binario es 100% estático, LD_PRELOAD se ignora en silencio y
  el fix no aplica. En ese caso el workaround es `cp` manual.
- La copia duplica el espacio en disco (un snapshot ocupa lo mismo
  que el checkpoint original).

Origen: nace del proyecto Neo-TTS Studio,
donde el error aparecía al crear el snapshot de voz. Probado en
producción en Modal (deploy del 2026-11-24, GPU T4).

## Archivos

- `modal_base_image.py`: la librería. Define `base_image()`,
  `GPU_PRESETS`, `CPU_PRESETS` y `costo_total_hora()`.
- `link_shim.c`: el código C del fix (se compila dentro de la imagen).
- `ejemplo.py`: app de ejemplo con una función CPU, una GPU y la
  prueba del fix.
- `README.md`: este archivo.

## Uso

```python
import modal
import modal_base_image as base

app = modal.App("mi-proyecto")

@app.function(image=base.base_image())
def tarea_cpu():
    ...

@app.function(image=base.base_image(),
              gpu=base.GPU_PRESETS["L4"]["gpu"])
def tarea_gpu():
    ...
```

Para paquetes extra del sistema o de Python:

```python
imagen = base.base_image(
    extra_apt=["ffmpeg"],
    extra_pip=["torch"],
)
```

La GPU se elige por función (`gpu=`), no en la imagen: la misma
imagen sirve para CPU y para GPU.

## Puertos: las reglas que aprendimos (a la mala, con Neo-TTS)

1. **Modal NO lee el puerto de tu app.** El puerto se declara en
   `@modal.web_server(port=...)`. Si tu app escucha en otro puerto,
   Modal no la ve.
2. **La app debe escuchar en 0.0.0.0** (o detrás de un proxy en
   0.0.0.0). Muchas apps (neo-tts, Gradio) solo escuchan en
   127.0.0.1 y no dejan cambiarlo: el health check de Modal falla
   aunque la app esté corriendo (en los logs se ve
   `Running on local URL: http://127.0.0.1:8897` y aún así no abre).
3. **Si tu app solo escucha en 127.0.0.1, usa el proxy nginx.**
   `run_web_server()` levanta nginx en 0.0.0.0:8080 y tu app en
   127.0.0.1:8897. El puerto que se declara en `@modal.web_server`
   es el del proxy (8080), no el de la app (8897).
4. **Si la app pincha su origen, hay que reescribirlo.** neo-tts
   fija su origen a `http://127.0.0.1:8897` y rechaza las acciones
   (POST/websocket) que llegan con `Origin https://...modal.run`
   ("Origen rechazado"). El proxy nginx reescribe `Origin`/`Referer`
   a `http://127.0.0.1:8897` y pasa el dominio de Modal en
   `X-Forwarded-Host`. Un proxy TCP (socat) NO sirve para esto
   porque reenvía los headers tal cual.
5. **La función web_server debe retornar inmediatamente** después de
   lanzar los procesos (Popen). Modal sondea el puerto hasta
   `startup_timeout` (pon 300-600 s, el arranque en frío tarda).
6. **Websocket:** el proxy debe pasar `Upgrade`/`Connection`, si no
   las acciones en vivo fallan aunque la página cargue.
7. **Si tu app sí acepta `--host 0.0.0.0`**, úsalo directo con
   `@modal.web_server(port=<tu-puerto>)` y no necesitas el proxy.

Ejemplo (ver `ejemplo.py`, `ejemplo_web`):

```python
@app.function(image=base.base_image())
@modal.web_server(port=base.PROXY_PORT, startup_timeout=300)
def serve():
    return base.run_web_server(
        ["python3", "-m", "http.server", str(base.APP_PORT),
         "--bind", "127.0.0.1"],
    )
```

## Volumes: el montaje es un symlink (no un directorio real)

Verificado 2026-11-24 dentro de un contenedor vivo de Modal:

    /kaggle/working -> /__modal/volumes/vo-<id>

Modal monta cada Volume como **symlink** al almacenamiento real, y
convertirlo en directorio real es inviable: el symlink lo crea el
runtime de Modal y el bind-mount esta prohibido en el contenedor
(sin CAP_SYS_ADMIN; `mount --bind` da "permission denied").

Consecuencia: cualquier chequeo que resuelva symlinks
(`filepath.EvalSymlinks`, `os.path.realpath`) y exija que el destino
siga dentro de la ruta literal rechazara **todo el arbol**. Eso es lo
que le paso a kaggle-mcp: su `path()` rechazaba cada `exec`,
`read_file`, `write_file` y `list_dir` sobre `/kaggle/working` con
"enlace simbolico fuera del ambito autorizado", aunque el Volume
estaba montado correctamente.

La forma correcta no es montar el Volume "directo" (Modal no lo
permite), sino **resolver la raiz y aceptar su destino como raiz
autorizada**:

- En Python: `base.resolve_volume_path("/kaggle/working")` devuelve
  la ruta real (`/__modal/volumes/vo-<id>`).
- En Go (ver el parche local de kaggle-mcp en
  `upstream/internal/mcp/server.go`, `authorizedRoots()`): se acepta
  tanto la ruta literal como su destino resuelto, y el directorio
  privado `.kagmcp` se comprueba contra ambas formas, para no abrir
  un agujero al resolver.
- Ojo: un symlink **dentro** del arbol que apunte fuera de ambas
  raices sigue rechazado; solo se acepta el destino de la propia
  raiz del Volume.

`file_download_link` de kaggle-mcp NO se parcheo a proposito: su
regla "no se admiten symlinks" es un control de seguridad para
enlaces publicos, y no hace falta para trabajar proyectos.

## Presets de GPU

| GPU | VRAM |
|-----|------|
| T4 | 16 GB |
| L4 | 24 GB |
| A10 | 24 GB |
| L40S | 48 GB |
| A100 40 GB | 40 GB |
| A100 80 GB | 80 GB |
| H100 | 80 GB |

Los precios cambian: consúltalos en vivo en modal.com/pricing antes de presupuestar. El total por hora es la GPU más la CPU y la RAM del preset.

Recomendación: L4 es la mejor relación calidad/precio para modelos
de ~13 GB; L40S si necesitas 48 GB de VRAM; T4 para pruebas baratas.

## Presets de CPU

| Preset | vCPU | RAM |
|--------|------|-----|
| cpu-1 | 1 | 2 GiB |
| cpu-2 | 2 | 4 GiB |
| cpu-4 | 4 | 8 GiB |
| cpu-4-16 | 4 | 16 GiB |
| cpu-8 | 8 | 32 GiB |

Los precios de CPU y RAM también cambian: consúltalos en vivo en modal.com/pricing antes de presupuestar.

Para una función CPU: `cpu=base.CPU_PRESETS["cpu-4"]["cpu"]` y
`memory=base.CPU_PRESETS["cpu-4"]["memory"]`.

## Probar el fix

```bash
modal deploy ejemplo.py
modal run ejemplo.py::verificar_fix
```

Si el fix actúa, la salida dice `OK (copia (el fix actuo))`. Sin el
fix, `os.link()` fallaría con EPERM en el Volume.

## Extender la base

- Para un proyecto con CUDA (llama.cpp, etc.), la base debe ser una
  imagen con CUDA, por ejemplo
  `modal.Image.from_registry("nvidia/cuda:12.8.0-devel-ubuntu24.04")`,
  y añadirle el mismo shim (add_local_file + gcc + LD_PRELOAD).
- El `copy=True` en `add_local_file` es obligatorio: sin él, el
  archivo se añade al arrancar el contenedor y `run_commands` no lo
  ve (el build falla).
