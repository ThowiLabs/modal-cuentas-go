# 08 - Terminal con perfil (completado)

## Summary

`cuentas terminal [--cuenta NOMBRE] [--carpeta RUTA] [--json]`,
port de `open_terminal` de modal-cuentas (Python): abre la terminal
del sistema con `MODAL_PROFILE=<cuenta>` en el entorno. En Windows,
`cmd.exe` en ventana nueva con `CREATE_NEW_CONSOLE`.

## Description

Trabajo en la VM, proyecto `~/workspace/modal-cuentas-go`, autor de
los commits ThowiLabs <291061271+ThowiLabs@users.noreply.github.com>.
Sin push: cambios comiteados en local. No se toca ningún archivo real
de cuentas; las pruebas usan TOML de prueba (tokens falsos).

### Comportamiento

- Sin `--cuenta` usa la cuenta activa; si no hay ninguna, error.
- En Windows, ventana nueva e independiente con título
  `Modal - <cuenta>`; en Unix, emulador gráfico si lo hay y si no el
  shell en la terminal actual.
- No toca el CLI de Modal: solo el shell del sistema con variables
  de entorno.

### Verificacion

- `go test ./...` en verde (tests nuevos en
  `internal/terminal/terminal_test.go`).
- `go vet ./...` limpio, `GOOS=windows go build ./...` en verde.
- Prueba manual con binario: cuenta y carpeta inexistentes dan
  error controlado con código 1.
- La apertura real de la ventana NO se probó en Windows real: falta
  probarla en la PC del usuario.
