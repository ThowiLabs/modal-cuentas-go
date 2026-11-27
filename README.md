# modal-cuentas-go

CLI estatico y portable para gestionar varias cuentas de Modal desde una sola
herramienta, 100% en Go. Consume la API de Modal directamente, sin llamar al
CLI de Python, salvo el despliegue, que en v1 se delega al CLI de Python
porque el SDK de Go no lo cubre.

## Comandos (v1)

```text
modal-cuentas-go cuentas listar
modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--activo] [--forzar]
modal-cuentas-go credito [--cuenta NOMBRE] [--config RUTA] [--presupuesto USD] [--json]
modal-cuentas-go apps listar [--cuenta NOMBRE] [--config RUTA] [--con-url]
modal-cuentas-go apps detener <id|nombre> [--cuenta NOMBRE] [--si]
modal-cuentas-go apps iniciar <id|nombre> [--cuenta NOMBRE] [--si]
modal-cuentas-go proyectos desplegar <archivo.py|carpeta> --cuenta NOMBRE [--config RUTA]
```

`apps detener` y `apps iniciar` sin `--si` solo muestran lo que harian, sin
tocar nada.

## Cuentas y configuracion portable

El binario es estatico (`CGO_ENABLED=0`) y portable por defecto: la
configuracion y las cuentas viven junto al ejecutable, sin instalar nada.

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
repositorio ni se escriben en los registros. `cuentas.toml` esta en
`.gitignore`.

## Credito: como se calcula el restante

Modal no expone un "credito restante" en su API. Como hace modal-cuentas
(Python), el restante es **presupuesto mensual - gasto del ciclo en curso**.
El presupuesto por defecto es $30 (plan Starter) y se cambia con
`--presupuesto` o con `[presupuesto] mensual` en el archivo de cuentas.

El gasto sale del RPC `WorkspaceBillingSummary` del plano de control, el
mismo que usa `modal billing summary` en el cliente de Python.

## Arquitectura

```text
main.go                  punto de entrada y ayuda
cmd/                     comandos (cuentas, credito, apps, proyectos)
internal/cuentas/        perfiles y configuracion portable (TOML)
internal/modalapi/       cliente de la API de Modal
```

La separacion esta pensada para reutilizarse como base multi-cuenta para
otros clientes o plataformas: `internal/modalapi` es el cliente de la API,
`internal/cuentas` es la gestion de cuentas y configuracion portable, y
`cmd/` son solo los comandos.

## La API de Modal: que parte es publica y que parte se replica

Ver `contexto/01-investigacion-api-modal.md` para el detalle verificado.

- **Publica (SDK oficial de Go, v0.11.2):** Apps (FromName, Info, Stats,
  Stop), Environments (FromContext, Apps.List), Functions, Sandboxes,
  Volumes. Autenticacion con `MODAL_TOKEN_ID` / `MODAL_TOKEN_SECRET` o con
  el perfil de `~/.modal.toml`.
- **gRPC directo (replicado del cliente de Python):** el SDK de Go no cubre
  el credito ni el listado completo de apps ni el rollover. Para eso se
  llama directamente al servicio `ModalClient` del plano de control
  (`api.modal.com:443`, con failover a `api.modal2.com:443`), con los
  encabezados `x-modal-token-id` y `x-modal-token-secret`. El SDK incluye
  el codigo generado del proto (`go/proto/modal_proto`), asi que estas
  llamadas usan el mismo cliente generado que el SDK. La API gRPC no es
  publica y puede cambiar sin aviso.
- **Pendiente (despliegue nativo):** definir funciones sigue siendo solo
  Python; el SDK de Go no lo cubre y no hay una forma publica de desplegar
  desde Go. En v1 `proyectos desplegar` delega al CLI de Python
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
