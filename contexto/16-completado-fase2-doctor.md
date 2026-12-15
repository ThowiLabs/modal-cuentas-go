# 16. Completado Fase 2: doctor

## Cambios

- `cmd/doctor.go` (+ test de permisos): comando `doctor` con 7
  revisiones y salida `--json`.
- `cmd/comun.go`: `var Version` para el paquete cmd.
- `main.go`: `cmd.Version = Version`, caso `doctor` y ayuda.
- README: sección "Doctor".

## Verificado

- `go test ./...` verde, `go vet` limpio, `GOOS=windows` verde,
  `gofmt` limpio.
