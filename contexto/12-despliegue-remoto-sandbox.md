# 12 - Despliegue remoto en Sandbox (0 dependencias del CLI de Python)

## Decisiones de diseno

### Por que sandbox y no gRPC nativo

- Investigacion previa (informe en
  `~/workspace/informe-modal-deploy-token-go.md`, fuente: clon de
  `modal-labs/modal-client` en `/tmp/modal-client`, SDK Go v0.12.0):
  el protocolo gRPC del deploy (`AppCreate` + `AppPublish` +
  `FunctionCreate` + `ImageGetOrCreate` + blobs/mounts) es 100%
  replicable, pero su ENTRADA (el proto `Function`, la spec de
  `Image`, la lista de mounts) solo se obtiene ejecutando el `.py`
  del usuario con un interprete Python real
  (`py/modal/cli/import_refs.py`, `importlib.exec_module`). Sin
  interprete local no se puede replicar para una app arbitraria;
  reimplementarlo seria reescribir el SDK Python. El SDK Go v0.12.0
  sigue sin cubrir deploy ni creacion de tokens (README oficial:
  "defining Modal Functions will likely remain exclusive to Python").
- Via elegida (b) del informe: correr el `modal deploy` real DENTRO
  de un Sandbox de Modal con el SDK de Go. Fidelidad 100%:
  decoradores, imagenes, mounts, schedules y webhooks se comportan
  igual que en local. La opcion (a) gRPC solo serviria para una
  plantilla fija muy acotada (riesgo de divergencia silenciosa) y
  la (c) "solo apps Go" la descarta el propio README del SDK.

### Implementacion

- `Cliente.DesplegarRemoto` en `internal/modalapi/despliegue.go`:
  1. App `modal-cuentas-go-deploy` (se crea si no existe) y sandbox
     con imagen `python:3.13-slim` (`Sandboxes.Create`,
     `Images.FromRegistry`, como en `examples/sandbox-exec` del SDK).
  2. Token como variables de entorno del sandbox
     (`MODAL_TOKEN_ID`, `MODAL_TOKEN_SECRET`, `MODAL_ENVIRONMENT`),
     mismo mecanismo que `modal shell` en el cliente de Python.
     Tiempo maximo de vida del sandbox: 1 hora.
  3. Subida de la carpeta entera del proyecto con
     `Filesystem.CopyFromLocal` archivo a archivo a `/root/proyecto`
     (`ArchivosProyecto`: sin `.git`, `__pycache__`, `.venv`,
     `node_modules` ni `*.pyc`).
  4. `pip install --quiet modal` y `modal deploy <archivo>` con
     `Sandbox.Exec`, salida en vivo a stdout (o a buffer con
     `--json`). Codigo distinto de cero -> error.
  5. `Terminate` del sandbox al terminar (siempre, con `defer`).
- `cmd/proyectos.go`: `proyectos desplegar` ya no busca ni ejecuta
  el CLI de Python (`buscarModalCLI` y `exec.Command` eliminados).
  La verificacion de credito y el registro en `despliegues.json`
  no cambian; `--seco` sigue sin desplegar nada.
- Coste: el sandbox factura tiempo de ejecucion a la cuenta (pip
  install + despliegue). La salida del `modal deploy` remoto es la
  que se muestra y la que va al campo `salida` con `--json`.

## Verificacion

- Test nuevo `TestArchivosProyecto` en
  `internal/modalapi/despliegue_test.go` (exclusiones y orden).
- Prueba manual con binario: `proyectos desplegar --seco` (texto y
  `--json`) funciona sin tocar la red.
- El despliegue remoto real NO se probo en la VM (no hay cuentas
  reales de Modal): falta probarlo en la PC del usuario con cuenta
  real y un proyecto de prueba (verificar que el sandbox se crea,
  el pip install funciona, el deploy publica la app y la URL se
  registra).
- `go test ./...` en verde, `go vet ./...` limpio,
  `GOOS=windows go build ./...` en verde. Sin probar en Windows real.
