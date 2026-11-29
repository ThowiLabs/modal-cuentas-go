# 05 - Salida JSON a todo y guardia de apagado por credito (completado)

## Summary

`--json` en todos los comandos que no lo tenian (cuentas, apps buscar/detener/iniciar/registros/url, credito guardar, proyectos estimar/desplegar/listar/volumenes), con esquema estable por comando, errores a stderr y codigos 0/1/2. Y guardia nueva `apps guardia` (crear/start/estado/detener): vigila una app y la apaga sola cuando el credito libre de su cuenta baja del umbral, con hook opcional antes del apagado, espera configurable y parada en seco al pasar la espera maxima. Sin persistencia ante reinicios.

## Description

Trabajo solo en la Dell por el MCP, proyecto
`C:\Users\Admin\Desktop\modal-cuentas-go`, autor de los commits ThowiLabs
<291061271+ThowiLabs@users.noreply.github.com>. Sin push: cambios
comiteados en local. No se toca el toml real de Cristian
(`C:\Users\Admin\Desktop\modal-cuentas\modal.toml`): las pruebas se hacen
sobre una copia de prueba con cuentas y tokens falsos, borrada despues.
No se lanza ninguna guardia real contra apps reales: la vigilancia se
prueba con fakes en `go test` y con el toml falso (errores controlados).

### Comportamiento pedido por Cristian

- JSON en todo el CLI para automatizar scripts: con `--json` el stdout
  es solo JSON valido (sin texto humano), los errores van a stderr y los
  codigos de salida son 0 ok / 1 error / 2 mal uso.
- Guardia donde se pasa el id de la app para que se apague sola al haber
  solo X creditos libres (ej. $0.50), asi despues se puede prender a mano
  y con esos creditos sacar lo que se necesite. La guardia nunca vuelve
  a prender la app.
- Opcion de ejecutar un script antes del apagado, para mandarle una
  senal por HTTP a la app y que tenga unos segundos para guardar todo.
  La espera en segundos es configurable por parametro.
- Un JSON de configuracion para lanzar el servicio (`guardia start
  --config guardia.json`); si pasa un minuto de retraso desde la senal
  y la app sigue prendida, se detiene en seco.
- Documentacion del CLI y del skill actualizadas.
- La persistencia ante reinicios NO entra en esta tarea: eso lo hace
  quien instale la guardia con su propio .service/systemd/Task Scheduler
  segun el sistema. No se crea ninguna tarea programada ni servicio.

### Plan

- JSON (`cmd/`): helper comun `imprimirJSON` en `cmd/comun.go`. Cada
  comando que faltaba gana `--json` con esquema estable en espanol:
  cuentas listar/agregar/activa/sin-uso/limite, credito guardar, apps
  buscar/detener/iniciar/registros/url, proyectos estimar/desplegar/
  listar/volumenes. `credito --json --total` anade totales y
  proyecciones. `proyectos desplegar --json` captura la salida de
  `modal deploy` en vez de volcarla a stdout. Sin `--json` nada cambia.
- Guardia (`internal/guardia/` + `cmd/guardia.go`):
  `apps guardia crear --app X --libre-minimo 0.50 [--cuenta Y]
  [--intervalo 60] [--hook RUTA] [--espera 30] [--espera-maxima 60]
  [--hook-timeout 120] [--abortar-si-hook-falla] [--salida RUTA]`
  genera el JSON de configuracion (app, cuenta opcional, libre_minimo,
  intervalo_segundos, hook, espera_segundos, espera_maxima_segundos,
  hook_timeout_segundos, abortar_si_hook_falla).
  `apps guardia start --config RUTA [--primer-plano] [--json]` lanza la
  guardia en fondo (re-ejecuta el binario con el subcomando interno
  `vigilar`, proceso separado, registro en .log junto a la config) y
  guarda el estado junto a la config (pid, app, cuenta, umbral,
  ultimo_credito_libre, ultimo_chequeo, disparado).
  `apps guardia estado` y `apps guardia detener` leen ese estado.
- Bucle de la guardia: cada intervalo consulta el libre de la cuenta
  duena de la app (misma fuente que `credito`: presupuesto - gastado).
  Al llegar a libre <= libre_minimo: (a) ejecuta el hook si lo hay con
  las variables MODAL_CUENTAS_APP_ID, MODAL_CUENTAS_APP_URL,
  MODAL_CUENTAS_CUENTA, MODAL_CUENTAS_CREDITO_LIBRE y
  MODAL_CUENTAS_UMBRAL, con timeout; si falla o expira se registra el
  error y se apaga igual, salvo --abortar-si-hook-falla (entonces se
  aborta ese intento y se reintenta en el siguiente intervalo);
  (b) espera de gracia --espera; (c) si la app sigue prendida y ya paso
  --espera-maxima desde la senal, se detiene en seco por la API de Modal
  (mismo mecanismo que `apps detener`); (d) escribe el estado final
  (disparado) y termina. Nunca vuelve a prender la app.
- Casos borde (criterio seguro, documentado): si al arrancar el libre
  ya esta por debajo del umbral, avisar y salir sin apagar; si la
  consulta de credito falla, reintentar unas veces y seguir vigilando
  sin apagar; si la app ya esta detenida al arrancar, avisar y salir.
  Sin persistencia ante reinicios: si la PC se apaga la guardia muere;
  queda documentado como limitacion.
- Pruebas: `gofmt`, `go vet`, `go test ./...` (tests nuevos de la
  guardia con fakes y de los esquemas JSON), binario estatico
  `CGO_ENABLED=0`. Verificacion con toml falso (errores controlados) y
  `--help` con los comandos nuevos. Ninguna guardia queda corriendo.
- Documentacion: README (secciones de JSON y guardia, con ejemplo de
  hook .bat con curl), `skill/SKILL.md` (comandos nuevos, en ingles y
  generico), contexto/05. Version 0.4.0. Commit en espanol, sin push.

### Implementado

- JSON (`cmd/comun.go`): helper `imprimirJSON` (JSON con sangria a stdout,
  error de codificacion a stderr). `--json` en cuentas
  listar/agregar/activa/sin-uso/limite, `credito guardar`,
  `credito --json --total` (objeto con cuentas, totales y
  proyecciones_horas), apps buscar/detener/iniciar/registros/url,
  proyectos estimar/desplegar/listar/volumenes. Sin `--json` la salida de
  texto no cambia. `proyectos desplegar --json` captura la salida de
  `modal deploy` en un buffer y las lineas de progreso van a stderr.
  `credito guardar --json` emite `{guardadas, archivo}` y el aviso de
  guardado va a stderr. Los errores por cuenta van a stderr en modo JSON
  (buscar, detener, iniciar, listar, registros, url, historial,
  volumenes) o en el campo `error` del objeto (credito, sin-uso).
- Guardia (`internal/guardia/guardia.go`, `fondo_windows.go`,
  `fondo_unix.go`, `cmd/guardia.go`): `apps guardia crear` (config JSON
  con app, cuenta opcional, libre_minimo, intervalo_segundos, hook,
  espera_segundos, espera_maxima_segundos, hook_timeout_segundos,
  abortar_si_hook_falla; por defecto intervalo 60, espera 30,
  espera_maxima 60, hook_timeout 120), `apps guardia start --config`
  (fondo con re-ejecucion como `vigilar`, estado en `<base>.estado.json`
  y registro en `<base>.log`; `--primer-plano` para depurar),
  `apps guardia estado` y `apps guardia detener` (para la guardia, no la
  app). Bucle con pre-chequeos (app detenida o credito ya bajo el umbral:
  avisa y sale sin apagar), reintentos de lectura de credito (3 veces,
  sin apagar por error de lectura), hook con variables de entorno
  MODAL_CUENTAS_* y timeout, espera de gracia, revision de si la app se
  detuvo sola y parada en seco por la API al pasar espera_maxima. La
  guardia nunca vuelve a prender la app. Sin persistencia ante reinicios:
  no se crea ninguna tarea programada ni servicio.
- Correcciones encontradas en revision: la linea del regex
  `reNombreApp` en `cmd/proyectos.go` tenia barras invertidas de mas en
  las clases de caracteres (venia del traslado del archivo); se restauro
  a la linea exacta de HEAD y se verifico que detecta `modal.App("...")`
  y `modal.App('...')`. Los errores por cuenta de
  `credito historial --json` y `apps listar --json` iban a stdout (o se
  perdian): ahora van a stderr en modo JSON.
- Documentacion: README.md (version 0.4.0, secciones nuevas de salida
  JSON con el esquema de cada comando y de la guardia con ejemplo de
  hook .bat con curl y las limitaciones) y `skill/SKILL.md` (comandos
  nuevos, reglas de JSON y de la guardia, checklist; en ingles, generico,
  sin rutas, sin .exe y sin precios). `skill/base/` no se toco.
- Version 0.4.0 en `main.go` y en el README. Tests nuevos:
  `cmd/json_test.go` (esquemas JSON) y
  `internal/guardia/guardia_test.go` (validacion, disparo, umbral ya
  alcanzado, app detenida, error de credito, hook que falla o expira,
  app que se detiene sola).

### Verificado

- `gofmt -l` limpio, `go vet ./...` limpio, `go test -count=1 ./...`
  todo en verde: cmd 0.040s, internal/cuentas 0.024s,
  internal/guardia 9.799s.
- Binario estatico `CGO_ENABLED=0 go build -trimpath -o
  modal-cuentas-go.exe .` (30,514,176 bytes): `modal-cuentas-go 0.4.0`
  y `--help` muestra los comandos nuevos y los cuatro `apps guardia`.
- Verificacion en vivo con toml falso (2 cuentas, tokens falsos) y
  proyecto falso: `cuentas listar/limite/activa/sin-uso --json`,
  `credito --json` y `--json --total` (totales y 11 GPUs), `credito
  guardar --json` (`{guardadas: 0, archivo: ""}`), `apps buscar/detener/
  registros/url --json`, `proyectos estimar --json` (app y GPU L4,
  tarifa 1.12), `proyectos desplegar --seco --json`,
  `proyectos listar --json` (`[]`), `apps guardia crear` (config en
  disco verificada) y `apps guardia start` (falla controlada:
  "no se encontro ninguna app llamada app-falsa", no se lanzo nada).
  `credito historial --json` y `apps listar --json` con cuentas en error
  dan stdout JSON puro (`[]`) y los errores en stderr.
- `proyectos estimar --json` detecta el nombre con comillas dobles y con
  comillas simples tras la correccion del regex.
- Toml real intacto al final: 793 bytes, modificado 27/11/2026 02:36 p. m.
  Ninguna guardia corriendo al terminar (`tasklist` sin procesos
  `modal-cuentas-go.exe`). Archivos de prueba falsos borrados
  (`C:\Windows\TEMP\guardia-test\` y los scripts de revision).
- Caveat del test del hook en Windows: al expirar el timeout se mata el
  proceso del hook, pero los nietos (ej. `ping.exe` lanzado desde un
  `.bat`) pueden quedar unos segundos; la guardia no espera por ellos.
  Queda documentado en el README.

### No verificado en vivo (a proposito)

- Ningun comando contra el toml real ni contra apps reales: la guardia
  no se lanza contra apps en produccion en esta tarea.
- `apps guardia start` contra la API real con cuentas reales: solo se
  prueba el camino de error con el toml falso.
- `cuentas agregar --json` en vivo: `cuentas.Agregar` escribe en
  cuentas.toml junto al ejecutable e ignora `--config`, asi que probarlo
  en vivo habria creado un cuentas.toml en el repo; queda cubierto por el
  test de esquema en `cmd/json_test.go` y el camino de codigo es el mismo
  que `cuentas activa --json`, verificado en vivo.
