# 08 - Terminal con perfil (port de Python)

## Decisiones de diseno

### Comando

- `cuentas terminal [--cuenta NOMBRE] [--config RUTA] [--carpeta RUTA] [--json]`.
- Sin `--cuenta` usa la cuenta marcada como activa en el archivo de
  cuentas; si no hay ninguna activa, error. La cuenta pedida tiene
  que existir (se valida antes de abrir nada).
- Port de `open_terminal` de modal-cuentas (Python), en
  `internal/terminal/` (`terminal.go`, `terminal_windows.go`,
  `terminal_unix.go`, con build tags como `internal/guardia/fondo_*`).

### Por sistema operativo

- Windows: `cmd.exe /c start "Modal - <cuenta>" cmd.exe /k title ...`
  con `CREATE_NEW_CONSOLE` (0x10), que fuerza una ventana nueva e
  independiente. Si falla, reintento con el lanzamiento directo
  (`cmd.exe /k`), igual que Python.
- Unix: `gnome-terminal`, `xterm` o `konsole` si estan en el PATH; si
  no hay emulador grafico, el shell (`$SHELL` o `bash`) en la
  terminal actual, con stdio heredado.
- Entorno: el actual mas `MODAL_PROFILE=<cuenta>` y
  `MODAL_CONFIG_PATH=<archivo de cuentas resuelto>`. Sin tocar el
  CLI de Modal: solo el shell del sistema con variables de entorno,
  asi todo lo que se corra en esa terminal usa esa cuenta.

## Verificacion

- Tests en `internal/terminal/terminal_test.go`: titulo, entorno
  (con y sin perfil/config) y carpeta inexistente (error).
- Prueba manual con binario: cuenta inexistente y carpeta
  inexistente dan error controlado con codigo 1. La apertura real
  de la ventana no se probo en Windows (en la VM no hay GUI ni
  emulador de terminal; en Unix el fallback es el shell actual).
- `go test ./...` en verde, `go vet ./...` limpio,
  `GOOS=windows go build ./...` en verde (la rama Windows compila
  en cross-compile). Sin probar en Windows real.
