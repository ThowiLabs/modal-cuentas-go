# 10 - Apps eliminar y cuentas sincronizar (portes de Python)

## Decisiones de diseno

### Apps eliminar

- `apps eliminar <id|nombre>... [--cuenta NOMBRE] [--si] [--json]`.
- Port de `delete_app` de modal-cuentas (Python), que es alias de
  `stop_app`: en Modal no hay borrado por API, asi que eliminar es
  detener la app de forma permanente. La ayuda del comando lo dice,
  y el borrado total es en el dashboard de Modal.
- `Cliente.EliminarApp` en `internal/modalapi/modalapi.go` es alias
  de `DetenerApp`, como en Python.
- `appsDetener` se refactorizo en `appsDetenerOEliminar(args,
  eliminar bool)` para no duplicar ~90 lineas: solo cambian el verbo
  (detener/eliminar, detendrían/eliminarían, detuvo/eliminó, la
  detención/la eliminación), la clave JSON (`detenidas` /
  `eliminadas`) y la accion (`DetenerApp` / `EliminarApp`). El
  comportamiento de `apps detener` no cambia (mismos textos y JSON).

### Cuentas sincronizar

- `cuentas sincronizar [--origen RUTA] [--json]`.
- Port de `sync_local_accounts` de modal-cuentas (Python): copia el
  archivo de cuentas del PC (por defecto `MODAL_CONFIG_PATH` o
  `~/.modal.toml`) tal cual a `cuentas.toml` junto al ejecutable
  (permiso 0600). Devuelve los nombres de los perfiles copiados.
- Si origen y destino son el mismo archivo no copia nada y devuelve
  sus perfiles; si el origen no existe devuelve lista vacia sin
  error. Igual que Python.

## Verificacion

- Tests en `internal/cuentas/perfiles_test.go` (`TestSincronizar`:
  copia byte a byte, mismo archivo, origen inexistente).
- Prueba manual con binario: `apps eliminar -h` y `apps detener -h`
  muestran sus textos propios; `cuentas sincronizar --origen ... --json`
  copia y lista la cuenta.
- `go test ./...` en verde, `go vet ./...` limpio,
  `GOOS=windows go build ./...` en verde. `apps eliminar` con `--si`
  no se probo contra la API real (no hay cuentas en la VM): usa el
  mismo camino que `apps detener`, ya verificado antes.
