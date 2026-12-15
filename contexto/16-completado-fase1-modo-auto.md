# 16. Completado Fase 1: cuentas usar + cuentas modo

## Cambios

- `cmd/cuentas.go`: `usar` como alias de `activa`; nuevo subcomando
  `modo` (mostrar / auto / manual, con `--json`).
- `cuentas.toml.example`: tabla `[modo]` con `auto = false`.
- README y ayuda de `main.go`: comandos nuevos documentados.

## Verificado

- `go test ./...` verde, `go vet` limpio, `GOOS=windows` verde,
  `gofmt` limpio.
