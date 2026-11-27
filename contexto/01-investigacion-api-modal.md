# 01 - Investigacion de la API de Modal para el CLI en Go

Fecha: 2026-11-27. Verificado en la Dell contra el cliente de Python
instalado (modal 1.6.4, entorno conda `modal`) y contra el SDK oficial de
Go v0.11.2 descargado con `go get`. Nada de lo de abajo se toma por fe: cada
punto se comprobo en codigo fuente instalado o en documentacion oficial.

## SDK oficial de Go

- Repositorio: `github.com/modal-labs/modal-client/go`, version instalada
  v0.11.2. Requiere Go 1.25+ (en la Dell hay Go 1.27.4).
- Instalacion: `go get github.com/modal-labs/modal-client/go`.
- Entrada: `modal.NewClient()` y `modal.NewClientWithOptions(&modal.ClientParams{...})`.
- Autenticacion (pkg.go.dev): variables `MODAL_TOKEN_ID` /
  `MODAL_TOKEN_SECRET`, perfil de `MODAL_PROFILE`, perfil con
  `active = true` en `~/.modal.toml`; ruta configurable con
  `MODAL_CONFIG_PATH`.
- Cubre: Apps (`FromName`, `Info`, `Stats`, `Stop`), Environments
  (`FromContext`, `FromName`, `Objects.List`, `Apps.List`), Functions,
  Sandboxes, Volumes, Secrets, Queues, Images, Proxies.
- `Environment.Apps.List` solo devuelve apps vivas: excluye las detenidas
  y deshabilitadas (environment.go, filtro por `APP_STATE_STOPPED` y
  `APP_STATE_DISABLED`). Para el inventario del panel no sirve tal cual.
- `App.Info` devuelve funciones y servidores (nombre -> id) y `Function.GetWebURL()`
  la URL publica de una funcion web.
- NO cubre: facturacion/credito (en toda la referencia de pkg.go.dev la
  palabra "Billing" solo aparece en un comentario) ni rollover de apps.
- NO cubre: despliegue. El README del SDK dice literalmente: "deploying
  Modal Functions [is] still handled in Python" y "defining Modal Functions
  will likely remain exclusive to Python". La referencia de pkg.go.dev lo
  repite: "What it does not do: deploying Modal Functions. Deployment is
  still handled in Python".

Fuentes: https://github.com/modal-labs/modal-client/blob/HEAD/go/README.md,
https://pkg.go.dev/github.com/modal-labs/modal-client/go,
https://modal.com/docs/guide/sdk-javascript-go.

## Plano de control gRPC (replicado del cliente de Python)

- Endpoint: `api.modal.com:443`, con failover a `api.modal2.com:443`
  (modal/config.py: `DEFAULT_SERVER_URL = "https://api.modal.com,https://api.modal2.com"`).
- Servicio: `ModalClient`, definido en `modal_proto/api.proto` del repo
  `modal-labs/modal-client` (mas de 100 RPCs). En el paquete de Python
  instalado se comprobo en `modal_proto/api_pb2.py` y
  `modal_proto/api_pb2_grpc.py`.
- Autenticacion: encabezados `x-modal-token-id` y `x-modal-token-secret`
  en cada llamada (modal/client.py, lineas 70-71, funcion `_get_metadata`).
  El cliente de Python usa grpclib; el SDK de Go usa grpc-go con el mismo
  par de encabezados (client.go del SDK).
- La API gRPC NO es publica y puede cambiar sin aviso. El propio SDK lo
  advierte en `ClientParams`: "Note that the Modal gRPC API is not
  considered a public API, and can change without warning."

## Credito: de donde sale el gasto y el restante

- `modal billing summary` (modal/cli/billing.py) llama a
  `_Workspace.from_context().billing.summary(cycle="this month")`
  (modal/_workspace.py, `_WorkspaceBillingManager.summary`).
- Esa funcion llama al RPC `WorkspaceBillingSummary` con
  `WorkspaceBillingSummaryRequest{start_timestamp}` = dia 1 del mes en UTC.
- Respuesta (`WorkspaceBillingSummaryResponse`, comprobado en el proto):
  `start_timestamp`, `end_timestamp`, `metered_cost` (texto),
  `billed_cost` (texto), `metered_cost_breakdown` (mapa texto->texto),
  `adjustments` (mapa texto->texto). Los importes son texto decimal, no
  numeros (el cliente de Python los convierte a Decimal).
- Los creditos del plan llegan como ajuste negativo
  (`adjustments["credits"] = "-10.90"`).
- Modal NO expone un "credito restante" en su API. modal-cuentas (Python)
  lo calcula asi (modal_cuentas_core.py): restante = presupuesto mensual
  ($30, plan Starter) - gasto medido (`metered_cost`). El CLI en Go replica
  exactamente esa formula.
- El informe detallado por objeto y dia es el RPC
  `WorkspaceBillingReport` (stream); no hace falta en v1.

## Apps: RPCs comprobados en el proto

- `AppList(AppListRequest{environment_name}) -> AppListResponse{apps}`.
  Cada `AppListItem`: `app_id`, `name`, `description`, `state` (enum
  `AppState`: UNSPECIFIED, EPHEMERAL, DETACHED, DEPLOYED, STOPPING,
  STOPPED, INITIALIZING, DISABLED, DETACHED_DISCONNECTED, DERIVED),
  `created_at` (double, epoch), `stopped_at`, `n_running_tasks`,
  `metadata` (`AppHandleMetadata`: funciones y servidores por nombre).
- `AppStop(AppStopRequest{app_id, source})`. Fuentes del enum:
  UNSPECIFIED=0, CLI=1, PYTHON_CLIENT=2, WEB=3. El SDK de Go usa
  PYTHON_CLIENT ("Now also used by JS and Go SDKs"); este CLI usa CLI=1
  cuando llama directo, y el SDK cuando detiene por nombre.
- `AppRollover(AppRolloverRequest{app_id}) -> AppRolloverResponse{url,
  server_warnings, deployed_at}`. Es el "iniciar" de una app detenida.
- `AppGetInfo(AppGetInfoRequest{app_id})` devuelve el metadata con
  funciones y servidores; el SDK lo usa en `App.Info`.
- `EnvironmentGetOrCreate` es lo que usa el SDK en
  `Environments.FromContext` / `FromName` para resolver el entorno por
  defecto (normalmente "main").

## Encabezados obligatorios (hallazgo al verificar con el SDK)

El SDK de Go inyecta en cada RPC (client.go, `injectRequiredHeaders`,
solo cuando marca el mismo) estos encabezados, ademas de los del token:

- `x-modal-client-type`: entero del enum `ClientType_CLIENT_TYPE_LIBMODAL_GO`.
- `x-modal-client-version`: `"1.0.0"` (se comporta como esa version del
  SDK de Python).
- `x-modal-libmodal-version`: `"modal-go/" + version del SDK` (v0.11.2).
- `x-modal-host`: el host del endpoint (`api.modal.com`).

Si se le inyecta al SDK un cliente gRPC ya creado
(`ClientParams.ControlPlaneClient`), el SDK NO anade estos interceptores.
Comprobado en vivo: `Functions.FromName` fallaba con
`InvalidArgument: No client version provided`. La solucion es replicar
esos encabezados en la conexion propia (interceptores unario y de
streaming en `internal/modalapi`), de forma que los lleven tanto las
llamadas directas como las del SDK. Los RPCs de solo lectura de facturacion
y listado de apps funcionaban tambien sin ellos; `FunctionGet` no.

## Decisiones de diseno derivadas

1. El SDK oficial se usa donde alcanza: detener apps (Stop), resolver el
   entorno por defecto (FromContext) y las URLs web (Functions.FromName +
   GetWebURL).
2. El credito, el listado completo de apps (incluidas las detenidas) y el
   rollover se hacen por gRPC directo con el codigo generado del proto que
   el propio SDK incluye (`go/proto/modal_proto`). Asi no se duplica el
   proto ni se depende de un generador externo.
3. Un solo `Cliente` por cuenta: una conexion gRPC con los encabezados del
   token, compartida entre el SDK (inyectada con
   `ClientParams.ControlPlaneClient` / `ControlPlaneConn`) y las llamadas
   directas al stub.
4. El despliegue queda fuera de v1 como despliegue nativo: se delega al
   CLI de Python (`modal deploy`) con `MODAL_PROFILE=<cuenta>`. Ver
   `cmd/proyectos.go` y la tarea 01.
5. Los tokens se leen solo en tiempo de ejecucion desde el archivo de
   cuentas resuelto (`--config`, `MODAL_CONFIG_PATH`, `cuentas.toml` junto
   al ejecutable o `~/.modal.toml`). Nunca se copian al repo ni a los
   registros.

## Cuentas verificadas en la Dell

El archivo portable `C:\Users\Admin\Desktop\modal-cuentas\modal.toml` y
`C:\Users\Admin\.modal.toml` tienen los mismos 8 perfiles (solo nombres y
claves, sin valores): cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo,
cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo (activo).
