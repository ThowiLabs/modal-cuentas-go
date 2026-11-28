# 04 - Limite global para todas las cuentas

## Fecha

2026-11-27

## Objetivo

Que `cuentas limite --todas <monto>` ponga el mismo limite a todas
las cuentas modificando los limites propios al valor global (antes
solo cambiaba `por_defecto` y borraba los propios), y que
`cuentas limite` sin argumentos distinga el origen de cada limite
(global o especifico por cuenta).

## Decisiones tomadas

- El global sobrescribe los especificos EN EL ARCHIVO: cada clave
  propia de `[limites]` pasa a valer el monto global, y `por_defecto`
  tambien. No se borra ninguna clave propia. Asi, despues de
  `--todas`, el archivo muestra cada cuenta con el mismo limite y
  ninguna conserva un tope distinto.
- Origen en el listado: una cuenta es "especifica" si tiene clave
  propia en `[limites]` (aunque su valor coincida con el global) y
  "global" si usa `por_defecto`. Es el origen del valor, no una
  comparacion de valores.
- `Para` y el calculo de usable no cambian: `usable = max(0, limite -
  gastado)`. Con el global aplicado, el limite propio vale lo mismo
  que el defecto, asi que `credito`, `horas` y `reporte` siguen
  correctos sin tocarlos.
- Version 0.3.1 (cambio de comportamiento de un comando existente).
- Pruebas solo sobre una copia de prueba del toml con cuentas y
  tokens falsos; el toml real de Cristian no se toca ni se copia.

## Arquitectura actual

- `internal/cuentas/limites.go`: lectura/escritura de `[limites]`
  (`LeerLimites`, `Para`, `Origen`, `EstablecerLimite`,
  `EstablecerLimiteTodas`, `guardarLimites`).
- `cmd/cuentas.go`: subcomando `cuentas limite` (listar, especifico,
  `--todas`).
- `credito`, `horas` y `reporte` usan `LeerLimites` + `Para` para el
  usable; no se tocan en esta tarea.

## Librerias usadas

- `github.com/pelletier/go-toml/v2` (ya instalada; lectura y
  escritura del toml).

## Archivos importantes modificados

- `internal/cuentas/limites.go`
- `internal/cuentas/limites_test.go` (nuevo, pruebas del limite
  global y del origen)
- `cmd/cuentas.go`
- `main.go` (version 0.3.1)
- `README.md` (seccion de limites)
- `cuentas.toml.example` (comentario de `--todas`)
- `contexto/04-limite-global-todas.md` (este archivo)
- `tareas/04-en-proceso-limite-global-todas.md`

## Problemas encontrados

- El comportamiento anterior de `--todas` borraba los limites
  propios y solo dejaba `por_defecto`: el resultado efectivo era
  el mismo (todas con el mismo limite), pero el archivo perdia
  los limites propios y no se veia que el global los hubiera
  sobrescrito.
- El listado no distinguia el origen del limite: no se sabia si
  una cuenta usaba `por_defecto` o tenia limite propio.

## Soluciones implementadas

- `EstablecerLimiteTodas` ahora fija cada clave propia que exista
  al monto global (en vez de borrarla) y pone `por_defecto` al
  mismo monto.
- Metodo nuevo `Limites.Origen`: "especifico" si la cuenta tiene
  clave propia, "global" si usa `por_defecto`; el listado de
  `cuentas limite` muestra la columna ORIGEN.
- Pruebas unitarias en `internal/cuentas/limites_test.go` y
  pruebas del CLI sobre una copia de prueba del toml (cuentas y
  tokens falsos, borrada despues).

## Pendientes

- Ninguno en esta tarea. El push del commit queda pendiente de
  la autorizacion de Cristian (sin push, como se pidio).

## Proximos pasos

- Implementar, probar sobre la copia de prueba, comitear sin push y
  marcar la tarea como completada.
