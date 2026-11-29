# 05 - JSON a todo y guardia de apagado por credito

## Decisiones de diseno

### Salida JSON

- Cada comando con `--json` emite un solo valor JSON en stdout (objeto
  o arreglo) con sangria de dos espacios, igual que los comandos que ya
  tenian `--json` (`credito`, `credito historial`, `apps listar`,
  `apps metricas`, `precios`, `horas`, `reporte --formato json`).
- Los errores van a stderr y salen con codigo 1; el mal uso (flags o
  argumentos invalidos) sale con codigo 2. Sin `--json` el
  comportamiento de texto no cambia.
- Los esquemas usan campos en espanol y valores numericos en dolares
  (no cadenas con `$`). Los errores por cuenta van en el campo `error`
  del item, sin romper el JSON.
- `credito --json` sin `--total` sigue siendo un arreglo por cuenta
  (no se rompe lo que ya lo consumia). Con `--total` anade un objeto
  con `cuentas`, `totales` y `proyecciones_horas`.
- `proyectos desplegar --json` captura la salida de `modal deploy` en
  un buffer y la incluye como campo `salida`; sin `--json` sigue
  volcandola en directo a stdout/stderr como antes.
- `reporte` no cambia: ya tiene `--formato json|csv`.

### Guardia (`apps guardia`)

- La guardia es un proceso aparte por app vigilada. `start` re-ejecuta
  el propio binario con el subcomando interno `vigilar` (no es un
  comando para usar a mano): en Windows con proceso separado
  (DETACHED_PROCESS), en unix con sesion propia. Su salida va a un
  `.log` junto a la config; su estado a un `.estado.json` junto a la
  config (mismo nombre base que el JSON de configuracion).
- El JSON de configuracion es el contrato para lanzar el servicio:
  `app`, `cuenta` (opcional), `libre_minimo`, `intervalo_segundos`
  (60), `hook` (opcional), `espera_segundos` (30),
  `espera_maxima_segundos` (60), `hook_timeout_segundos` (120),
  `abortar_si_hook_falla` (false). `crear` no toca la API: solo valida
  los numeros y escribe el archivo.
- La cuenta se resuelve en `start`: si la config trae `cuenta` se usa
  esa; si no, se busca la app en todas las cuentas y tiene que haber
  una sola coincidencia (si hay varias, error pidiendo `--cuenta`).
- El libre se calcula igual que en `credito`: presupuesto mensual de
  la cuenta menos gastado del ciclo en curso (RPC
  WorkspaceBillingSummary). La facturacion de Modal lleva minutos de
  retraso: cuando la guardia ve $0.50 el real puede ser algo menos;
  conviene dejar margen en el umbral.
- El hook es un script local del usuario (el CLI no lo escribe): se
  ejecuta por extension (.bat/.cmd con `cmd /c`, .ps1 con powershell,
  .sh con sh, resto directo) con las variables de entorno
  MODAL_CUENTAS_APP_ID, MODAL_CUENTAS_APP_URL, MODAL_CUENTAS_CUENTA,
  MODAL_CUENTAS_CREDITO_LIBRE y MODAL_CUENTAS_UMBRAL. Asi el script
  puede avisar por HTTP a la app sin hardcodear la URL.
- Secuencia de apagado: hook (con timeout) -> espera de gracia ->
  sondeo del estado de la app cada 5 s -> si sigue prendida al cumplir
  espera_maxima desde la senal, parada en seco por la API de Modal
  (App.Stop, igual que `apps detener`). Si la app se detiene sola en
  esa ventana, no se fuerza nada.
- Casos borde (criterio seguro):
  - Libre ya por debajo del umbral al arrancar: avisar y salir sin
    apagar. La app puede estar prendida a proposito para sacar cosas
    con ese resto.
  - App ya detenida al arrancar: avisar y salir.
  - Fallo al consultar el credito: reintentar 3 veces con 10 s entre
    intentos y seguir vigilando sin apagar. Nunca se apaga por un error
    de lectura.
  - Hook fallido o con timeout: se registra el error y se apaga igual,
    salvo `--abortar-si-hook-falla`, que aborta ese intento y reintenta
    en el siguiente intervalo.
  - App borrada durante la vigilancia: se registra y la guardia termina
    con error (no hay nada que vigilar).
- La guardia nunca vuelve a prender la app. Solo apaga y termina.
- Sin persistencia ante reinicios, por decision de Cristian: si la PC
  se apaga, la guardia muere. Quien la instale se encarga de su propio
  .service/systemd/Task Scheduler segun el sistema. Esta tarea no crea
  ninguna tarea programada ni servicio.

## Esquemas JSON (campos)

- credito: cuenta, gastado, libre, limite, usable, presupuesto,
  cobro_real, creditos_aplicados, desglose?, ajustes?, error?
- cuentas listar: cuenta, limite, origen, activa.
- cuentas sin-uso: cuenta, gastado, libre, estado.
- cuentas limite (listar): cuenta, limite, origen; (fijar):
  cuenta, limite o todas, limite, cuentas.
- apps (listar/buscar): cuenta, app, id, estado, tareas, urls?,
  funciones?.
- apps detener/iniciar: cuenta, app, id, estado, tareas, ejecutado,
  url? (iniciar), no_encontradas?.
- apps registros: cuenta, app, funcion, registros [{fecha, fuente,
  mensaje}].
- apps url: cuenta, app, id, url, urls, copiada, abierta.
- proyectos estimar: archivo, app, gpu, tarifa_por_hora, horas,
  costo_estimado, cuenta?, libre?, alcanza?.
- proyectos desplegar: cuenta, app, archivo, costo_estimado,
  desplegado, url?, salida?, seco?.
- proyectos listar: fecha, proyecto, archivo, cuenta, app?, url?.
- proyectos volumenes: cuenta, volumen, id, creado, tamano?,
  tamano_bytes?, archivos?, parcial?.
- guardia crear: config, app, cuenta, libre_minimo.
- guardia estado: config, app, app_id, cuenta, libre_minimo,
  corriendo, pid, ultimo_credito_libre, ultimo_chequeo, disparado,
  activa, error?.

## Verificado en esta tarea

(Pendiente de completar al terminar la implementacion.)

## Resultado

Implementado y verificado el 2026-11-29 (v0.4.0, commit local, sin push):
JSON en todos los comandos, guardia `apps guardia` completa con hook y
espera configurable, README y skill actualizados. En revision se
corrigieron la linea del regex `reNombreApp` (barras de mas en las
clases, restaurada a HEAD) y los errores por cuenta de
`credito historial --json` y `apps listar --json` (ahora van a stderr).
El toml real quedo intacto (793 bytes, 27/11/2026 14:36) y ninguna
guardia quedo corriendo. Pendiente en vivo a proposito: `cuentas
agregar --json` (escribe junto al ejecutable) y `apps guardia start`
contra la API real.
