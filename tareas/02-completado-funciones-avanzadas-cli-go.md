# 02 - Funciones avanzadas del CLI en Go (completado)

## Summary

Implementar en modal-cuentas-go todas las funciones avanzadas que el CLI
original de Modal no tiene nativamente: totales de credito con tope usable
de $29 por cuenta, proyeccion de horas por GPU, historial de gasto por dia
con guardado local, alarmas de credito, costo estimado antes de desplegar,
inventario de apps en todas las cuentas, detener/iniciar varias apps a la
vez, buscar app por nombre sin saber la cuenta, metricas y registros de una
app, copiar/abrir URL, desplegar el mismo proyecto en varias cuentas con
registro local de despliegues, verificar credito antes de desplegar, listar
volumenes con su tamano, cambiar de cuenta activa, ver cuentas sin uso o
con credito intacto, y exportar reporte a JSON y CSV. Modo portable total
por defecto.

## Description

Trabajo solo en la Dell por el MCP, proyecto
`C:\Users\Admin\Desktop\modal-cuentas-go`, autor de los commits ThowiLabs
<291061271+ThowiLabs@users.noreply.github.com>. Sin push: cambios
comiteados en local.

### Implementado

- Creditos y costos (`cmd/credito.go`, `internal/costos/costos.go`):
  `credito --total` (gastado, libre y usable con tope $29 por cuenta),
  proyeccion de horas por GPU (T4 ~$0.91/h, L4 ~$1.12/h, L40S
  ~$2.27/h, totales), `credito historial` por dia con el RPC
  WorkspaceBillingReport (resolucion `d`), `credito guardar` y
  `credito historial --local` (instantaneas en `gasto-historial.json`
  junto al ejecutable), alarmas con `--alarma-cuenta` y `--alarma-total`
  o `[alarmas]` en el toml.
- Apps (`cmd/apps.go`): `apps buscar <texto>`, `apps detener` e
  `apps iniciar` con varias apps y confirmacion unica con `--si`,
  `apps metricas` (AppStats del SDK), `apps registros` (logs del SDK,
  prefiere el servidor `serve`), `apps url` con `--copiar` y `--abrir`.
- Proyectos (`cmd/proyectos.go`): `proyectos desplegar` con `--cuentas
  a,b`, verificacion de credito antes de desplegar (costo estimado de
  1 h, `--horas` para cambiarlo), `proyectos estimar`, `proyectos
  listar` (registro en `despliegues.json` junto al ejecutable),
  `proyectos volumenes [--con-tamano]`.
- Cuentas (`cmd/cuentas.go`, `internal/cuentas/avanzado.go`):
  `cuentas activa <nombre>`, `cuentas sin-uso`.
- Reporte (`cmd/reporte.go`): `reporte [--formato json|csv] [--salida
  RUTA]`, sin tokens.
- Estado local portable (`internal/estado/estado.go`):
  `gasto-historial.json` y `despliegues.json` junto al ejecutable, en
  `.gitignore`.
- API nueva (`internal/modalapi/avanzado.go`): ResumenCreditoDesde,
  InformeGasto, ListarVolumenes (RPC VolumeList), TamanoVolumen
  (VolumeListFiles recursivo, limite 100000 entradas, parcial marcado
  con `~`), EstadisticasApp, RegistrosApp.
- Version 0.2.0. `go vet` limpio, binario estatico `CGO_ENABLED=0`
  (`modal-cuentas-go.exe`, ~30 MB).

### Hallazgos (ver contexto/02-funciones-avanzadas.md)

- `WorkspaceBillingReport` solo acepta resolucion `d` o `h`; `day` da
  `InvalidArgument`.
- `SharedVolumeList` devuelve vacio aunque haya volumenes; el RPC
  correcto es `VolumeList`, el que usa el cliente de Python.
- La API no expone el tamano de un volumen: se suma archivo por
  archivo con `VolumeListFiles` recursivo.
- El mapa de metadata de AppList no tiene orden estable: para los
  registros hay que elegir la funcion (`serve` primero), no
  `Funciones[0]`.

### Verificado contra la API real (2026-11-27, solo lectura)

- `credito --total`: 8 cuentas, $95.25 gastado / $144.75 libre /
  $143.41 usable; T4 157.6 h, L4 128.0 h, L40S 63.2 h.
- `credito historial --dias 7`: $90.73 (2026-11-20 a 2026-11-27),
  pico 2026-11-25 $37.70. `credito guardar` + `historial --local`
  funcionan.
- Alarmas: con limites $100/$500 avisan de las 8 cuentas y del total.
- `cuentas sin-uso`: cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo, cuenta-ejemplo.
- `cuentas activa`: cuenta-ejemplo activada y restaurada a cuenta-ejemplo.
- `apps listar` / `buscar bonsai`: 5 apps; URL real de Ternary Bonsai
  resuelta. `apps detener` multi e `iniciar` en seco, sin tocar nada.
- `apps metricas` ternary-bonsai-27b: 158 llamadas, 158 correctas, 3
  contenedores. `apps registros`: lineas reales de `/v1/chat/completions`.
- `proyectos volumenes --con-tamano`: 12 volumenes (qwen-models 16.2
  GB, ternary-bonsai-models 7.0 GB, neo-tts-studio 24.5-51.3 GB).
- `proyectos estimar`: neo_tts_modal_app.py, T4, 2 h -> $1.82;
  cuenta-ejemplo libre $30.00, alcanza.
- `proyectos desplegar --seco --cuentas cuenta-ejemplo,cuenta-ejemplo`: plan
  correcto, nada desplegado.
- `reporte` JSON (8 cuentas, 5 apps, 12 volumenes) y CSV, sin tokens.

### No verificado en vivo (a proposito)

- `apps detener` / `apps iniciar` con `--si`, `proyectos desplegar`
  real y `cuentas agregar` con token real: no se ejecutaron contra
  apps ni cuentas reales en esta tarea. `apps url --copiar` y
  `--abrir` no se probaron porque pisan el portapapeles y abren el
  navegador.
- Despliegue nativo en Go: sigue sin ser viable; se delega a
  `modal deploy` del CLI de Python (README del SDK de Go).
