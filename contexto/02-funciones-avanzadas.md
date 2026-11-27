# 02 - Funciones avanzadas: que API se uso y que se verifico

Fecha: 2026-11-27. Verificado en la Dell contra la API real de Modal con
el toml portable (`C:\Users\Admin\Desktop\modal-cuentas\modal.toml`, 8
cuentas). Todo lo de abajo se comprobo en vivo o en el codigo instalado;
nada se invento.

## Credito

- Totales con tope: usable por cuenta = min(max(libre, 0), 29). El
  presupuesto sigue siendo $30 - gasto del mes (ver contexto 01).
- Proyeccion de horas por GPU con tarifas TOTALES (GPU + CPU + RAM)
  verificadas: T4 ~$0.91/h, L4 ~$1.12/h, L40S ~$2.27/h.
- Historial por dia: RPC `WorkspaceBillingReport` (stream) con
  `Resolution: "d"`. Ojo: la resolucion `"day"` la rechaza el servidor
  con `InvalidArgument: Unsupported resolution for billing report: day.
  Please select 'd' or 'h'`. Los items traen `Interval` (timestamp del
  dia) y `Cost` (texto); se suman por dia. Verificado 2026-11-27:
  gasto 2026-11-20 a 2026-11-27 = $90.73, con el pico el 2026-11-25
  ($37.70).
- Guardado local: `credito guardar` escribe `gasto-historial.json`
  junto al ejecutable (permiso 0600, en `.gitignore`).
- Alarmas: flags `--alarma-cuenta` / `--alarma-total`, o tabla
  `[alarmas]` en el toml (`minima_cuenta`, `minima_total`). Solo avisan
  por stdout; no salen con error.

## Apps

- Buscar: `AppList` en todas las cuentas, coincidencia parcial sin
  distinguir mayusculas sobre nombre o id.
- Detener/iniciar varias: se localizan todas primero y se confirma una
  sola vez con `--si`; sin `--si` no se toca nada. Verificado en seco
  con neo-tts-studio y qwen-27b-uncensored.
- Metricas: SDK oficial, `App.Stats` con ventana `--horas` (por
  defecto 1 h). Devuelve llamadas por funcion (correctas/fallidas),
  contenedores, peticiones de servidores y numero de despliegues.
  Verificado con ternary-bonsai-27b: 158 llamadas en la ultima hora,
  158 correctas, 0 fallidas, 3 contenedores.
- Registros: SDK oficial, `Function.Logs.Fetch` desde `--horas` horas
  atras, hasta `--limite` lineas. Si no se indica `--funcion`, se
  prefiere el servidor `serve` y si no el primer nombre ordenado (el
  mapa de metadata del AppList no tiene orden estable; elegir
  `Funciones[0]` daba a veces `download_models` sin registros).
  Verificado con ternary-bonsai-27b / serve: lineas reales de
  `/v1/chat/completions` con duracion.
- URL: `apps url` imprime la URL; `--copiar` usa `clip` (Windows) y
  `--abrir` usa `cmd /c start`. No se probaron en vivo porque
  `--copiar` pisa el portapapeles y `--abrir` abre el navegador.

## Proyectos y volumenes

- Estimar: detecta la GPU del `.py` (`gpu="T4"`, `gpu=modal.gpu.T4()`)
  y calcula tarifa * horas. Solo hay tarifa verificada para T4, L4 y
  L40S; otra GPU da error en vez de estimar con un numero inventado.
  Verificado con neo_tts_modal_app.py: T4, 2 h -> $1.82; cuenta-ejemplo libre
  $30.00, alcanza.
- Desplegar en varias cuentas: `--cuentas a,b` despliega en serie con
  `modal deploy` del CLI de Python, con `MODAL_PROFILE` por cuenta.
  Antes de cada cuenta verifica credito (libre >= costo estimado de 1
  h por defecto, `--horas` para cambiarlo); si no alcanza, no
  despliega en esa cuenta. `--seco` muestra lo que haria sin desplegar
  nada. Verificado en seco con cuenta-ejemplo,cuenta-ejemplo.
- Registro de despliegues: `despliegues.json` junto al ejecutable
  (proyecto, archivo, cuenta, app, URL). La URL se resuelve tras el
  despliegue buscando la app por el nombre de `modal.App("...")`; si
  no se detecta, se registra sin URL. En esta tarea no se desplego
  nada real, asi que el registro quedo vacio.
- Volumenes: el RPC correcto es `VolumeList` (NO `SharedVolumeList`,
  que devuelve vacio aunque haya volumenes). Lo usa el propio cliente
  de Python (`modal/volume.py`: `VolumeListRequest` +
  `client._stub.VolumeList`). El tamano se calcula con
  `VolumeListFiles` (stream, `recursive=true`), sumando los archivos;
  la API no expone el tamano como campo. Limite de 100000 entradas:
  por encima el tamano es parcial y se marca con `~`. Verificado
  2026-11-27: 12 volumenes en 4 cuentas, p. ej. qwen-models 16.2 GB
  (78 archivos), ternary-bonsai-models 7.0 GB (98 archivos),
  neo-tts-studio 24.5-51.3 GB (31k-49k archivos).

## Cuentas

- `cuentas activa <nombre>` reescribe el campo `active` en el archivo
  de cuentas resuelto y deja los tokens tal cual. Verificado:
  cuenta-ejemplo activa y restaurada a cuenta-ejemplo (la activa original).
- `cuentas sin-uso`: gasto cero este mes o libre igual al presupuesto.
  Verificado: cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo sin uso.

## Reporte

- `reporte --formato json|csv [--salida RUTA]`: credito por cuenta,
  totales con tope, proyecciones, apps y volumenes. Nunca incluye
  tokens. Verificado: JSON con 8 cuentas, 5 apps y 12 volumenes; CSV
  con las mismas filas. Sin `--salida` escribe en la salida estandar.

## Totales verificados en vivo (2026-11-27, ~14:34 CST)

- Gastado $95.25-$95.38, libre $144.62-$144.75, usable $143.28-$143.41
  (el gasto sube mientras Ternary Bonsai sigue corriendo; las cifras
  exactas cambian entre una consulta y la siguiente).
- Proyeccion con el usable: T4 ~157.6 h, L4 ~128.0 h, L40S ~63.2 h.
- Apps: 5 (cuenta-ejemplo qwen-27b-uncensored, cuenta-ejemplo thowilabs-mcp y
  neo-tts-studio, cuenta-ejemplo ternary-bonsai-27b y una app detenida
  sin nombre ap-MA85C9Z4rVnSwn76pFAUbR).
