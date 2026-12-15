# 16. Plan: fricción cero + modo auto (v0.6.0)

Plan para aprobación del usuario antes de implementar. Nada de esto
está implementado aún, salvo lo marcado como "ya existe".

## Objetivo

Que el uso diario teclee menos y falle con mensajes que digan qué
hacer: cuenta por defecto de verdad, GPU detectada, un solo
contenedor corriendo, URL lista al desplegar, un `doctor` que revise
todo, y un modo auto que gaste primero la cuenta con menos crédito.

## Lo que ya existe (no se reimplementa)

Verificado en el código antes de planificar:

- **GPU detectada ya funciona** en `proyectos estimar` y `proyectos
  desplegar`: `costoEstimadoProyecto` (cmd/proyectos.go:97) usa
  `--gpu` si se pasa y si no `costos.DetectarGPU` sobre el contenido
  del archivo; solo falla si no hay ninguna GPU en el código. Falta
  verificarlo con un app.py real con `gpu="T4"` y documentarlo; no
  hay que programarlo.
- **`cuentas activa <nombre>` ya cambia la cuenta activa** en el
  toml (cmd/cuentas.go:367). `cuentas usar` será solo un alias.
- **`apps detener <nombre>` ya acepta nombre sin ID**
  (`BuscarApp` resuelve id o nombre). Falta solo `--todas`.
- **`apps url --abrir` ya abre la URL en el navegador.** `apps abrir`
  será un atajo de eso.
- **`x/term` ya está en el grafo de módulos** (v0.45.0, transitiva):
  el selector con flechas puede hacerse con modo raw, también en la
  consola de Windows, sin dependencia nueva en runtime (se compila
  dentro del binario).
- **El guardián puede detectar tareas corriendo hoy:**
  `modalapi.App.Tareas int32` y `Estado` ya vienen de `ListarApps`.

## Fase 0 — Helpers compartidos (base de todo lo demás)

- `resolverCuenta`: orden de preferencia, igual en todos los
  comandos que aceptan `--cuenta`: (1) `--cuenta` explícito,
  (2) `--auto` (ver Fase 1), (3) cuenta activa del toml,
  (4) si hay una sola cuenta, esa, (5) selector interactivo si hay
  terminal, (6) error claro si no hay terminal. Se aplica a
  `proyectos desplegar`, `estimar`, `volumenes`, `credito`,
  `apps listar/buscar/detener/iniciar/eliminar/metricas/registros/url`.
  Hoy `--cuenta` es obligatorio en `desplegar`; después de esto deja
  de serlo.
- Errores con sugerencias (helper `sugerirCuentas`): cuando una
  cuenta no alcanza o no tiene crédito usable, el error lista las
  cuentas que sí sirven con su usable, ordenadas. Ejemplo:
  `la cuenta panelvoid no tiene crédito usable ($0); estas sí:
  botsorah $15.94, hircoir $16.74`. Se usa en `verificarCredito`,
  en el resolver y en `estimar`. Los importes salen de
  `ResumenCredito` + límite de cada cuenta (usable = límite −
  gastado, como hoy).

## Fase 1 — Cuenta por defecto + modo auto

- `cuentas usar <nombre>`: alias de `cuentas activa`. No se renombra
  `activa`; los dos existen y hacen lo mismo.
- `proyectos desplegar app.py` sin `--cuenta` usa la cuenta activa
  del toml (vía el resolver de la Fase 0). `--cuentas A,B` sigue
  igual para multi-despliegue.
- **Modo auto persistente** (decisión del usuario 2026-12-15): se
  configura **una vez** y a partir de ahí, si un comando no recibe
  `--cuenta`, el CLI decide solo. Se guarda en el toml, en una tabla
  nueva siguiendo el patrón de `[presupuesto]`, `[limites]` y
  `[alarmas]`:
  ```toml
  [modo]
  auto = true
  ```
  Comandos: `cuentas modo auto` lo activa, `cuentas modo manual` lo
  apaga, `cuentas modo` muestra el modo actual. Regla de elección:
  entre las cuentas con usable >= costo estimado, la de **menor
  usable** (gastar primero la que menos crédito tiene, para seguir
  vaciándola). Desempate: cuenta activa, luego orden alfabético.
  Cuentas con usable $0 o por debajo del costo quedan fuera. Si
  ninguna alcanza, error con la lista de usables por cuenta.
  Orden de preferencia completo: (1) `--cuenta` explícito,
  (2) `--auto` de una sola vez (flag, sigue existiendo para un
  comando suelto sin tocar la configuración), (3) `[modo] auto =
  true` persistente, (4) cuenta activa del toml, (5) si hay una sola
  cuenta, esa, (6) selector interactivo si hay terminal, (7) error
  claro. `--cuenta` y `--auto` juntos es error (igual que hoy
  `--cuenta` + `--cuentas`). El modo auto vale para todos los
  comandos que resuelven cuenta (desplegar, estimar, crédito, apps,
  volúmenes); el guardián y la verificación de crédito se aplican
  igual sobre la cuenta elegida.

## Fase 2 — doctor

- Nuevo comando top-level `doctor` (no `cuentas doctor`, porque
  revisa más que cuentas). Una corrida, salida por grupos con
  OK / AVISO / ERROR, y código de salida 1 si hay algún error.
  `--json` con el mismo esquema.
- Revisiones:
  1. Archivo de cuentas: existe, TOML válido, ruta resuelta.
  2. Permisos del toml: 600 en Unix (en Windows se informa que no
     aplica); si no son 600, AVISO con el comando para arreglarlo.
  3. Tokens vivos: `InfoToken` por cuenta (el `whoami` de Modal):
     workspace, usuario, caducidad.
  4. Crédito por cuenta: gastado, libre, usable, límite; marca la
     que está en $0 o por encima de su límite.
  5. Contenedores corriendo: apps con `Tareas > 0` en todas las
     cuentas (mismo barrido que el guardián).
  6. Conectividad: responde `api.modal.com:443`.
  7. Versión del CLI.
- Decisión abierta: ¿`doctor --arreglar` que ponga los permisos a
  600 solo? Propuesta: no en v0.6.0; solo avisa.

## Fase 3 — Guardián de un solo contenedor + esperar URL

- **Guardián** (antes de desplegar, en `proyectos desplegar`):
  barre todas las cuentas con `ListarApps`; si hay apps con
  `Tareas > 0`, muestra cuáles (cuenta, app, tareas) y:
  - con terminal: pregunta `hay N tareas corriendo, ¿detenerlas y
    seguir? [s/N]`; `s` las detiene y sigue, cualquier otra cosa
    cancela sin desplegar.
  - sin terminal y sin `--solo-uno`: error claro con la lista.
  - con `--solo-uno`: las detiene sin preguntar y sigue.
  - con `--sin-guardian`: salta la revisión (para scripts que ya
    controlan esto).
  El guardián corre antes de verificar el crédito y antes del
  `--seco` (en seco solo informa, no detiene nada). En
  multi-cuenta (`--cuentas A,B`) revisa todas las cuentas, no solo
  las del despliegue.
- **Esperar URL** (después de desplegar): si la app tiene URL web,
  sondea con GET hasta que responda 2xx o 3xx y entonces imprime
  `listo, tardó Xs — URL`. Timeout por defecto 120 s
  (`--espera-segundos N` lo cambia); al agotar, avisa
  `desplegado, pero la URL no respondió en Xs` y sale 0 (el
  despliegue sí se hizo). Sin URL web (función sin web), lo dice y
  no espera. `--sin-esperar` salta la espera (comportamiento de
  hoy). El tiempo se mide desde que termina el despliegue.

## Fase 4 — Comodidad diaria

- **Selector interactivo**: cuando falta la cuenta y hay terminal,
  lista las cuentas con su usable y flechas arriba/abajo + Enter
  para elegir (modo raw con `x/term`; Esc cancela). Sin terminal
  (script, pipe), error claro, nunca se queda esperando entrada.
- **`apps detener --todas`**: detiene todas las apps (respeta
  `--cuenta` si se pasa; sin ella, todas las cuentas). Sin `--si`
  solo muestra lo que detendría (convención actual de dry-run).
  `apps eliminar --todas` igual, por simetría.
- **`apps registros <app> --seguir`**: sondea `RegistrosApp` cada
  2 s e imprime solo los registros nuevos (por marca de tiempo);
  Ctrl+C sale. Equivalente a `logs -f`. Sin `--seguir` sigue igual.
- **`apps abrir <app>`**: abre la URL web en el navegador (atajo de
  `apps url --abrir`); si no tiene URL, error claro.
- **Completado de shell**: `completion <bash|zsh|fish|powershell>`
  genera el script desde el árbol de comandos del CLI (comandos y
  flags, estático en v0.6.0) e imprime cómo instalarlo. Los nombres
  de cuenta no se completan dinámicamente en v0.6.0 (eso sería v2).
  Decisión abierta: ¿completado dinámico de cuentas? Propuesta: no
  en v0.6.0.

## Versionado, docs y verificación

- Todo esto es **v0.6.0** (minor, API nueva compatible). Un commit
  verificado por fase/función, con su `contexto/16-*` y `tareas/16-*`
  y su actualización del README; sin push hasta que lo autorice.
- Verificación por función: `go test ./...`, `go vet`, build de
  Windows, y humo con cuentas reales para desplegar/doctor/guardian
  (con app de prueba y borrado posterior, como siempre). Lo
  interactivo (selector, pregunta del guardián) se verifica en PTY
  en la VM; el comportamiento real en consola de Windows lo prueba
  el usuario con el .exe.

## Decisiones que necesitan respuesta

1. ~~Modo auto: ¿solo flag `--auto` o también persistente?~~
   **Resuelto 2026-12-15: persistente** (`cuentas modo auto`, tabla
   `[modo]` en el toml); el flag `--auto` queda como override de
   una sola vez.
2. ~~Guardián sin terminal y sin `--solo-uno`: ¿error o seguir?~~
   **Resuelto 2026-12-15 (propuesta del plan, aprobada al ordenar
   implementar todo junto): error** con la lista de tareas.
3. ~~Esperar URL: ¿timeout 120 s por defecto? ¿salida 0 si agota o
   1?~~ **Resuelto 2026-12-15: 120 s, salida 0** si agota (el
   despliegue sí se hizo; solo avisa).
4. ~~`doctor --arreglar` permisos: ¿sí o solo avisar?~~
   **Resuelto 2026-12-15: solo avisar** en v0.6.0.
5. ~~Completado: ¿estático en v0.6.0 o dinámico con cuentas?~~
   **Resuelto 2026-12-15: estático** en v0.6.0.
