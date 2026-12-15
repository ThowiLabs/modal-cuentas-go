# 16. Completado Fase 4: comodidad diaria

## Cambios

- `cmd/apps.go`: `--todas` en detener/eliminar, `--seguir` en
  registros, subcomando `apps abrir`.
- `cmd/completion.go` (+ tests): árbol de comandos y generadores
  bash/zsh/fish/powershell.
- README (Apps, Completado de shell) y ayuda de `main.go`.

## Verificado

- `go test ./...` verde, `go vet` limpio, `GOOS=windows` verde,
  `gofmt` limpio.
