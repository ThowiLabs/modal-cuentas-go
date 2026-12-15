# 13 - JWT efimero para crear sandboxes (fix del deploy remoto)

## El fallo

Probado en la VM el 2026-12-15 con cuentas reales: `credito` y `apps
listar` funcionaban, pero `proyectos desplegar` fallaba al crear el
sandbox: `rpc error: code = Unauthenticated desc = Jwt is missing`.

## Causa

El SDK de Go, cuando marca su propia conexion, anade a cada RPC unario
(salvo `AuthTokenGet`) el encabezado `x-modal-auth-token`: un JWT
efimero obtenido con el RPC `AuthTokenGet` (`client.go`,
`authTokenInterceptor`, `auth_token_manager.go`). Al inyectarle al SDK
nuestra propia conexion (`ControlPlaneClient`/`ControlPlaneConn`), el
SDK no instala esos interceptores; `internal/modalapi` ya replicaba los
encabezados de cliente y de token, pero no el JWT. La mayoria de RPCs
funcionan sin el; `SandboxCreate` lo exige.

## Fix

- `internal/modalapi/authtoken.go`: `gestorAuthToken` (pide el JWT con
  `AuthTokenGet`, lo cachea hasta el 80% de su vida segun el `exp` del
  payload, 20 minutos si no se puede leer) e `interceptorAuthToken`
  (anade `x-modal-auth-token` a cada RPC unario salvo `AuthTokenGet` y
  salvo las llamadas marcadas para pedir el propio token).
- `internal/modalapi/modalapi.go`: `Nuevo` encadena el interceptor
  junto al de encabezados (`grpc.WithChainUnaryInterceptor`).
- Tests en `internal/modalapi/authtoken_test.go` con servidor gRPC
  falso: el JWT llega en cada llamada, `AuthTokenGet` se llama una sola
  vez mientras vale, y se vuelve a pedir al caducar.

## Verificacion

- `go test ./...` en verde, `go vet ./...` limpio, `GOOS=windows go
  build ./...` en verde.
- Reprobado en la VM con cuentas reales (2026-12-15): el despliegue
  remoto de la app de prueba `mcg-prueba-borrar` en `kagglecuenta`
  publico la app (`ap-crGfsc5Yo1C8nhOatPqk7n`, estado deployed,
  funcion `hola` visible), y `apps eliminar` la dejo en stopped. La
  primera subida tras el fix fallo una vez con "Sandbox is
  unavailable" (el router de comandos aun no estaba listo) y funciono
  al reintentarlo: la subida reintenta 3 veces con 5 s entre intentos.
- El gasto de `kagglecuenta` seguia en $0.01 justo despues (la
  facturacion de Modal tarda unos minutos en reflejarlo).
