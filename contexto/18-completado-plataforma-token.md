# Completado 18: Client/Platform como el CLI oficial

- `modalapi/plataforma.go` (+ variantes windows/darwin/linux/otros):
  cadena `Sistema-version-arquitectura` como el cliente de Python.
  Windows lee el build con `RtlGetVersion` (11 desde build 22000),
  macOS lee `ProductVersion` del plist del sistema, Linux el release
  del kernel. Guiones internos como `_`.
- `encabezadosCliente(host, tipo)`: anade `x-modal-platform` en
  todas las llamadas. El flujo anonimo de token usa
  `CLIENT_TYPE_CLIENT` (como `modal token new`); el resto sigue
  `CLIENT_TYPE_LIBMODAL_GO`.
- Tests nuevos de formato y encabezados. `go test ./...` verde,
  `go vet` limpio, builds Windows y darwin/arm64 verdes.
- Verificacion en vivo: se creo un flujo de token real desde la VM
  con los encabezados nuevos y el servidor lo acepto; la pagina
  muestra las etiquetas Client/Platform/Location pero los valores
  se renderizan con JS, asi que la confirmacion visual queda para
  la prueba del usuario en su PC. Si Client siguiera en Unknown, el
  siguiente sospechoso es el `utm_source` (`modal-cuentas-go`).
- README y CHANGELOG actualizados. Sin cambios de comandos: la
  skill no cambia.
