# 13 - Fix del JWT efimero para el deploy remoto (completado)

- Fallo real en la VM con cuentas reales (2026-12-15): `proyectos
  desplegar` fallaba con `Unauthenticated: Jwt is missing` al crear el
  sandbox, aunque credito y apps funcionaban.
- Causa: al inyectar nuestra conexion al SDK, no se replicaba su
  `authTokenInterceptor` (`x-modal-auth-token` de `AuthTokenGet`).
- Fix: `internal/modalapi/authtoken.go` (gestor con cache y refresco
  al 80% de la vida del JWT + interceptor unario) y encadenado en
  `Nuevo` (`internal/modalapi/modalapi.go`).
- Tests nuevos: `TestExpiracionJWT`, `TestInterceptorAuthToken`
  (servidor gRPC falso; el JWT llega siempre, `AuthTokenGet` una sola
  vez, se repide al caducar).
- Verificacion: `go test ./...` verde, `go vet` limpio, `GOOS=windows
  go build ./...` verde. Reprobado con cuenta real: deploy de prueba
  publicado y eliminado despues (stopped). La subida reintenta 3 veces
  si el router del sandbox aun no esta listo.
- Extra: `MODAL_CUENTAS_GO_DEBUG=1` vuelca el log de depuracion del
  SDK a stderr (para ver el error real tras "Sandbox is unavailable").
