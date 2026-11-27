"""Ejemplo de uso de modal-base-image.

Despliega con:  modal deploy ejemplo.py
Prueba el fix con:  modal run ejemplo.py::verificar_fix
"""

import modal

import modal_base_image as base

app = modal.App("base-image-ejemplo")

volumen = modal.Volume.from_name("base-image-ejemplo",
                                 create_if_missing=True)


@app.function(image=base.base_image(), volumes={"/datos": volumen})
def hola_cpu():
    """Ejemplo CPU: solo necesita la imagen base."""
    import os
    return f"Hola desde CPU. LD_PRELOAD={os.environ.get('LD_PRELOAD')}"


@app.function(image=base.base_image(),
              gpu=base.GPU_PRESETS["L4"]["gpu"],
              volumes={"/datos": volumen})
def hola_gpu():
    """Ejemplo GPU: misma imagen, la GPU se elige por funcion."""
    import os
    import subprocess
    nvidia = subprocess.run(["nvidia-smi", "--query-gpu=name",
                             "--format=csv,noheader"],
                            capture_output=True, text=True)
    nombre = nvidia.stdout.strip() or "sin nvidia-smi"
    return (f"Hola desde GPU: {nombre}. "
            f"LD_PRELOAD={os.environ.get('LD_PRELOAD')}")


@app.function(image=base.base_image(), volumes={"/datos": volumen})
def verificar_fix():
    """Prueba el fix de almacenamiento en el Volume.

    Los Volumes de Modal no soportan hard links: os.link() fallaria
    con EPERM sin el shim. Con el shim, el link se convierte en copia
    y os.link() devuelve OK. Se distingue por st_nlink: 2 = hard link
    real, 1 = copia (el fix actuo).
    """
    import os
    origen = "/datos/prueba-origen.txt"
    destino = "/datos/prueba-link.txt"
    with open(origen, "w") as f:
        f.write("contenido de prueba\n")
    try:
        os.link(origen, destino)
    except OSError as exc:
        return f"FALLO: os.link() dio {exc} (el fix no actuo)"
    with open(destino) as f:
        contenido = f.read()
    enlaces = os.stat(origen).st_nlink
    metodo = "hard link real" if enlaces == 2 else "copia (el fix actuo)"
    return f"OK ({metodo}): el destino dice {contenido!r}"


@app.function(image=base.base_image())
@modal.web_server(port=base.PROXY_PORT, startup_timeout=300)
def ejemplo_web():
    """Ejemplo web: http.server en 127.0.0.1:8897 + proxy nginx en 0.0.0.0:8080.

    El servidor solo escucha en loopback (como neo-tts/Gradio); el
    proxy lo expone a Modal. Despliega con `modal deploy ejemplo.py`
    y abre la URL que imprime Modal.
    """
    return base.run_web_server(
        ["python3", "-m", "http.server", str(base.APP_PORT),
         "--bind", "127.0.0.1"],
    )


@app.function(image=base.base_image(), volumes={"/datos": volumen})
def verificar_volumen():
    """Muestra como Modal monta el Volume: como symlink, no como dir.

    Verificado 2026-11-24 en un contenedor vivo: /datos (o
    /kaggle/working) es un symlink a /__modal/volumes/vo-<id>, y el
    bind-mount para convertirlo en directorio real esta prohibido.
    Si tu app resuelve symlinks y exige que el destino siga dentro de
    la ruta literal, rechazara todo el arbol: resuelve la raiz con
    base.resolve_volume_path() y acepta su destino como raiz valida.
    """
    import os
    real = base.resolve_volume_path("/datos")
    return (f"montaje: /datos -> {real} "
            f"(symlink={os.path.islink('/datos')})")
