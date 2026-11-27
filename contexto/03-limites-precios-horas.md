# 03 - Limite de credito por cuenta y precios/horas

## Limites de gasto

- Tabla `[limites]` en el archivo de cuentas: `por_defecto` ($29) mas
  una clave por cuenta con limite propio. Lectura y escritura en
  `internal/cuentas/limites.go`; los tokens no se tocan (se reescribe
  el TOML entero como hace `EstablecerActiva`, mismo patron).
- Definicion de usable (cambio respecto a v0.2.0): antes era
  `min(libre, 29)` con libre = presupuesto - gastado; ahora es
  `usable = max(0, limite - gastado)`. Con limite $29 y gastado $3.41,
  el usable pasa de $26.59 a $25.59. Es la definicion pedida: el limite
  es un tope de gasto, no de saldo.
- Avisos en `credito`: sobre el limite (usable $0) y cerca del limite
  (usable <= max($2, 10% del limite)).
- `cuentas limite --todas <monto>` pone `por_defecto` y borra los
  limites propios, para que el tope sea de verdad igual para todas.

## Precios

- La API de Modal no expone precios en tiempo real (el billing da
  gasto, no tarifas). Fuente: modal.com/pricing, verificada 2026-11-27.
- La pagina oficial publica las tarifas por segundo en el HTML servido:
  el nombre de la GPU ("Nvidia H100 SXM5", "Nvidia A100, 80 GB") y la
  tarifa en el `<span class="sr-only">` que le sigue ("0.001097").
  `precios --actualizar` las trae en vivo con GET + regex, exige las 9
  GPUs principales y guarda `precios.json` junto al ejecutable (cache
  24 h). Si la pagina cambia de formato o no responde, error y el cache
  no se toca.
- Nombres de la pagina: "H100 SXM5" y "H200 SXM" llevan sufijo; el
  normalizador lo quita por prefijo. "A100" sin mas es la variante de
  40 GB (la de por defecto en Modal).
- CPU $0.0000131/core-s ($0.04716/h) y RAM $0.00000222/GiB-s
  ($0.007992/h). Acompanamiento estandar 4 CPU + 16 GiB = $0.3165/h
  (~$0.32/h). Totales redondeados a centavos: primero se redondea el
  precio solo-GPU a centavos y luego se suma el acompanamiento, para
  que la tabla en vivo coincida con la incluida (sin ese orden,
  A100-40GB salia $2.41 en vivo frente a $2.42 en la tabla incluida).
- Totales verificados: T4 $0.91, L4 $1.12, A10 $1.42, L40S $2.27,
  A100 40 GB $2.42, A100 80 GB $2.82, H100 $4.27, H200 $4.86,
  B200 $6.57, B300 $7.42, RTX PRO 6000 $3.35.

## Horas

- `horas <gpu>` usa el credito en vivo de la API (ResumenCredito, como
  `credito`) y el limite de cada cuenta: horas = usable / tarifa total.
  Nunca usa credito cacheado; los precios si pueden venir del cache de
  24 h de `precios.json` (con su fuente y fecha visibles en la salida).
- `proyectos estimar` ahora acepta todas las GPUs de la tabla
  (antes solo T4, L4, L40S tenian tarifa).

## Verificado contra la API real (2026-11-27, solo lectura)

- `precios`: tabla incluida con los 11 totales correctos.
- `precios --actualizar`: trajo las 11 tarifas en vivo de
  modal.com/pricing (2026-11-27 21:05 UTC) y el cache posterior dio los
  mismos totales que la tabla incluida.
- `cuentas limite` sobre una copia del toml: listar ($29 por defecto),
  `cuenta-ejemplo 10`, `cuenta-ejemplo 1`, `--todas 29` (restaura y borra los
  propios). Errores: cuenta inexistente, monto 0 y monto no numerico.
- `credito --total` con la copia: cuenta-ejemplo usable $10.00 (limite 10,
  gastado $0.00); cuenta-ejemplo usable $0.00 + AVISO sobre su limite
  (gastado $31.66, limite $1.00); cuenta-ejemplo y cuenta-ejemplo
  tambien sobre su limite de $29 (gastado $30.86 y $30.14); total
  usable $122.59 con la copia de prueba; proyeccion con las 11 GPUs.
- Aviso de cerca: cuenta-ejemplo con limite $5, gastado $3.41, usable
  $1.59 -> AVISO cerca de su limite.
- `horas L4` (todas): usable total $141.59 -> 126.4 h; `horas H100
  --cuenta cuenta-ejemplo`: $25.57 -> 6.0 h; `horas A100-80GB --cuenta
  cuenta-ejemplo`: $29.00 -> 10.3 h. GPU desconocida da error con la lista.
- `credito --json --cuenta cuenta-ejemplo`: incluye "limite": 29.
- `reporte` JSON: 8 cuentas con limite 29, limite total 232.
- `cuentas listar`: columna LIMITE con $29.00 por defecto.
- `proyectos estimar --gpu A10 --horas 2`: $1.42/h -> $2.84.
- `go vet` limpio, `gofmt` limpio, binario estatico CGO_ENABLED=0.

## Estado del credito en vivo (2026-11-27, ~15:05 CST)

- Gastado total $96.07 de $240 (8 cuentas x $30). cuenta-ejemplo $30.86,
  cuenta-ejemplo $31.66 y cuenta-ejemplo $30.14 ya superaron el
  presupuesto mensual de $30 (libre negativo); con limite $29 su usable
  es $0. cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo y cuenta-ejemplo siguen en $0.00
  gastado. cuenta-ejemplo $3.41-$3.43 (sube en vivo mientras se usa).
