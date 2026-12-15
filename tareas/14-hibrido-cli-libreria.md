# 14. Hibrido CLI + libreria (mismo repo, misma rama main)

## Objetivo

Que el proyecto se compile y se use como CLI (como hoy) y tambien se
pueda importar como libreria desde otros proyectos Go, viviendo todo en
el mismo repo y en la misma rama `main` — sin un branch mas, sin un
segundo repo.

## Por que no funcionaba como libreria

Todo el codigo reutilizable vivia en `internal/` (`modalapi`,
`cuentas`, `costos`, `proyectos`, `estado`) y Go prohibe importar
paquetes `internal/` desde otro modulo. La API ya estaba bien formada
para ser libreria; solo habia que sacarla de `internal/`.

## Plan

1. Mover con `git mv` (conserva el historial) los paquetes
   reutilizables a la raiz:
   - `internal/modalapi` -> `modalapi`
   - `internal/cuentas` -> `cuentas`
   - `internal/costos` -> `costos`
   - `internal/proyectos` -> `proyectos`
   - `internal/estado` -> `estado`
2. Quedan en `internal/` solo lo propio del CLI: `guardia` (daemon y
   hooks), `terminal` (abre la shell del SO) y `navegador` (abre el
   navegador / flujo de token por navegador).
3. Reescribir los imports en `cmd/` y en los paquetes movidos
   (`modalapi` importa `cuentas`; el resto es autocontenido).
4. Verificar: `go build ./...`, `go vet ./...`, `go test ./...`,
   `GOOS=windows go build ./...` y humo del CLI real.
5. Commit 1: el traslado. Commit 2: API de libreria
   (`NuevoConToken`, ejemplo en `examples/`, seccion en el README).
6. Verificacion externa: un modulo consumidor en `/tmp` (fuera del
   repo) con `replace` que importe `modalapi`, `cuentas` y `costos` y
   compile y corra — prueba de que otro proyecto puede importarlo.

## Criterios de aceptacion

- El CLI se comporta exactamente igual (mismos comandos, mismos
  resultados; humo con cuentas reales).
- `go test ./...` verde, `go vet` limpio, build de Windows verde.
- Un modulo externo al repo importa los paquetes y compila.
- Sin push: se pushea solo cuando el usuario lo autorice.
