# 14. Completado: hibrido CLI + libreria

## Traslado (commit 1)

Movidos con `git mv` de `internal/` a la raiz, en la misma rama
`main`, sin branches ni repos nuevos:

- `internal/modalapi` -> `modalapi` (cliente de la API de Modal)
- `internal/cuentas` -> `cuentas` (perfiles y configuracion TOML)
- `internal/costos` -> `costos` (tarifas por GPU y estimaciones)
- `internal/proyectos` -> `proyectos` (escaneo de proyectos)
- `internal/estado` -> `estado` (historial y despliegues locales)

Quedan en `internal/`: `guardia`, `terminal` y `navegador`, propios
del CLI. Imports reescritos en `cmd/` y en `modalapi` (que importa
`cuentas`); `gofmt` solo reordeno imports en `cmd/cuentas.go`.

Verificado tras el traslado: `go build ./...`, `go vet ./...`,
`go test ./...` (6 paquetes ok), `GOOS=windows go build ./...` y
build del CLI. Diff del traslado: 11 archivos, solo cambios de
imports.

## API de libreria (commit 2)

- `modalapi.NuevoConToken(ctx, tokenID, tokenSecret)`: constructor
  directo con token, sin pasar por un archivo de cuentas. Es un
  envoltorio fino de `Nuevo(ctx, cuentas.Perfil{...})`.
- Ejemplo runnable en `examples/credito/main.go`: lee
  `MODAL_TOKEN_ID` / `MODAL_TOKEN_SECRET` del entorno, crea el
  cliente y muestra el resumen de credito.
- README: seccion "Uso como libreria" con el `go get`, el ejemplo de
  import y la lista de paquetes publicos.

## Verificacion externa

Modulo consumidor en `/tmp/mcg-consumidor` (fuera del repo) con
`replace github.com/ThowiLabs/modal-cuentas-go => <repo local>`:
importa `modalapi`, `cuentas` y `costos`, compila y corre funciones
puras (`cuentas.MascararToken`, `costos`...). Prueba de que otro
proyecto puede importarlo como libreria.

## Alcance y notas

- La API exportada pasa a ser un compromiso publico: mantenerla
  estable y no romperla sin subir version (tag).
- Las dependencias de la libreria (SDK de Go de Modal, gRPC,
  go-toml) pasan a ser dependencias transitivas de quien la importe,
  compiladas dentro: sigue siendo 0 dependencias externas en runtime.
- El deploy remoto sigue facturando el sandbox en la nube de Modal,
  igual que en el CLI.
