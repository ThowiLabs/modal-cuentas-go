# CHANGELOG

## v0.8.0 (2026-12-20)

- Skill completa: la lista de comandos de la skill, el README y
  `--help` ahora es idéntica y trae todos los comandos con todos
  sus flags (50 líneas, 61 flags verificados contra el código);
  el README ganó los comandos que le faltaban (doctor, completion,
  cuentas usar/modo, apps abrir, --todas...). La skill lleva
  frontmatter para que los agentes la descubran, y el árbol de
  completion ganó los flags de guardia y `reporte --presupuesto`.
- Librería 100% integrable para un panel con DB: resolver de cuenta
  y modo auto puros en `cuentas` (el CLI los usa), evaluación de
  alarmas, `Perfil` con tags JSON y `NuevoPerfil` validado,
  crédito/verificación/tareas de varias cuentas en paralelo,
  `VerificarToken`, `EsperarURL`, login en una llamada
  (`IniciarLogin` devuelve la URL para el panel y `Esperar` el
  token para guardar), doctor e informe como datos
  (`RevisionesCuentas`, `Informe`) y la guardia como paquete
  público `guardia` (antes `internal/`). `Limites{}` sin configurar
  usa el límite por defecto. Guía con ejemplo de panel en
  `docs/libreria.md`.

## v0.7.1 (2026-12-20)

- Apps activas de un vistazo: `apps listar --activas` (deployed o
  detached), `--con-tareas` (contenedores corriendo ahora),
  `--estado <estado>` y `--resumen` (conteos por cuenta); los
  filtros también valen en `apps buscar` y se combinan. El JSON de
  apps ahora trae `activa`, `descripcion`, `creado`, `detenido` y
  `servidores`. En la librería: `App.Activa()`,
  `ListarAppsActivas` y `ListarAppsDeCuentas` (varias cuentas en
  paralelo, con error por cuenta).

## v0.7.0 (2026-12-20)

Secretos desde .env, tokens proxy y la página de autorización como
el CLI oficial. Desde esta versión los binarios se compilan con el
workflow de build de GitHub Actions y el release se publica al
pushear el tag.

- Secretos de Modal sin el CLI de Python: `secretos crear <nombre>
  --desde-env .env` importa un archivo dotenv (y/o pares
  `CLAVE=VALOR`), `secretos listar/actualizar/eliminar` los gestiona
  entre cuentas. En la librería: `CrearSecreto`, `ListarSecretos`,
  `BuscarSecreto`, `ActualizarSecreto`, `EliminarSecreto` y
  `LeerDotenv`.
- Tokens proxy sin el dashboard: `proxy crear [nombre]` crea el par
  Modal-Key/Modal-Secret para endpoints con Proxy Auth (el secreto
  se muestra una sola vez), `proxy listar/eliminar` los gestiona
  entre cuentas. En la librería: `CrearTokenProxy`,
  `ListarTokensProxy`, `BuscarTokenProxy`, `EliminarTokenProxy`.

- La página de autorización de `cuentas agregar --navegador` ya no
  muestra `Client: Unknown` / `Platform: Unknown`: se manda el
  encabezado `x-modal-platform` (formato del cliente oficial,
  `Sistema-versión-arquitectura`) en todas las llamadas y el flujo
  de token se identifica como el cliente oficial, igual que
  `modal token new`.

## v0.6.0 (2026-12-15)

Versión "fricción cero": elegir cuenta, guardián, doctor y comodidad
diaria.

- Resolver de cuenta compartido: `--cuenta` > `--auto` > `[modo] auto`
  persistente > activa > única > selector con flechas si hay terminal
  > error claro. El modo auto elige la cuenta con menos crédito
  usable que alcance el costo (desempate: activa, luego nombre).
  `--cuenta` + `--auto` juntos es error. Errores con sugerencias de
  cuentas con crédito usable.
- `cuentas usar <nombre>` (alias de `cuentas activa`) y
  `cuentas modo [auto|manual]` (sin argumento muestra el actual).
- `doctor`: revisa toml, permisos 0600, tokens vivos, crédito por
  cuenta, tareas corriendo, conectividad y versión; salida
  OK/AVISO/ERROR y `--json`.
- Guardián antes de desplegar: si hay tareas corriendo en alguna
  cuenta pregunta (s/N), `--solo-uno` detiene sin preguntar, sin
  terminal y sin `--solo-uno` cancela con error, `--sin-guardian`
  lo salta; en `--seco` solo informa.
- Esperar la URL tras desplegar (120 s, `--espera-segundos`,
  `--sin-esperar`); al agotar avisa y sale 0.
- `apps detener/eliminar --todas`, `apps registros --seguir`,
  `apps abrir <app>` y `completion <bash|zsh|fish|powershell>`
  (estático).

## v0.5.0 (2026-12-15)

Primera versión publicable como librería, además de CLI.

- Híbrido CLI + librería: los paquetes reutilizables (`modalapi`,
  `cuentas`, `costos`, `proyectos`, `estado`) se mueven de `internal/`
  a la raíz del repo, en la misma rama `main`. Otro proyecto Go ya
  puede hacer `go get github.com/ThowiLabs/modal-cuentas-go@v0.5.0`
  e importarlos. En `internal/` quedan solo `guardia`, `terminal` y
  `navegador`, propios del CLI.
- `modalapi.NuevoConToken(ctx, tokenID, tokenSecret)`: constructor
  directo con token, sin archivo de cuentas.
- Ejemplo ejecutable `examples/credito/main.go` (token por entorno).
- Documentación de la librería en `docs/libreria.md` (instalación,
  autenticación, API completa, errores, versionado).
- Licencia MIT (`LICENSE`).
- El CLI no cambia de comportamiento (v0.4.0 -> v0.5.0 solo por el
  cambio de versión).

## v0.4.0 (2026-11-29)

- Salida JSON en los comandos y guardia con JSON.

## v0.3.0 y anteriores

Ver el historial de git.
