# 16. Completado Fase 0: resolver de cuenta + errores con sugerencias

## Cambios

- `cuentas/modo.go` (+ tests): `[modo] auto` persistente.
- `cmd/resolver.go` (+ tests): resolver con precedencia completa,
  auto-pick por menor usable, sugerencias con usables.
- `cmd/selector.go`: selector con flechas (x/term raw).
- `cmd/proyectos.go`: `--auto` en desplegar/estimar/volumenes;
  desplegar sin `--cuenta` obligatoria; `verificarCredito` con
  sugerencias.
- `cmd/credito.go`, `cmd/apps.go`: `--auto` en credito (+ historial,
  guardar) y en los 8 subcomandos de apps.
- `go.mod`/`go.sum`: `golang.org/x/term v0.45.0` como dependencia
  directa.
- README: sección "Cuenta por defecto y modo auto"; ayuda de
  `main.go` actualizada. Plan (`tareas/16-plan-friccion-cero.md`)
  commiteado con esta fase.

## Verificado

- `go test ./...` verde, `go vet` limpio, `GOOS=windows` verde,
  `gofmt` limpio.
- Pendiente para el final: humo con cuentas reales (desplegar sin
  --cuenta, --auto, estimar con auto, error con sugerencias) y PTY
  del selector.
