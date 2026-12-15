# 16. Fase 1: cuentas usar + cuentas modo

## Qué se hizo

- `cuentas usar <nombre>`: alias de `cuentas activa`, sin renombrar
  `activa`. La ayuda muestra las dos formas.
- `cuentas modo [auto|manual]`: consulta o fija el modo auto
  persistente ([modo] de la Fase 0). Sin argumento muestra el actual.
  Con `--json`: `{"auto": true, "modo": "auto", "archivo": ...}`.
- `cuentas.toml.example`: tabla `[modo]` documentada.
- README: sección "Cuenta por defecto y modo auto" completa con los
  comandos; ayuda de `main.go` actualizada.

## Verificación

- `go test ./...` verde, `go vet` limpio, `GOOS=windows` verde.
- Humo con cuentas reales al final de la v0.6.0 (modo auto
  persistente en desplegar y estimar).
