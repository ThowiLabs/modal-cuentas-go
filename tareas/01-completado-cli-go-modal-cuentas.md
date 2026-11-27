# 01 - CLI de Modal Cuentas 100% en Go (completado)

## Summary

Crear una version 100% en Go de Modal Cuentas: un CLI estatico y portable
por defecto, multi-cuenta, que consuma la API de Modal directamente sin
llamar al CLI de Python, salvo el despliegue, que en v1 se delega al CLI de
Python porque el SDK de Go no lo cubre.

## Description

Proyecto nuevo en `C:\Users\Admin\Desktop\modal-cuentas-go`, modulo
`github.com/ThowiLabs/modal-cuentas-go`, autor de los commits ThowiLabs
<291061271+ThowiLabs@users.noreply.github.com>.

### Investigacion (hecha y verificada en la Dell)

- SDK oficial de Go v0.11.2 (`go get github.com/modal-labs/modal-client/go`,
  Go 1.27.4 en la Dell): cubre Apps (FromName, Info, Stats, Stop),
  Environments, Functions, Sandboxes, Volumes. NO cubre credito, listado
  completo de apps, rollover ni despliegue. Ver
  `contexto/01-investigacion-api-modal.md`.
- Credito: el RPC `WorkspaceBillingSummary` del plano de control
  (`api.modal.com:443`, encabezados `x-modal-token-id` /
  `x-modal-token-secret`), el mismo que usa `modal billing summary` en el
  cliente de Python 1.6.4 instalado. Restante = $30 - gasto del mes.
- Apps: RPCs `AppList`, `AppStop`, `AppRollover`, `AppGetInfo` comprobados
  en `modal_proto/api_pb2.py` del paquete instalado.
- Hallazgo: al inyectarle al SDK un cliente gRPC propio hay que replicar
  los encabezados `x-modal-client-type`, `x-modal-client-version`
  (`1.0.0`), `x-modal-libmodal-version` (`modal-go/0.11.2`) y `x-modal-host`;
  sin ellos `FunctionGet` falla con "No client version provided".
- Hallazgo: las claves de ajustes del proto vienen en titulo ("Credits",
  "Free Storage"), no en minusculas como las muestra `modal billing
  summary --json` (el CLI de Python las convierte).

### Estructura

- `main.go`: entrada y ayuda.
- `cmd/`: comandos (`cuentas`, `credito`, `apps`, `proyectos`).
- `internal/cuentas/`: perfiles y configuracion portable (TOML).
- `internal/modalapi/`: cliente de la API (SDK oficial + gRPC directo con
  el codigo generado del proto que incluye el SDK).

### Comandos v1

- `cuentas listar`: lista las cuentas del archivo de cuentas.
- `cuentas agregar <nombre> --token-id ID --token-secret SECRETO`:
  guarda en `cuentas.toml` junto al ejecutable (0600).
- `credito`: gasto y restante por cuenta y total (paralelo).
- `apps listar`: todas las cuentas, con cuenta, estado y URL web
  (`--con-url`).
- `apps detener <id>`: con el SDK (Stop); sin `--si` no toca nada.
- `apps iniciar <id>`: rollover por gRPC directo; sin `--si` no toca nada.
- `proyectos desplegar <proyecto> --cuenta <nombre>`: delega a
  `modal deploy` del CLI de Python con `MODAL_PROFILE=<cuenta>`.

### Verificado contra la API real (2026-11-27, solo lectura)

- `cuentas listar`: 8 cuentas del toml portable (cuenta-ejemplo, cuenta-ejemplo,
  cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo,
  cuenta-ejemplo, cuenta-ejemplo, activa esta ultima).
- `credito`: las 8 cuentas, importes identicos al CLI de Python
  (`modal billing summary --json` en cuenta-ejemplo: gasto $30.85524863,
  creditos $29.12). Total: $94.45 gastado / $145.55 libre.
- `apps listar`: 3 apps, identicas a `modal app list` de Python por
  cuenta (cuenta-ejemplo qwen-27b-uncensored, cuenta-ejemplo thowilabs-mcp y
  neo-tts-studio). Con `--con-url` resuelve las URLs web reales.
- `apps detener` / `apps iniciar` sin `--si`: resuelven la app y no tocan
  nada (probado en seco con neo-tts-studio).
- `cuentas agregar`: probado con una cuenta temporal y borrada despues.
- Binario estatico `modal-cuentas-go.exe` (20.9 MB, CGO_ENABLED=0,
  `go version -m` lo confirma), `go vet` limpio.

### Pendiente

- Despliegue nativo en Go: no viable en v1. Definir funciones sigue siendo
  solo Python segun el propio README del SDK de Go. El comando
  `proyectos desplegar` documenta el limite y usa la via disponible
  (`modal deploy` de Python). Reescribirlo cuando Modal publique una forma
  de desplegar desde Go.
- `apps detener` / `apps iniciar` con `--si` y `proyectos desplegar` no se
  ejecutaron contra apps reales en esta tarea, a proposito.
- El entorno listado es el entorno por defecto del workspace (normalmente
  "main"). Listar otros entornos queda para una version posterior.
- `apps listar` sin `--con-url` no resuelve URLs web (ahorra llamadas a la
  API).

### Notas

- Binario estatico: `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"`.
- Los tokens solo se leen en tiempo de ejecucion; `cuentas.toml` esta en
  `.gitignore` y no hay tokens en el repo.
- Repo: privado `ThowiLabs/modal-cuentas-go` en GitHub, rama main.
