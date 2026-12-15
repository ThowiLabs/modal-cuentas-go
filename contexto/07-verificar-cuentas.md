# 07 - Verificar cuentas y token enmascarado (port de Python)

## Decisiones de diseno

### Verificar

- `cuentas verificar [--cuenta NOMBRE] [--config RUTA] [--json]`.
- Port de `token_info` de modal-cuentas (Python): `modal token info`
  es el RPC `TokenInfoGet` del plano de control, ya disponible en el
  codigo generado del proto que incluye el SDK de Go
  (`TokenInfoGetRequest` es vacio; la respuesta trae `token_id`,
  `workspace_id`, `workspace_name`, identidad de usuario o de service
  user, `created_at`, `expires_at` y `token_name`).
- `Cliente.InfoToken` en `internal/modalapi/modalapi.go` devuelve
  `InfoToken` (workspace, usuario, fechas). Si el servidor no da
  workspace, se usa `Cliente.Espacio` (resuelto en `Nuevo` con
  `WorkspaceNameLookup`). Si el token no caduca, `Expira` queda en
  cero y no se muestra.
- La verificacion es por cuenta, en paralelo (`enParalelo`, como
  `credito`): una cuenta que falla se marca con su error y el comando
  sale con codigo 1 si alguna fallo, sin romper el resto.

### Token enmascarado

- Port de `mask_token` de Python en `internal/cuentas/cuentas.go`
  (`MascararToken`): `ak-1234...abcd` -> `ak-...abcd`; 8 caracteres o
  menos -> `***`. Nunca se muestra el token completo.
- `cuentas listar` muestra ahora la columna TOKEN (texto y `--json`).
  Es un cambio de esquema JSON (campo nuevo `token`); el resto de
  campos no cambia.

## Verificacion

- Test nuevo en `internal/modalapi/modalapi_test.go` con servidor
  gRPC falso local (`UnimplementedModalClientServer` + solo
  `TokenInfoGet`): `InfoToken` devuelve workspace, usuario, nombre
  del token y fechas. Es el primer test de `internal/modalapi`; el
  patron (servidor falso en `127.0.0.1:0`) sirve para futuros tests
  de RPCs.
- Test de `MascararToken` en `internal/cuentas/perfiles_test.go`.
- Prueba manual con binario y `cuentas.toml` de prueba (token falso):
  `listar` muestra el token enmascarado; `verificar --json` falla
  con error de conexion controlado y codigo 1 (en la VM no hay
  cuentas reales ni red util a Modal).
- `go test ./...` en verde, `go vet ./...` limpio,
  `GOOS=windows go build ./...` en verde. Sin probar en Windows real
  ni contra cuentas reales de Modal.
