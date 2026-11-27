"""Imagen base reutilizable para proyectos en Modal (CPU y GPU).

Que incluye:
- Base Debian slim + Python 3.12, con curl, ca-certificates y gcc.
- El fix de almacenamiento (link2copy): los Volumes de Modal son
  filesystems de red sin soporte de hard links. Programas que crean
  snapshots con link() (por ejemplo neo-tts/Piper) fallan con EPERM.
  Este shim LD_PRELOAD intercepta link()/linkat() y copia el archivo
  cuando el filesystem rechaza el hard link. Ver link_shim.c.
- Presets de GPU y CPU con precios (verificados en nov 2026).
- Reglas de puertos y proxy nginx (ver APP_PORT/PROXY_PORT y
  run_web_server()): Modal no lee el puerto de tu app, hay que
  declararlo en @modal.web_server(port=...); si tu app solo escucha
  en 127.0.0.1, va detras del proxy nginx en 0.0.0.0.

Uso en otro proyecto (copia esta carpeta junto a tu app o importala):
    import modal_base_image as base

    app = modal.App("mi-proyecto")

    @app.function(image=base.base_image())
    def tarea_cpu():
        ...

    @app.function(image=base.base_image(),
                  gpu=base.GPU_PRESETS["L4"]["gpu"])
    def tarea_gpu():
        ...

Para paquetes extra del sistema o de Python:
    imagen = base.base_image(
        extra_apt=["ffmpeg"],
        extra_pip=["torch"],
    )

El LD_PRELOAD del fix se activa solo en la imagen (no hay que ponerlo
en cada funcion). Si tu binario es 100% estatico, LD_PRELOAD se ignora
y el fix no aplica: en ese caso el workaround es `cp` manual.
"""

import os
import subprocess
from pathlib import Path

import modal

_BASE_DIR = Path(__file__).parent

# Ruta del .so del fix dentro de la imagen (la define base_image()).
LINK2COPY_SO = "/usr/local/lib/link2copy.so"
LINK2COPY_SRC = "/usr/local/src/link_shim.c"

# Puertos (ver README, seccion Puertos, para el por que).
# Muchas apps (neo-tts, Gradio) solo escuchan en 127.0.0.1 y no dejan
# cambiarlo: van en el puerto interno y Modal ve el proxy en 0.0.0.0.
APP_PORT = 8897  # puerto interno de la app (127.0.0.1)
PROXY_PORT = 8080  # puerto que ve Modal (nginx en 0.0.0.0:8080)

# Presets de GPU: nombre -> GPU de Modal, VRAM (GB) y $/h SOLO la GPU.
# Precios de modal.com/pricing, verificados en nov 2026. El total por
# hora suma CPU + RAM (ver CPU_PRESETS y costo_total_hora()).
GPU_PRESETS = {
    "T4": {"gpu": "T4", "vram_gb": 16, "usd_hora": 0.59},
    "L4": {"gpu": "L4", "vram_gb": 24, "usd_hora": 0.80},
    "A10": {"gpu": "A10", "vram_gb": 24, "usd_hora": 1.10},
    "L40S": {"gpu": "L40S", "vram_gb": 48, "usd_hora": 1.95},
    "A100-40GB": {"gpu": "A100-40GB", "vram_gb": 40, "usd_hora": 2.10},
    "A100-80GB": {"gpu": "A100-80GB", "vram_gb": 80, "usd_hora": 2.50},
    "H100": {"gpu": "H100", "vram_gb": 80, "usd_hora": 3.95},
}

# Presets de CPU: nombre -> vCPUs, RAM (MiB) y $/h aprox.
# Referencia verificada: 4 CPU + 16 GiB = $0.32/h (de los totales de
# Neo-TTS/Qwen en Modal). El resto se calcula proporcional a eso.
CPU_PRESETS = {
    "cpu-1": {"cpu": 1, "memory": 2048, "usd_hora": 0.07},
    "cpu-2": {"cpu": 2, "memory": 4096, "usd_hora": 0.13},
    "cpu-4": {"cpu": 4, "memory": 8192, "usd_hora": 0.26},
    "cpu-4-16": {"cpu": 4, "memory": 16384, "usd_hora": 0.32},
    "cpu-8": {"cpu": 8, "memory": 32768, "usd_hora": 0.64},
}

DEFAULT_CPU_PRESET = "cpu-4-16"


def costo_total_hora(gpu_preset: str | None = None,
                     cpu_preset: str = DEFAULT_CPU_PRESET) -> float:
    """Costo total aprox. en $/h (GPU + CPU + RAM) para un preset."""
    total = CPU_PRESETS[cpu_preset]["usd_hora"]
    if gpu_preset is not None:
        total += GPU_PRESETS[gpu_preset]["usd_hora"]
    return round(total, 2)


def base_image(python_version: str = "3.12",
               extra_apt: list[str] | None = None,
               extra_pip: list[str] | None = None) -> modal.Image:
    """Imagen base con el fix de almacenamiento incluido.

    La imagen compila link_shim.c a link2copy.so (gcc) y activa el
    shim con LD_PRELOAD, asi que cualquier funcion que use esta imagen
    ya tiene el fix sin hacer nada mas. Funciona igual para CPU y GPU:
    la GPU se elige por funcion (parametro gpu=), no en la imagen.
    """
    img = modal.Image.debian_slim(python_version=python_version)
    img = img.apt_install("curl", "ca-certificates", "gcc", "nginx",
                          *(extra_apt or []))
    if extra_pip:
        img = img.pip_install(*extra_pip)
    img = (
        img.add_local_file(str(_BASE_DIR / "link_shim.c"),
                           LINK2COPY_SRC, copy=True)
        .run_commands(
            f"gcc -shared -fPIC -O2 -o {LINK2COPY_SO} {LINK2COPY_SRC} -ldl",
            f"ls -l {LINK2COPY_SO}",
        )
        .env({"LD_PRELOAD": LINK2COPY_SO})
    )
    return img


def nginx_proxy_config(app_port: int = APP_PORT,
                       proxy_port: int = PROXY_PORT) -> str:
    """Config de nginx: proxy HTTP en 0.0.0.0:proxy_port -> 127.0.0.1:app_port.

    Reescribe Origin/Referer al origen local: algunas apps (neo-tts,
    Gradio) pinchan su origen a 127.0.0.1 y rechazan las acciones
    (POST/websocket) que llegan con Origin https://...modal.run
    ("Origen rechazado"). Pasa el dominio de Modal en X-Forwarded-Host
    y soporta websocket (Upgrade/Connection). Un proxy TCP (socat) no
    sirve para esto porque reenvia los headers tal cual.
    """
    return f"""events {{}}
http {{
    access_log /tmp/nginx-access.log;
    error_log /tmp/nginx-error.log;
    server {{
        listen {proxy_port};
        location / {{
            proxy_pass http://127.0.0.1:{app_port};
            proxy_http_version 1.1;
            proxy_set_header Upgrade $http_upgrade;
            proxy_set_header Connection "upgrade";
            proxy_set_header Host 127.0.0.1:{app_port};
            proxy_set_header X-Forwarded-Host $host;
            proxy_set_header X-Forwarded-Proto $scheme;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header Origin http://127.0.0.1:{app_port};
            proxy_set_header Referer http://127.0.0.1:{app_port}/;
            proxy_read_timeout 86400;
            proxy_send_timeout 86400;
        }}
    }}
}}
"""


def run_web_server(app_cmd: list[str], app_port: int = APP_PORT,
                   proxy_port: int = PROXY_PORT,
                   conf_path: str = "/tmp/nginx-base.conf",
                   env: dict | None = None):
    """Arranca una app web que solo escucha en 127.0.0.1 detras del proxy nginx.

    app_cmd es el comando que levanta tu app en 127.0.0.1:app_port
    (por ejemplo ["python3", "-m", "http.server", "8897", "--bind",
    "127.0.0.1"]). Esta funcion lanza nginx (0.0.0.0:proxy_port) y tu
    app, y retorna INMEDIATAMENTE: es el contrato de @modal.web_server,
    Modal sondea el puerto hasta startup_timeout. Usala asi:

        @app.function(image=base.base_image())
        @modal.web_server(port=base.PROXY_PORT, startup_timeout=300)
        def serve():
            return base.run_web_server([...])
    """
    runtime_env = dict(os.environ)
    if env:
        runtime_env.update(env)
    conf = nginx_proxy_config(app_port=app_port, proxy_port=proxy_port)
    with open(conf_path, "w", encoding="utf-8") as f:
        f.write(conf)
    print(f"Proxy nginx en 0.0.0.0:{proxy_port} -> 127.0.0.1:{app_port} "
          f"(Origin reescrito a 127.0.0.1:{app_port})", flush=True)
    subprocess.Popen(["nginx", "-c", conf_path, "-g", "daemon off;"],
                     env=runtime_env)
    subprocess.Popen(app_cmd, env=runtime_env)

# Volumes en Modal: montaje con symlink (ver README, seccion "Volumes").
# Modal monta cada Volume como symlink:
#     /kaggle/working -> /__modal/volumes/vo-<id>
# y convertirlo en directorio real es inviable: el symlink lo crea el
# runtime de Modal y el bind-mount esta prohibido (sin CAP_SYS_ADMIN,
# verificado 2026-11-24: "mount: permission denied"). Cualquier chequeo
# que resuelva symlinks y exija que el destino siga dentro de la ruta
# literal (por ejemplo, el path() de kaggle-mcp) rechazara todo el
# arbol. La forma correcta es resolver la raiz y aceptar su destino
# como raiz autorizada (ver authorizedRoots() en kaggle-mcp), o trabajar
# con la ruta resuelta que devuelve resolve_volume_path().
def resolve_volume_path(path: str) -> str:
    """Ruta real (sin symlinks) de un punto de montaje de Volume.

    Fuera del contenedor devuelve la misma ruta; dentro de Modal
    resuelve /kaggle/working a /__modal/volumes/vo-<id>. Usala cuando
    tu app compare rutas despues de resolver symlinks.
    """
    return os.path.realpath(path)
