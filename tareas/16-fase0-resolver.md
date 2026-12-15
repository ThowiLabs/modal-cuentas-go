# 16. Fase 0: resolver de cuenta + errores con sugerencias

## Qué se hizo

- `cuentas/modo.go`: tabla `[modo]` con `auto = true/false`
  (`LeerModo`, `EstablecerModo`), siguiendo el patrón de
  `[limites]`/`[alarmas]`. Sin tabla, manual. Con tests.
- `cmd/resolver.go`: `resolverCuentaUnica` (precedencia --cuenta >
  --auto > [modo] auto > activa > única > selector > error claro),
  `filtrarCuentas` (para comandos que miran todas: --cuenta o --auto
  estrechan, sin nada todas), `elegirAuto` (menor usable que alcance
  el costo; desempate activa, luego nombre), `usablesCuentas`,
  `sugerirCuentas`. Con tests de las partes puras.
- `cmd/selector.go`: selector con flechas (x/term en modo raw,
  ↑/↓ o j/k, Enter, Esc/Ctrl+C cancela). Solo si hay terminal.
- `x/term v0.45.0` pasa a dependencia directa (estaba transitiva).
- `verificarCredito` ahora sugiere cuentas con usable suficiente
  cuando la elegida no alcanza.
- `--auto` en: desplegar, estimar, volumenes, credito (+ historial
  y guardar) y los 8 subcomandos de apps. `desplegar` ya no exige
  `--cuenta`: sin ella resuelve con el resolver (activa, auto,
  única o selector).
- `estimar` compara contra la cuenta auto-elegida cuando se pide
  `--auto` o el modo persistente está activo; sin comparación sigue
  funcionando sin archivo de cuentas.

## Decisiones tomadas al implementar

- Los listados (`credito`, `apps listar/buscar`, `volumenes`)
  siguen mostrando todas las cuentas por defecto; el modo
  persistente NO los estrecha (auto es decidir dónde gastar, y
  listar no gasta). Solo `--auto` de una vez los estrecha a una.
- El selector se implementó en esta fase (y no en la Fase 4) porque
  el resolver lo necesita para estar completo; la Fase 4 lo
  verificará en PTY junto al resto de comodidad.
- `EstablecerModo` corrige el mapa nil con archivo vacío (el mismo
  patrón de `guardarLimites` fallaría igual; no se tocó por estar
  fuera de alcance).

## Verificación

- `go test ./...` verde (nuevos tests: modo, elegirAuto,
  sugerencias, resolver, filtrar).
- `go vet` limpio, `GOOS=windows go build` verde.
