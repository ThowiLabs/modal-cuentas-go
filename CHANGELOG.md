# CHANGELOG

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
