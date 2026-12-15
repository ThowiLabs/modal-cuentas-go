# 11 - Agregar cuenta por navegador (token new en Go puro)

## Decisiones de diseno

### Flujo replicado

- `cuentas agregar --navegador [--nombre NOMBRE] [--expira 7d]
  [--activo] [--forzar] [--sin-verificar] [--config RUTA] [--json]`.
- Replica `modal token new` del cliente oficial de Python
  (`py/modal/token_flow.py`, `py/modal/cli/token.py`), verificado
  contra el clon de `modal-labs/modal-client` en `/tmp/modal-client`:
  1. Dial gRPC ANONIMO al plano de control
     (`internal/modalapi.DialAnonimo`, solo encabezados de cliente,
     sin token; con failover api.modal.com -> api.modal2.com).
  2. Servidor HTTP temporal en `127.0.0.1` con puerto aleatorio:
     `GET /` devuelve el `token_flow_id`, con
     `Access-Control-Allow-Origin` al origen de la pagina web
     (`internal/modalapi.IniciarFlujo`).
  3. `TokenFlowCreate` (utm `modal-cuentas-go`, puerto local,
     `expires_in_seconds`) -> `web_url`, `code`, `wait_secret`.
  4. Se abre `web_url` en el navegador (`internal/navegador.Abrir`:
     `cmd /c start` en Windows, `open` en macOS, `xdg-open` en
     Linux); si no se puede abrir, se imprime la URL para copiarla.
  5. Sondeo de `TokenFlowWait` (40 s por intento) hasta que el
     usuario autoriza; tiempo maximo total 15 minutos, cancelable
     con Ctrl+C.
- Verificacion con `Cliente.Nuevo` (sonda `WorkspaceNameLookup`),
  como `_set_token` con `--verify` en Python; `--sin-verificar` la
  salta. El nombre del workspace para el perfil sale de esa sonda
  (o del `workspace_username` de la espera, si no se verifica).

### Guardado

- Sin `--nombre` se usa el workspace sanitizado
  (`cuentas.SanitizarNombrePerfil`, port de
  `_sanitize_profile_name`: lo demas -> `-`). Si ya existe un perfil
  con ese nombre, `-2`, `-3`...; con `--forzar` se sobrescribe.
- Se guarda con `cuentas.GuardarPerfilEn` (nuevo: igual que
  `Agregar` pero en la ruta indicada) en el archivo de cuentas
  resuelto (`--config`, `MODAL_CONFIG_PATH`, local o `~/.modal.toml`;
  si no existe ninguno, `cuentas.toml` junto al ejecutable).
- Activa si `--activo` o si no habia ninguna cuenta (como Python).
- Aviso si hay variables de entorno de credenciales que
  sobreescribirian el token (`MODAL_TOKEN_ID`, ...), como Python.
- `ParseExpiracion` acepta `s`, `m`, `h`, `d` (`30m`, `12h`, `7d`,
  `90d`); sin `--expira`, 0 = maxima del workspace.

## Verificacion

- Tests nuevos: `TestFlujoToken` en
  `internal/modalapi/modalapi_test.go` con servidor gRPC falso local
  (respuestas de `TokenFlowCreate`/`TokenFlowWait` fijas; comprueba
  puerto local, expiracion y secreto de espera) y
  `TestParseExpiracion`, `TestSanitizarNombrePerfil`,
  `TestGuardarPerfilEn`.
- Prueba manual con binario: `--expira 7x` y `--nombre "con espacios"`
  dan error controlado con codigo 1 antes de tocar la red.
- El flujo completo contra Modal real NO se probo en la VM (no hay
  cuentas ni navegador en la VM): falta probarlo en la PC del usuario
  con cuenta real.
- `go test ./...` en verde, `go vet ./...` limpio,
  `GOOS=windows go build ./...` en verde.
