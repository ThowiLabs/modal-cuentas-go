# 04 - Limite global para todas las cuentas (completado)

## Summary

`cuentas limite --todas <monto>` ahora pone el mismo limite a todas
las cuentas modificando los limites propios que hubiera al valor
global (antes solo cambiaba `por_defecto` y borraba los propios), y
`cuentas limite` sin argumentos lista el limite efectivo de cada
cuenta distinguiendo su origen: global (`por_defecto`) o especifico
por cuenta.

## Description

Trabajo solo en la Dell por el MCP, proyecto
`C:\Users\Admin\Desktop\modal-cuentas-go`, autor de los commits ThowiLabs
<291061271+ThowiLabs@users.noreply.github.com>. Sin push: cambios
comiteados en local. Solo lectura contra la API real; no se despliega
ni se detiene nada real. No se toca el toml real de Cristian
(`C:\Users\Admin\Desktop\modal-cuentas\modal.toml`): las pruebas
de escritura se hacen sobre una copia de prueba con cuentas y tokens
falsos, borrada despues.

### Comportamiento pedido por Cristian

- `cuentas limite <cuenta> <monto>`: limite especifico para esa
  cuenta, como ahora.
- `cuentas limite --todas <monto>`: limite global para TODAS las
  cuentas. Si algunas cuentas ya tienen valores especificos, esos
  valores SE MODIFICAN al valor global (el global sobrescribe los
  especificos, no solo cambia el defecto). Despues todas las cuentas
  quedan con el mismo limite.
- `cuentas limite` (listar): muestra el limite efectivo de cada
  cuenta y distingue cual es global y cual es especifico por cuenta.

### Plan

- Limites (`internal/cuentas/limites.go`): `EstablecerLimiteTodas`
  pone `por_defecto` y fija cada limite propio que exista al mismo
  monto, en vez de borrarlo; metodo nuevo `Origen` que dice si el
  limite efectivo de una cuenta es global o especifico. `Para` y el
  calculo de usable (`usable = max(0, limite - gastado)`) no cambian:
  con el global aplicado, el limite propio vale lo mismo que el
  defecto, asi que `credito`, `horas` y `reporte` siguen correctos.
- Comando (`cmd/cuentas.go`): `cuentas limite` sin argumentos lista
  CUENTA / LIMITE / ORIGEN; ayuda de `--todas` actualizada.
- Pruebas sobre una copia de prueba del toml (cuentas y tokens
  falsos, nunca el toml real): limite especifico a una cuenta, luego
  `--todas` y comprobar que el especifico quedo modificado al global
  (y que sigue en el archivo con ese valor); luego un especifico de
  nuevo y comprobar que solo esa cuenta cambia; listado con origen.
  `go vet`, `gofmt`, `go test ./...` y binario estatico
  `CGO_ENABLED=0` (`modal-cuentas-go.exe`).
- Documentacion: README (seccion de limites), `cuentas.toml.example`,
  contexto/04. Version 0.3.1.
- Commit en espanol (Summary/Description), SIN push.

### Implementado

- Limites (`internal/cuentas/limites.go`): `EstablecerLimiteTodas`
  pone `por_defecto` y fija cada limite propio que exista al mismo
  monto, en vez de borrarlo; metodo nuevo `Origen` ("especifico"
  si la cuenta tiene clave propia en [limites], "global" si usa
  `por_defecto`). `Para` y el calculo de usable (`usable = max(0,
  limite - gastado)`) no cambian, asi que `credito`, `horas` y
  `reporte` siguen correctos sin tocarlos.
- Pruebas unitarias nuevas (`internal/cuentas/limites_test.go`):
  el global modifica los propios al valor global, el origen
  global/especifico antes y despues del global, y un especifico
  despues del global solo cambia esa cuenta.
- Comando (`cmd/cuentas.go`): `cuentas limite` sin argumentos
  lista CUENTA / LIMITE / ORIGEN; ayuda de `--todas` actualizada
  (los limites propios pasan a valer ese monto).
- Version 0.3.1 (`main.go`). Documentacion: README (seccion de
  limites), `cuentas.toml.example` (comentario de `--todas`),
  contexto/04.
- `go vet` limpio, `gofmt` limpio, binario estatico
  `CGO_ENABLED=0` (`modal-cuentas-go.exe`, 0.3.1).

### Verificado (2026-11-27, sobre una copia de prueba del toml en
C:\Windows\TEMP\modal-cuentas-test.toml, con cuentas y tokens
falsos; borrada despues)

- Listado inicial: cuenta-a $10.00 especifico, cuenta-b $20.00
  especifico, cuenta-c $29.00 global.
- `cuentas limite cuenta-a 15`: solo cuenta-a cambia ($15.00
  especifico); cuenta-b y cuenta-c igual.
- `cuentas limite --todas 25`: las tres en $25.00; el archivo
  queda con `cuenta-a = 25.0`, `cuenta-b = 25.0` y
  `por_defecto = 25.0` (los especificos se modificaron, no se
  borraron). Listado: cuenta-a y cuenta-b especifico, cuenta-c
  global.
- `cuentas limite cuenta-b 12` tras el global: solo cuenta-b
  cambia ($12.00); cuenta-a $25.00, cuenta-c $25.00 global.
- Errores: cuenta inexistente, monto 0 en especifico y monto 0
  en `--todas` (los tres con error y sin tocar el archivo).
- `cuentas listar` con la copia: muestra LIMITE $25.00 / $12.00 /
  $25.00.
- `go test ./...`: ok en internal/cuentas (3 pruebas nuevas).

### No verificado en vivo (a proposito)

- `cuentas limite` contra el toml real de Cristian: el toml real
  quedo intacto (793 bytes, modificado 27/11/2026 02:36 p. m.,
  antes de esta tarea); todas las escrituras fueron sobre la
  copia de prueba, borrada despues.
- `credito`/`horas`/`reporte` contra la API real: el calculo de
  usable no cambio (`Para` intacto), asi que no se re-verifico
  contra la API en esta tarea.
