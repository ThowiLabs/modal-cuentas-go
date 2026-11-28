# modal-cuentas-go

CLI estatico y portable para gestionar varias cuentas de Modal desde una sola
herramienta, 100% en Go. Consume la API de Modal directamente, sin llamar al
CLI de Python, salvo el despliegue, que en v2 se delega al CLI de Python
porque el SDK de Go no lo cubre.

## Comandos (v0.3.0)

```text
modal-cuentas-go cuentas listar
modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--activo] [--forzar]
modal-cuentas-go cuentas activa <nombre>
modal-cuentas-go cuentas sin-uso
modal-cuentas-go cuentas limite <cuenta> <monto> [--config RUTA]
modal-cuentas-go cuentas limite --todas <monto> [--config RUTA]
modal-cuentas-go cuentas limite [--config RUTA]
modal-cuentas-go credito [--cuenta NOMBRE] [--config RUTA] [--presupuesto USD] [--json] [--total] [--alarma-cuenta USD] [--alarma-total USD] [--guardar]
modal-cuentas-go precios [--actualizar] [--json]
modal-cuentas-go horas <gpu> [--cuenta NOMBRE] [--config RUTA] [--json]
modal-cuentas-go credito historial [--dias N] [--local] [--json]
modal-cuentas-go credito guardar
modal-cuentas-go apps listar [--cuenta NOMBRE] [--config RUTA] [--con-url] [--json]
modal-cuentas-go apps buscar <texto> [--cuenta NOMBRE] [--con-url]
modal-cuentas-go apps detener <id|nombre>... [--cuenta NOMBRE] [--si]
modal-cuentas-go apps iniciar <id|nombre>... [--cuenta NOMBRE] [--si]
modal-cuentas-go apps metricas <id|nombre> [--cuenta NOMBRE] [--horas N] [--json]
modal-cuentas-go apps registros <id|nombre> [--cuenta NOMBRE] [--funcion NOMBRE] [--limite N] [--horas N]
modal-cuentas-go apps url <id|nombre> [--cuenta NOMBRE] [--copiar] [--abrir]
modal-cuentas-go proyectos desplegar <archivo.py|carpeta> --cuenta NOMBRE [--cuentas A,B] [--gpu GPU] [--horas N] [--seco]
modal-cuentas-go proyectos estimar <archivo.py|carpeta> [--cuenta NOMBRE] [--gpu GPU] [--horas N]
modal-cuentas-go proyectos listar
modal-cuentas-go proyectos volumenes [--cuenta NOMBRE] [--con-tamano]
modal-cuentas-go reporte [--config RUTA] [--formato json|csv] [--salida RUTA] [--con-url]
```

`apps detener`, `apps iniciar` y `proyectos desplegar` sin `--si` (o con
`--seco`) solo muestran lo que harian, sin tocar nada.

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
URL con `--con-url`). `apps buscar <texto>` encuentra una app por nombre
sin saber en que cuenta esta. `apps detener` e `apps iniciar` aceptan
varias apps a la vez. `apps metricas` muestra llamadas, contenedores y
peticiones en una ventana (`--horas`, por defecto 1). `apps registros`
muestra los registros de una funcion (por defecto el servidor `serve`).
`apps url` muestra la URL, `--copiar` la deja en el portapapeles y
`--abrir` la abre en el navegador.

## Proyectos y despliegues

`proyectos estimar` calcula el costo de correr el proyecto antes de
desplegarlo (detecta la GPU del `.py`). `proyectos desplegar` verifica
antes que el credito libre de cada cuenta cubra ese costo estimado
(`--horas`, por defecto 1; `--sin-verificacion-credito` lo salta) y
acepta `--cuentas A,B` para desplegar el mismo proyecto en varias
cuentas. Cada despliegue queda registrado en `despliegues.json` junto al
ejecutable (proyecto, cuenta, app y URL); `proyectos listar` lo muestra.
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

## Arquitectura

```text
main.go                  punto de entrada y ayuda
cmd/                     comandos (cuentas, credito, apps, proyectos, reporte)
internal/cuentas/        perfiles y configuracion portable (TOML)
internal/modalapi/       cliente de la API de Modal
internal/costos/         tarifas por GPU, usable con tope y estimaciones
internal/estado/         estado local portable (historial y despliegues)
```

La separacion esta pensada para reutilizarse como base multi-cuenta para
otros clientes o plataformas: `internal/modalapi` es el cliente de la API,
`internal/cuentas` es la gestion de cuentas y configuracion portable, y
`cmd/` son solo los comandos.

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
  desde Go. En v2 `proyectos desplegar` delega al CLI de Python
  (`modal deploy`) con el perfil de la cuenta pedida.

## Compilar

```text
go build -o modal-cuentas-go.exe .
```

Binario estatico:

```text
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o modal-cuentas-go.exe .
```

Requiere Go 1.25 o superior.
