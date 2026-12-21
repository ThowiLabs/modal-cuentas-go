# modal-cuentas-go

CLI estatico y portable para gestionar varias cuentas de Modal desde una sola
herramienta, 100% en Go. Consume la API de Modal directamente, sin llamar al
CLI de Python: ni siquiera el despliegue, que corre en un Sandbox de Modal
con el SDK de Go (ver "Proyectos y despliegues").

## Comandos (v0.7.1)

```text
modal-cuentas-go doctor [--config RUTA] [--json]
modal-cuentas-go completion <bash|zsh|fish|powershell>
modal-cuentas-go cuentas listar [--config RUTA] [--json]
modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--config RUTA] [--sin-verificar] [--activo] [--forzar] [--json]
modal-cuentas-go cuentas agregar --navegador [--nombre NOMBRE] [--expira 7d] [--config RUTA] [--activo] [--json]
modal-cuentas-go cuentas activa <nombre> [--config RUTA] [--json]
modal-cuentas-go cuentas usar <nombre> [--config RUTA] [--json]
modal-cuentas-go cuentas modo [auto|manual] [--config RUTA] [--json]
modal-cuentas-go cuentas eliminar <nombre> [--config RUTA] [--si] [--json]
modal-cuentas-go cuentas renombrar <viejo> <nuevo> [--config RUTA] [--json]
modal-cuentas-go cuentas verificar [--cuenta NOMBRE] [--config RUTA] [--json]
modal-cuentas-go cuentas terminal [--cuenta NOMBRE] [--config RUTA] [--carpeta RUTA] [--json]
modal-cuentas-go cuentas sincronizar [--origen RUTA] [--json]
modal-cuentas-go cuentas sin-uso [--config RUTA] [--presupuesto USD] [--json]
modal-cuentas-go cuentas limite <cuenta> <monto> [--config RUTA] [--json]
modal-cuentas-go cuentas limite --todas <monto> [--config RUTA] [--json]
modal-cuentas-go cuentas limite [--config RUTA] [--json]
modal-cuentas-go credito [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--total] [--alarma-cuenta USD] [--alarma-total USD] [--guardar] [--json]
modal-cuentas-go credito historial [--cuenta NOMBRE] [--auto] [--config RUTA] [--dias N] [--local] [--json]
modal-cuentas-go credito guardar [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--json]
modal-cuentas-go precios [--actualizar] [--json]
modal-cuentas-go horas <gpu> [--cuenta NOMBRE] [--config RUTA] [--json]
modal-cuentas-go apps listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--activas] [--con-tareas] [--estado ESTADO] [--resumen] [--con-url] [--json]
modal-cuentas-go apps buscar <texto> [--cuenta NOMBRE] [--auto] [--config RUTA] [--activas] [--con-tareas] [--estado ESTADO] [--con-url] [--json]
modal-cuentas-go apps detener <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps detener --todas [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps eliminar <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps eliminar --todas [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps iniciar <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps metricas <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--horas N] [--json]
modal-cuentas-go apps registros <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--funcion NOMBRE] [--limite N] [--horas N] [--seguir] [--json]
modal-cuentas-go apps url <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--copiar] [--abrir] [--json]
modal-cuentas-go apps abrir <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
modal-cuentas-go apps guardia crear --app <nombre-o-id> --libre-minimo 0.50 [--cuenta NOMBRE] [--intervalo 60] [--hook RUTA] [--espera 30] [--espera-maxima 60] [--hook-timeout 120] [--abortar-si-hook-falla] [--salida RUTA] [--json]
modal-cuentas-go apps guardia start --config RUTA [--config-cuentas RUTA] [--cuenta NOMBRE] [--primer-plano] [--json]
modal-cuentas-go apps guardia estado --config RUTA [--json]
modal-cuentas-go apps guardia detener --config RUTA [--json]
modal-cuentas-go proyectos desplegar <archivo.py|carpeta> [--cuenta NOMBRE | --cuentas A,B | --auto] [--config RUTA] [--gpu GPU] [--horas N] [--sin-verificacion-credito] [--seco] [--solo-uno] [--sin-guardian] [--sin-esperar] [--espera-segundos N] [--json]
modal-cuentas-go proyectos estimar <archivo.py|carpeta> [--cuenta NOMBRE] [--auto] [--config RUTA] [--gpu GPU] [--horas N] [--presupuesto USD] [--json]
modal-cuentas-go proyectos listar [--json]
modal-cuentas-go proyectos listar --escanear <carpeta> [--profundidad N] [--json]
modal-cuentas-go proyectos volumenes [--cuenta NOMBRE] [--auto] [--config RUTA] [--con-tamano] [--json]
modal-cuentas-go secretos crear <nombre> [--desde-env RUTA] [--sobrescribir] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json] [CLAVE=VALOR...]
modal-cuentas-go secretos listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
modal-cuentas-go secretos actualizar <nombre> [--desde-env RUTA] [--borrar CLAVE] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json] [CLAVE=VALOR...]
modal-cuentas-go secretos eliminar <nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go proxy crear [nombre] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
modal-cuentas-go proxy listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
modal-cuentas-go proxy eliminar <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go reporte [--config RUTA] [--formato json|csv] [--salida RUTA] [--presupuesto USD] [--con-url]
```

`apps detener`, `apps iniciar` y `proyectos desplegar` sin `--si` (o con
`--seco`) solo muestran lo que harian, sin tocar nada. Igual
`cuentas eliminar` sin `--si` solo muestra lo que borraria, y
`apps eliminar` sin `--si` solo muestra lo que eliminaria.

## Cuentas: eliminar y renombrar

```text
modal-cuentas-go cuentas eliminar cuenta-vieja --si
modal-cuentas-go cuentas renombrar cuenta-vieja cuenta-nueva
```

Portes de `delete_profile` y `rename_profile` de modal-cuentas
(Python). La edición es por líneas, no reescribiendo el TOML entero:
se conservan comentarios, orden y el resto de tablas (`[limites]`,
`[presupuesto]`, `[alarmas]`...). Antes de escribir se guarda una
copia de seguridad (`cuentas.toml.bak`). Renombrar también renombra
su límite propio en `[limites]` si lo tiene. Borrar solo quita la
credencial de esta PC: para revocar el token en el servidor hay que
borrarlo en el dashboard de Modal (Settings > API Tokens).

`cuentas sincronizar` copia las cuentas de este PC (`~/.modal.toml` o
`MODAL_CONFIG_PATH`) al archivo portable junto al ejecutable, para que
el modo portable vea las mismas cuentas sin agregarlas una por una
(port de `sync_local_accounts` de modal-cuentas, Python).

## Cuentas: agregar por navegador

```text
modal-cuentas-go cuentas agregar --navegador
modal-cuentas-go cuentas agregar --navegador --nombre mi-cuenta --expira 7d
```

Crea una cuenta nueva sin el CLI de Python: replica el flujo
`modal token new` del cliente oficial en Go puro (servidor HTTP
temporal en `127.0.0.1`, RPCs `TokenFlowCreate` / `TokenFlowWait`,
apertura del navegador). La página de autorización muestra el mismo
Client/Platform que con el CLI oficial. El usuario autoriza en el navegador y el
token nuevo se verifica contra la API (`--sin-verificar` lo salta) y
se guarda en el archivo de cuentas resuelto. Sin `--nombre` usa el
nombre del workspace (sanitizado; si ya existe, `-2`, `-3`...).
`--expira` acepta `30m`, `12h`, `7d` o `90d`; sin ella el token tiene
la máxima vigencia del workspace. Sin `--activo` no cambia la cuenta
activa, salvo que no hubiera ninguna cuenta (entonces la nueva queda
activa, como hace el CLI de Python).

## Cuentas: verificar

```text
modal-cuentas-go cuentas verificar
modal-cuentas-go cuentas verificar --cuenta cuenta-ejemplo
```

Comprueba cada cuenta contra la API de Modal (RPC `TokenInfoGet`, el
`modal token info` del cliente de Python) y muestra a qué workspace
pertenece, quién es su dueño y cuándo caduca el token. Una cuenta que
falla se marca con su error sin romper el resto; el comando sale con
código 1 si alguna falló. `cuentas listar` también muestra ahora el
token enmascarado (`ak-...abcd`, como `mask_token` en Python).

## Cuentas: terminal con perfil

```text
modal-cuentas-go cuentas terminal
modal-cuentas-go cuentas terminal --cuenta cuenta-ejemplo --carpeta C:\proyectos\mi-app
```

Abre una terminal del sistema con `MODAL_PROFILE=<cuenta>` en el
entorno (y `MODAL_CONFIG_PATH` al archivo de cuentas resuelto), en la
carpeta indicada o en la actual. Sin `--cuenta` usa la cuenta activa.
Port de `open_terminal` de modal-cuentas (Python): en Windows es
`cmd /c start` con `CREATE_NEW_CONSOLE` (ventana nueva e
independiente, con título `Modal - <cuenta>`); en Unix, un emulador
gráfico si lo hay y si no el shell en la terminal actual. No toca el
CLI de Modal: solo el shell del sistema con variables de entorno.

## Salida JSON

Todos los comandos aceptan `--json` (también `credito historial` y
`reporte --formato json`, que ya lo tenían). Con `--json`:

- stdout lleva **solo JSON válido**, sin texto humano.
- Los avisos y errores van a **stderr**.
- Código de salida: **0** si todo fue bien, **1** si hubo un error,
  **2** si el uso es incorrecto (falta un argumento o el subcomando no existe).
- Si una cuenta falla (token inválido, sin conexión), su error aparece en
  el campo `error` del objeto o en stderr, sin romper el JSON.

Esquema por comando (campos fijos en español; los importes son dólares):

- `cuentas listar --json`: `[{"cuenta": "...", "token": "ak-...abcd", "limite": 29, "origen": "global", "activa": true}]`. `origen` es `global` (usa `por_defecto`) o `especifico`. El token sale enmascarado (`ak-...abcd`); un token de 8 caracteres o menos sale como `***`.
- `cuentas agregar --json`: `{"cuenta": "...", "archivo": "..."}`. La cuenta se guarda en `cuentas.toml` junto al ejecutable. Con `--navegador`: `{"cuenta": "...", "archivo": "...", "workspace": "..."}`.
- `cuentas activa --json`: `{"cuenta": "...", "activa": true, "archivo": "..."}`.
- `cuentas eliminar --json`: `{"cuenta": "...", "archivo": "...", "respaldo": "...", "ejecutado": true}`. Sin `--si`: `ejecutado: false` y no se borra nada.
- `cuentas renombrar --json`: `{"cuenta": "...", "nueva": "...", "archivo": "...", "respaldo": "..."}`.
- `cuentas verificar --json`: `[{"cuenta": "...", "token": "ak-...abcd", "workspace": "...", "usuario": "...", "nombre_token": "...", "creado": "2026-01-02", "expira": "2026-12-31", "estado": "ok"}]`. Si una cuenta falla, su item lleva `estado: "error"` y `error`, y el comando sale con codigo 1. `expira` se omite si el token no caduca.
- `cuentas terminal --json`: `{"cuenta": "...", "pid": 1234}`.
- `cuentas sin-uso --json`: `[{"cuenta": "...", "gastado": 0, "libre": 30, "estado": "sin uso (gasto cero)"}]`. `estado` es `sin uso (gasto cero)` o `credito intacto`; si la cuenta dio error, solo lleva `cuenta` y `error`.
- `cuentas limite --json`: `{"por_defecto": 29, "limites": [{"cuenta": "...", "limite": 10, "origen": "especifico"}]}`.
- `cuentas limite <cuenta> <monto> --json`: `{"cuenta": "...", "limite": 10, "archivo": "..."}`. Con `--todas`: `{"todas": true, "limite": 29, "cuentas": 8, "archivo": "..."}`.
- `credito --json`: `[{"cuenta": "...", "gastado": 3.53, "libre": 26.47, "usable": 25.47, "limite": 29}]`.
- `credito --json --total`: `{"cuentas": [...], "totales": {"gastado": ..., "libre": ..., "usable": ...}, "proyecciones_horas": [{"gpu": "L4", "horas": 126.3, "tarifa_por_hora": 1.12}]}`.
- `credito historial --json`: `[{"fecha": "2026-11-29", "costo": 1.23}]` (gasto por día, todas las cuentas sumadas). Con `--local`: instantáneas guardadas `[{"fecha": "...", "cuenta": "...", "gastado": ..., "libre": ..., "presupuesto": 30}]`.
- `credito guardar --json`: `{"guardadas": 2, "archivo": "..."}`.
- `precios --json`: `[{"gpu": "L4", "gpu_por_hora": 0.8, "total_por_hora": 1.12, "gpu_por_segundo": 0.000222}]`.
- `horas L4 --json`: `[{"cuenta": "...", "gastado": 3.53, "limite": 29, "usable": 25.47, "horas": 22.7}]`.
- `apps listar --json` y `apps buscar --json`: `[{"cuenta": "...", "app": "...", "id": "...", "estado": "...", "activa": true, "tareas": 0, "descripcion": "...", "creado": "2026-12-20T00:00:00Z", "detenido": "...", "urls": [...], "funciones": [...], "servidores": [...]}]` (los campos vacíos se omiten). `apps listar --resumen --json`: `[{"cuenta": "...", "total": 5, "activas": 2, "con_tareas": 1, "detenidas": 3}]`.
- `apps detener --json`: `{"detenidas": [{"cuenta": "...", "app": "...", "id": "...", "estado": "...", "tareas": 0, "ejecutado": true}], "no_encontradas": ["..."]}`. Sin `--si` solo muestra lo que detendría (`ejecutado: false`).
- `apps eliminar --json`: igual, con `eliminadas`. Eliminar detiene la app de forma permanente (no hay `app delete` en la API); el borrado total es en el dashboard de Modal.
- `apps iniciar --json`: igual, con `iniciadas`, y cada item con `url` cuando se inició.
- `apps metricas --json`: las métricas de la app en la ventana pedida (llamadas, contenedores, peticiones por función y servidor).
- `apps registros --json`: `{"cuenta": "...", "app": "...", "funcion": "serve", "registros": [{"fecha": "2026-11-29T10:00:00Z", "fuente": "...", "mensaje": "..."}]}`.
- `apps url --json`: `[{"cuenta": "...", "app": "...", "id": "...", "url": "...", "urls": [...], "copiada": false, "abierta": false}]`.
- `proyectos listar --json`: `[{"fecha": "...", "proyecto": "...", "archivo": "...", "cuenta": "...", "app": "...", "url": "..."}]`. Con `--escanear`: `[{"archivo": "...", "app": "..."}]`.
- `proyectos estimar --json`: `{"archivo": "...", "app": "...", "gpu": "L4", "tarifa_por_hora": 1.12, "horas": 1, "costo_estimado": 1.12, "alcanza": true}` (con `--cuenta` agrega `cuenta` y `libre`; si no alcanza, `alcanza: false` y salida 1).
- `proyectos desplegar --json`: `[{"cuenta": "...", "app": "...", "archivo": "...", "gpu": "L4", "costo_estimado": 1.12, "desplegado": true, "url": "...", "salida": "..."}]`. Con `--seco`: `desplegado: false, "seco": true`.
- `proyectos volumenes --json`: `[{"cuenta": "...", "volumen": "...", "id": "...", "creado": "...", "tamano": "16.2 GB", "tamano_bytes": 17400000000, "archivos": 120, "parcial": false}]` (`tamano` solo con `--con-tamano`).
- `secretos listar --json`: `[{"cuenta": "...", "secreto": "...", "id": "st-...", "claves": ["HF_TOKEN"], "creado": "2026-12-20"}]`. Solo nombres de claves; los valores nunca salen de Modal.
- `secretos crear/actualizar --json`: el mismo objeto del secreto. `secretos eliminar --json`: el mismo objeto con `ejecutado: true`; sin `--si`, `ejecutado: false` y no se borra nada.
- `proxy listar --json`: `[{"cuenta": "...", "nombre": "...", "id": "wk-...", "creado": "2026-12-20"}]`. `proxy crear --json` agrega `secreto` (solo esa vez). `proxy eliminar --json`: el objeto con `ejecutado` como en secretos.
- `reporte --formato json`: el informe completo (crédito, apps y despliegues) en JSON; `--formato csv` lo da en CSV.


## Credito: totales, usable y proyeccion

Modal no expone un "credito restante" en su API. Como hace modal-cuentas
(Python), el restante es **presupuesto mensual - gasto del ciclo en curso**.
El presupuesto por defecto es $30 (plan Starter) y se cambia con
`--presupuesto` o con `[presupuesto] mensual` en el archivo de cuentas.

El gasto sale del RPC `WorkspaceBillingSummary` del plano de control, el
mismo que usa `modal billing summary` en el cliente de Python.

El **usable** de cada cuenta es lo que queda de **su limite de gasto**:
`usable = max(0, limite - gastado)`. El limite se configura con
`cuentas limite` y se guarda en la tabla `[limites]` del archivo de
cuentas (ver abajo); por defecto es $29 para todas (Modal deja usar como
mucho $29 de los $30). `credito` avisa cuando una cuenta esta cerca de su
limite (usable <= max($2, 10% del limite)) o ya lo supero (usable $0).
`credito --total` muestra el total usable y cuantas horas de GPU cubre,
con las tarifas totales verificadas (GPU + CPU + RAM): T4 ~$0.91/h,
L4 ~$1.12/h, L40S ~$2.27/h.

`credito historial` muestra el gasto por dia con el RPC
`WorkspaceBillingReport` (resolucion por dia). `credito guardar` guarda
una instantanea en `gasto-historial.json` junto al ejecutable, y
`credito historial --local` la lee.

Las alarmas avisan cuando una cuenta o el total bajan de un limite:
`--alarma-cuenta USD` y `--alarma-total USD`, o la tabla `[alarmas]` del
archivo de cuentas:

```toml
[alarmas]
minima_cuenta = 5.0
minima_total = 20.0
```

## Limite de credito por cuenta

Cada cuenta tiene un tope de gasto configurable, guardado en la tabla
`[limites]` del archivo de cuentas (junto al resto de la configuracion
portable). El limite por defecto es $29:

```toml
[limites]
por_defecto = 29.0
cuenta-ejemplo = 10.0
```

```text
modal-cuentas-go cuentas limite cuenta-ejemplo 10
modal-cuentas-go cuentas limite --todas 29
modal-cuentas-go cuentas limite
```

`cuentas limite --todas <monto>` pone el mismo limite para todas las
cuentas: cambia `por_defecto` y cada limite propio que hubiera pasa a
valer ese monto (el global sobrescribe los especificos, no solo cambia
el defecto). Sin argumentos, lista los limites actuales con su origen
(global o especifico por cuenta). `cuentas listar` tambien muestra el
limite de cada cuenta. El limite es un tope de gasto, no de saldo: lo usable es
`limite - gastado` (nunca negativo), asi que una cuenta con limite $10 y
$10 gastados tiene $0 usable aunque le queden $20 del presupuesto.

## Precios y horas

La API de Modal **no** expone precios en tiempo real: el billing da
gasto, no tarifas. La lista de precios se toma de la pagina oficial de
Modal (modal.com/pricing) y se guarda actualizable en el CLI; el
credito, en cambio, siempre es en vivo de la API y nunca se cachea.

```text
modal-cuentas-go precios
modal-cuentas-go precios --actualizar
modal-cuentas-go horas L4
modal-cuentas-go horas H100 --cuenta cuenta-ejemplo
```

`precios` muestra por GPU el precio solo-GPU y el total con 4 CPU +
16 GiB (~$0.32/h: CPU $0.047/core fisico-hora, RAM $0.008/GiB-hora).
La tabla incluida se verifico contra modal.com/pricing el 2026-11-27
(T4 $0.59, L4 $0.80, A10 $1.10, L40S $1.95, A100 40 GB $2.10,
A100 80 GB $2.50, H100 $3.95, H200 $4.54, B200 $6.25, B300 $7.10,
RTX PRO 6000 $3.03 por hora, solo GPU). `precios --actualizar` trae
las tarifas por segundo en vivo de la pagina oficial y las guarda en
`precios.json` junto al ejecutable (cache de 24 h); si la pagina no
responde o cambia de formato, no se actualiza nada y se sigue usando la
tabla incluida. Con otros recursos el total cambia; regiones 1.15-1.75x
y ejecucion no preemptible 3x.

`horas <gpu>` dice cuantas horas de esa GPU alcanza el credito usable
de cada cuenta (en vivo de la API, con el limite de cada cuenta) o de
una sola cuenta con `--cuenta`.

## Apps

`apps listar` es el inventario unico de todas las cuentas (cuenta, estado,
URL con `--con-url`). Filtros combinables: `--activas` (deployed o
detached), `--con-tareas` (contenedores corriendo ahora) y
`--estado <estado>`; con `--resumen` solo da los conteos por cuenta
(total, activas, con tareas, detenidas). `apps buscar <texto>` encuentra una app por nombre
sin saber en que cuenta esta. `apps detener` e `apps iniciar` aceptan
varias apps a la vez; `apps detener --todas` y `apps eliminar --todas`
actúan sobre todas (respetan `--cuenta` y `--auto`), y sin `--si` solo
muestran lo que harían, sin tocar nada. `apps metricas` muestra llamadas,
contenedores y peticiones en una ventana (`--horas`, por defecto 1).
`apps registros` muestra los registros de una funcion (por defecto el
servidor `serve`); con `--seguir` los sigue en vivo, sondeando cada 2 s
(Ctrl+C para salir). `apps url` muestra la URL, `--copiar` la deja en el
portapapeles y `--abrir` la abre en el navegador; `apps abrir <app>` es
el atajo directo para abrirla.

## Secretos

Modal Secrets sin el CLI de Python, como `modal secret`:

```text
modal-cuentas-go secretos crear gpu-workspace --desde-env .env --cuenta NOMBRE
modal-cuentas-go secretos crear mi-secreto CLAVE=valor OTRA=valor --cuenta NOMBRE
modal-cuentas-go secretos listar [--cuenta NOMBRE]
modal-cuentas-go secretos actualizar gpu-workspace --desde-env .env --borrar CLAVE_VIEJA
modal-cuentas-go secretos eliminar gpu-workspace --si
```

`crear` importa un `.env` (formato python-dotenv: comentarios,
`export`, comillas) y/o pares `CLAVE=VALOR`, que ganan sobre el
archivo. Sin `--sobrescribir` falla si el secreto ya existe.
`actualizar` pone o cambia claves y borra las de `--borrar`, dejando
las demás como están. `eliminar` sin `--si` solo muestra lo que
borraría. `listar` mira todas las cuentas salvo `--cuenta`/`--auto`.
Los valores nunca se imprimen: solo nombres de claves.

## Tokens proxy

Proxy Tokens para endpoints web con Proxy Auth (lo que el dashboard
crea en Settings → Proxy Tokens), sin pasar por el dashboard:

```text
modal-cuentas-go proxy crear mi-endpoint --cuenta NOMBRE
modal-cuentas-go proxy listar [--cuenta NOMBRE]
modal-cuentas-go proxy eliminar mi-endpoint --si
```

`crear` imprime el par `Modal-Key` / `Modal-Secret` una sola vez:
hay que guardarlo al momento, porque el secreto no se puede volver
a ver. El token se crea sin alcance (sirve para cualquier endpoint
con Proxy Auth del workspace). `eliminar` acepta id o nombre y sin
`--si` solo muestra lo que borraría; al eliminarlo, lo que lo use
deja de autenticarse.

## Completado de shell

`modal-cuentas-go completion <bash|zsh|fish|powershell>` imprime el
script de completado para ese shell (comandos y flags, estático). La
salida es el script (para redirigirla a un archivo) y las instrucciones
de instalación salen por stderr.

## Guardia de apagado (apps guardia)

La guardia vigila una app y la detiene sola cuando el crédito libre de su
cuenta baja de un umbral, para que quede algo guardado y se pueda sacar
después a mano. Nunca vuelve a prender la app.

```text
modal-cuentas-go apps guardia crear --app mi-app --libre-minimo 0.50
modal-cuentas-go apps guardia crear --app mi-app --libre-minimo 0.50 --cuenta cuenta-ejemplo --hook avisar.bat --espera 30 --espera-maxima 60 --salida guardia-mi-app.json
modal-cuentas-go apps guardia start --config guardia-mi-app.json
modal-cuentas-go apps guardia start --config guardia-mi-app.json --primer-plano
modal-cuentas-go apps guardia estado --config guardia-mi-app.json
modal-cuentas-go apps guardia detener --config guardia-mi-app.json
```

`crear` genera un JSON de configuración (por defecto
`guardia-<app>.json` en el directorio actual):

```json
{
  "app": "mi-app",
  "cuenta": "cuenta-ejemplo",
  "libre_minimo": 0.5,
  "intervalo_segundos": 60,
  "hook": "avisar.bat",
  "espera_segundos": 30,
  "espera_maxima_segundos": 60,
  "hook_timeout_segundos": 120,
  "abortar_si_hook_falla": false
}
```

- `--app` es el nombre o id de la app; `--cuenta` es opcional (si no se
  pasa, se busca la app en todas las cuentas y debe aparecer en una sola).
- `--libre-minimo` es el crédito libre en dólares al que se apaga
  (ej. `0.50`). `--intervalo` son los segundos entre consultas de
  crédito (por defecto 60, mínimo 5).
- `--hook` es un script que se ejecuta antes de apagar, para avisar a la
  app y darle tiempo a guardar. Recibe el contexto en variables de
  entorno: `MODAL_CUENTAS_APP_ID`, `MODAL_CUENTAS_APP_URL`,
  `MODAL_CUENTAS_CUENTA`, `MODAL_CUENTAS_CREDITO_LIBRE`,
  `MODAL_CUENTAS_UMBRAL`. Por defecto el hook tiene 120 s
  (`--hook-timeout`); si falla o expira, se registra el error y se apaga
  de todos modos, salvo `--abortar-si-hook-falla` (entonces se reintenta
  en el siguiente intervalo).
- `--espera` son los segundos de gracia tras avisar (por defecto 30);
  `--espera-maxima` es el tiempo máximo desde la señal hasta detener en
  seco por la API (por defecto 60). Si la app se detiene sola durante la
  espera, la guardia no hace nada más.

Ejemplo de hook `.bat` que avisa a la app por HTTP antes del apagado
(ajusta la ruta al endpoint que tu app exponga):

```bat
@echo off
curl -s -X POST "%MODAL_CUENTAS_APP_URL%/api/apagar" -H "Content-Type: application/json" -d "{""umbral"": %MODAL_CUENTAS_UMBRAL%, ""libre"": %MODAL_CUENTAS_CREDITO_LIBRE%}"
```

`start` lanza la guardia en fondo (proceso separado) y guarda el estado
junto a la config (`<base>.estado.json` y `<base>.log`); `--primer-plano`
la corre en la terminal para depurar. `estado` dice si corre, qué app
vigila, el último crédito libre leído y si ya disparó. `detener` para
la guardia sin tocar la app. `estado` y `detener` aceptan `--json`;
`start` acepta `--config-cuentas` para indicar el archivo de cuentas.

Casos borde (criterio seguro):

- Si al arrancar el crédito ya está por debajo del umbral, la guardia
  avisa y sale **sin apagar**: no mata una app que se prendió a propósito
  para sacar cosas con ese crédito.
- Si la app ya está detenida al arrancar, avisa y sale.
- Si la consulta de crédito falla, reintenta 3 veces y sigue vigilando
  sin apagar: un error de lectura nunca apaga la app.

Limitaciones:

- La guardia **no sobrevive a reinicios**: si la PC se apaga, la guardia
  muere y hay que volver a lanzarla con `apps guardia start`. Quien la
  instale puede encargarse de la persistencia con su propio `.service`,
  systemd o Task Scheduler según el sistema; este CLI no crea servicios
  ni tareas programadas.
- En Windows, si el hook lanza procesos hijos (ej. `ping` dentro de un
  `.bat`), al expirar el timeout se mata el hook pero los nietos pueden
  quedar corriendo unos segundos; la guardia no espera por ellos.


## Proyectos y despliegues

`proyectos estimar` calcula el costo de correr el proyecto antes de
desplegarlo (detecta la GPU del `.py`). `proyectos desplegar` verifica
antes que el credito libre de cada cuenta cubra ese costo estimado
(`--horas`, por defecto 1; `--sin-verificacion-credito` lo salta) y
acepta `--cuentas A,B` para desplegar el mismo proyecto en varias
cuentas. Sin `--cuenta` ni `--cuentas`, desplegar usa el resolvedor
de cuenta (ver "Cuenta por defecto y modo auto").

**Guardián de un solo contenedor:** antes de desplegar, revisa si hay
tareas corriendo en alguna cuenta. Con terminal pregunta si
detenerlas (`[s/N]`); con `--solo-uno` las detiene sin preguntar; sin
terminal y sin `--solo-uno` cancela con error y la lista.
`--sin-guardian` salta la revisión. En `--seco` solo informa.

**Esperar la URL:** tras desplegar, sondea la URL web hasta que
responda y dice `Listo, tardó Xs — URL`. Timeout 120 s por defecto
(`--espera-segundos N`); si se agota, avisa y sale 0 (el despliegue
sí se hizo). `--sin-esperar` lo salta. Sin URL web no espera.

Cada despliegue queda registrado en `despliegues.json` junto al
ejecutable (proyecto, cuenta, app y URL); `proyectos listar` lo muestra.

El despliegue es REMOTO: `proyectos desplegar` crea un Sandbox de Modal
con el SDK de Go (imagen `python:3.13-slim`), instala el paquete `modal`
con pip, sube la carpeta entera del proyecto (sin `.git`, `__pycache__`,
`.venv`, `node_modules` ni `*.pyc`) y ejecuta ahi el `modal deploy` real.
El sandbox exige ademas el JWT efimero de `AuthTokenGet` (encabezado
`x-modal-auth-token` en cada RPC): el cliente lo pide solo y lo cachea
hasta poco antes de caducar. Sin el, el servidor rechaza la creacion
del sandbox con "Jwt is missing".
Definir funciones seguira siendo exclusivo de Python (README del SDK
oficial), y desplegar una app Python arbitraria exige ejecutar su codigo
para construir la definicion: por eso no hay despliegue nativo por gRPC
en Go, y por eso el sandbox es la via sin dependencias locales. El token
viaja como variable de entorno del sandbox (misma cuenta, mismo
mecanismo que `modal shell` en el cliente de Python). El sandbox
factura tiempo de ejecucion a la cuenta (pip install + despliegue, hasta
1 hora por despliegue); `--seco` muestra el plan sin desplegar nada.
Con `--escanear <carpeta>` escanea el disco en busca de archivos `.py`
que parecen apps de Modal (port de `find_projects` de modal-cuentas,
Python): contienen `import modal` y alguno de `modal.App`,
`@app.function`, `@modal.web_server`, `modal.web_server` o
`@app.local_entrypoint`, hasta 2 niveles de carpetas por defecto
(`--profundidad N`), saltando `__pycache__` y `.venv`. No ejecuta nada,
solo lee texto.
`proyectos volumenes` lista los volumenes de cada cuenta y, con
`--con-tamano`, cuanto ocupan (la API no expone el tamano: se suma archivo
por archivo; si un volumen tiene mas de 100000 entradas el tamano es
parcial y se marca con `~`).

## Cuentas y configuracion portable

El binario es estatico (`CGO_ENABLED=0`) y portable por defecto: la
configuracion, el historial de gasto y el registro de despliegues viven
junto al ejecutable, sin instalar nada.

El archivo de cuentas se resuelve en este orden:

1. `--config RUTA` o la variable `MODAL_CONFIG_PATH`.
2. `cuentas.toml` junto al ejecutable (lo crea `cuentas agregar`).
3. `~/.modal.toml` del usuario.

Formato (`cuentas.toml`, ver `cuentas.toml.example`):

```toml
[presupuesto]
mensual = 30.0

[nombre-de-la-cuenta]
token_id = "ak-..."
token_secret = "..."
active = true
```

Los tokens solo se leen en tiempo de ejecucion. Nunca se guardan en el
repositorio ni se escriben en los registros. `cuentas.toml`,
`gasto-historial.json` y `despliegues.json` estan en `.gitignore`.

## Cuenta por defecto y modo auto

Los comandos que necesitan una cuenta aceptan `--cuenta` y `--auto`.
Si no se pasa cuenta, el CLI decide con este orden:

1. `--cuenta` explícito.
2. `--auto` (una vez): elige la cuenta con menos crédito usable que
   alcance para el costo; desempate: la activa, luego el nombre.
3. Modo auto persistente: `[modo] auto = true` en el toml (se
   configura con `cuentas modo auto`).
4. Cuenta activa del toml (`cuentas activa` o `cuentas usar`).
5. Si hay una sola cuenta, esa.
6. Selector interactivo con flechas, si hay terminal.
7. Error claro que dice qué hacer.

`--cuenta` y `--auto` juntos es error. Si ninguna cuenta alcanza
para el costo, el error lista las cuentas con su usable. Los
comandos que por defecto miran todas las cuentas (`credito`,
`apps listar`, `volumenes`...) siguen mostrando todas; `--cuenta` o
`--auto` los estrechan a una. El modo persistente no estrecha esos
listados: auto es decidir dónde gastar, y listar no gasta.

```toml
[modo]
auto = true
```

Se configura con `cuentas modo auto` (lo activa), `cuentas modo
manual` (lo apaga) y `cuentas modo` (muestra el actual). La cuenta
activa se cambia con `cuentas activa <nombre>` o su alias
`cuentas usar <nombre>`.

## Doctor

`doctor` revisa todo en una corrida y sale con código 1 si hay algún
error:

- Archivo de cuentas: existe, es TOML válido y tiene perfiles.
- Permisos: 0600 en Unix (si no, avisa con el `chmod` para
  arreglarlo; en Windows no aplica).
- Tokens vivos por cuenta (workspace, usuario, caducidad).
- Crédito por cuenta: gastado, usable y límite; avisa de la que está
  en $0.
- Contenedores corriendo en todas las cuentas (avisa si hay tareas).
- Conectividad a `api.modal.com:443` y versión del CLI.

Solo avisa, no arregla nada. Con `--json` devuelve las revisiones
con su estado y el conteo de errores y avisos.

## Arquitectura

```text
main.go                  punto de entrada y ayuda
cmd/                     comandos (cuentas, credito, apps, proyectos, reporte, guardia)
modalapi/                cliente de la API de Modal (libreria)
cuentas/                 perfiles y configuracion portable, TOML (libreria)
costos/                  tarifas por GPU, usable con tope y estimaciones (libreria)
proyectos/               escaneo de proyectos .py (libreria)
estado/                  estado local portable, historial y despliegues (libreria)
internal/guardia/        guardia de apagado (config, estado, bucle y hook)
internal/terminal/       terminal del SO (solo CLI)
internal/navegador/      flujo de token por navegador (solo CLI)
```

El proyecto es hibrido: se compila como CLI y se importa como
libreria desde otros proyectos Go, todo en el mismo repo y en la misma
rama `main` (ver "Uso como libreria"). La separacion esta pensada para
reutilizarse como base multi-cuenta para otros clientes o plataformas:
`modalapi` es el cliente de la API, `cuentas` es la gestion de cuentas
y configuracion portable, y `cmd/` son solo los comandos.

## Uso como libreria

El proyecto es hibrido: el mismo repo es CLI y libreria, en la misma
rama `main`. Desde otro proyecto Go:

```bash
go get github.com/ThowiLabs/modal-cuentas-go
```

```go
import "github.com/ThowiLabs/modal-cuentas-go/modalapi"

cliente, err := modalapi.NuevoConToken(ctx, tokenID, tokenSecret)
if err != nil { /* ... */ }
defer cliente.Cerrar()

resumen, err := cliente.ResumenCredito(ctx)
```

Ejemplo completo en `examples/credito/main.go` (lee el token de
`MODAL_TOKEN_ID` / `MODAL_TOKEN_SECRET`). Guía completa de la
librería con toda la API en `docs/libreria.md`.

Paquetes publicos:

- `modalapi`: cliente de la API de Modal — credito, apps (listar,
  detener, iniciar, eliminar), metricas, registros, volumenes y
  despliegue remoto en sandbox.
- `cuentas`: perfiles y configuracion portable (TOML), limites,
  token enmascarado.
- `costos`: tarifas por GPU y estimaciones de costo.
- `proyectos`: escaneo de proyectos `.py` y deteccion del nombre de
  la app.
- `estado`: historial de gasto y registro local de despliegues.

La API exportada es un compromiso publico: se mantiene estable y
solo cambia con una nueva version (tag). Las dependencias de la
libreria (SDK de Go de Modal, gRPC, go-toml) se compilan dentro del
binario de quien la importe: sigue siendo 0 dependencias externas en
runtime.

## La API de Modal: que parte es publica y que parte se replica

Ver `contexto/01-investigacion-api-modal.md` y
`contexto/02-funciones-avanzadas.md` para el detalle verificado.

- **Publica (SDK oficial de Go, v0.11.2):** Apps (FromName, Info, Stats,
  Stop), Environments (FromContext, Apps.List), Functions, Sandboxes,
  Volumes. Autenticacion con `MODAL_TOKEN_ID` / `MODAL_TOKEN_SECRET` o con
  el perfil de `~/.modal.toml`.
- **gRPC directo (replicado del cliente de Python):** el SDK de Go no cubre
  el credito ni el listado completo de apps ni el rollover ni los
  volumenes. Para eso se llama directamente al servicio `ModalClient`
  del plano de control (`api.modal.com:443`, con failover a
  `api.modal2.com:443`), con los encabezados `x-modal-token-id` y
  `x-modal-token-secret`. El SDK incluye el codigo generado del proto
  (`go/proto/modal_proto`), asi que estas llamadas usan el mismo cliente
  generado que el SDK. La API gRPC no es publica y puede cambiar sin aviso.
- **Pendiente (despliegue nativo):** definir funciones sigue siendo solo
  Python; el SDK de Go no lo cubre y no hay una forma publica de desplegar
  desde Go. Por eso `proyectos desplegar` corre el `modal deploy` real
  dentro de un Sandbox de Modal con el SDK de Go (ver "Proyectos y
  despliegues"): sin el CLI de Python en esta maquina, pero con el
  coste del tiempo de ejecucion del sandbox.

## Compilar

```text
go build -o modal-cuentas-go.exe .
```

Binario estatico:

```text
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o modal-cuentas-go.exe .
```

Requiere Go 1.25 o superior.
