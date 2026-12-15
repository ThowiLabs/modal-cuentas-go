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
- Selector en PTY real (`script` + config sintética de 2 cuentas
  falsas): Enter elige la primera, flecha abajo + Enter elige la
  segunda (el flujo sigue hasta la verificación de crédito, que
  falla por el token falso, como debe), Esc cancela con
  "seleccion cancelada".
- Pregunta del guardián: `confirmarDetener` con tests; el sondeo
  del guardián se verifica en el humo con cuentas reales.
