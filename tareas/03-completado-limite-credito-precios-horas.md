# 03 - Limite de credito por cuenta y precios/horas (completado)

## Summary

Limite de gasto configurable por cuenta en modal-cuentas-go
(`cuentas limite <cuenta> <monto>` y `cuentas limite --todas <monto>`,
guardado en la seccion [limites] del toml portable, por defecto $29),
que `credito`/`credito --total` y `reporte` usan para calcular lo
usable (usable = max(0, limite - gastado)) con avisos de cerca/sobre
el limite; y dos comandos nuevos: `precios` (lista de precios por GPU
con costo total GPU + CPU + RAM) y `horas <gpu> [--cuenta NOMBRE]`
(cuantas horas alcanza esa GPU con el credito en vivo de la API y el
limite de cada cuenta). Los precios se toman de la pagina oficial de
Modal (modal.com/pricing), con actualizacion en vivo y cache de 24 h
en `precios.json`; la API de Modal no expone precios en tiempo real.
Version 0.3.0.

## Description

Trabajo solo en la Dell por el MCP, proyecto
`C:\Users\Admin\Desktop\modal-cuentas-go`, autor de los commits ThowiLabs
<291061271+ThowiLabs@users.noreply.github.com>. Sin push: cambios
comiteados en local. Solo lectura contra la API real; no se desplego ni
se detuvo nada real.

### Implementado

- Limites (`internal/cuentas/limites.go`, `cmd/cuentas.go`): tabla
  [limites] en el toml (`por_defecto` + una clave por cuenta), lectura
  y escritura sin tocar los tokens; `cuentas limite` sin argumentos
  lista los limites; `cuentas limite --todas` pone `por_defecto` y
  quita los limites propios; `cuentas listar` muestra la columna
  LIMITE. Montos validados (numero mayor que cero, cuenta existente).
- Credito (`cmd/credito.go`, `cmd/reporte.go`): usable por cuenta con
  su limite propio (usable = max(0, limite - gastado)); columna LIMITE
  en `credito` y campo `limite` en `credito --json` y en `reporte`
  (JSON y CSV); avisos de cerca (usable <= max($2, 10% del limite)) y
  sobre el limite (usable $0). Cambio de definicion respecto a v0.2.0:
  antes era min(libre, 29); ver contexto/03.
- Precios (`internal/costos/costos.go`, `internal/costos/precios.go`,
  `cmd/precios.go`): tabla completa de 11 GPUs con precio solo-GPU y
  total (4 CPU + 16 GiB, ~$0.32/h; CPU $0.04716/core-h, RAM
  $0.007992/GiB-h); `precios --actualizar` trae las tarifas por
  segundo en vivo de modal.com/pricing y las guarda en `precios.json`
  junto al ejecutable (cache 24 h, en `.gitignore`); sin actualizar,
  usa la tabla incluida, con fuente y fecha visibles. `horas <gpu>
  [--cuenta NOMBRE]` con credito en vivo de la API y limite por
  cuenta. `proyectos estimar` acepta ahora todas las GPUs de la tabla.
- Version 0.3.0. `go vet` limpio, `gofmt` limpio, binario estatico
  `CGO_ENABLED=0` (`modal-cuentas-go.exe`).
- Documentacion: README (secciones de limites y precios/horas),
  `cuentas.toml.example` (ejemplo de [limites]), contexto/03.

### Verificado contra la API real (2026-11-27, solo lectura)

- `precios`: 11 totales correctos (T4 $0.91, L4 $1.12, A10 $1.42,
  L40S $2.27, A100 40 GB $2.42, A100 80 GB $2.82, H100 $4.27,
  H200 $4.86, B200 $6.57, B300 $7.42, RTX PRO 6000 $3.35).
- `precios --actualizar`: trajo las 11 tarifas en vivo de
  modal.com/pricing (2026-11-27 21:05 UTC); el cache posterior dio los
  mismos totales que la tabla incluida.
- `cuentas limite` sobre una copia del toml: listar, `cuenta-ejemplo 10`,
  `cuenta-ejemplo 1`, `cuenta-ejemplo 5`, `--todas 29`; errores de cuenta
  inexistente, monto 0 y monto no numerico.
- `credito --total` con la copia: cuenta-ejemplo usable $10.00 (limite $10);
  cuenta-ejemplo usable $0.00 + AVISO sobre su limite (gastado $31.66);
  cuenta-ejemplo y cuenta-ejemplo tambien sobre su limite de $29
  (gastado $30.86 y $30.14); total usable $122.59 en esa prueba.
- Aviso de cerca: cuenta-ejemplo con limite $5, usable $1.59.
- `horas L4` (todas): usable total $141.59 -> 126.4 h; `horas H100
  --cuenta cuenta-ejemplo`: $25.57 -> 6.0 h; `horas A100-80GB --cuenta
  cuenta-ejemplo`: $29.00 -> 10.3 h; GPU desconocida da error con la lista.
- `credito --json --cuenta cuenta-ejemplo`: campo "limite": 29.
- `reporte` JSON: 8 cuentas con limite 29, limite total 232.
- `proyectos estimar --gpu A10 --horas 2`: $1.42/h -> $2.84.

### Hallazgos (ver contexto/03-limites-precios-horas.md)

- La pagina oficial publica las tarifas por segundo en el HTML
  servido (spans sr-only junto al nombre de la GPU): la actualizacion
  en vivo funciona sin JavaScript. Los nombres llevan sufijos
  ("H100 SXM5", "H200 SXM") que el normalizador quita por prefijo.
- El total en vivo salia $0.01 bajo en las A100 por el orden de
  redondeo: se redondea primero el precio solo-GPU a centavos y luego
  se suma el acompanamiento.
- Gastado en vivo 2026-11-27: cuenta-ejemplo $30.86, cuenta-ejemplo $31.66 y
  cuenta-ejemplo $30.14 ya superaron los $30 mensuales; su
  usable con limite $29 es $0.

### No verificado en vivo (a proposito)

- `cuentas limite` contra el toml real de Cristian: las pruebas de
  escritura se hicieron sobre una copia (`modal-test.toml`, borrada
  despues); el toml real quedo intacto, sin seccion [limites].
- `precios --actualizar` con la pagina caida o con formato cambiado:
  el codigo devuelve error sin tocar el cache, pero ese camino no se
  probo contra la pagina real.
