# 06 - Eliminar y renombrar cuentas (completado)

## Summary

`cuentas eliminar <nombre> [--si] [--json]` y
`cuentas renombrar <viejo> <nuevo> [--json]`, portes de
`delete_profile` y `rename_profile` de modal-cuentas (Python).
Edición por líneas con copia `.bak`: se conservan comentarios, orden
y el resto de tablas. Renombrar también renombra el límite propio en
`[limites]`.

## Description

Trabajo en la VM, proyecto `~/workspace/modal-cuentas-go`, autor de
los commits ThowiLabs <291061271+ThowiLabs@users.noreply.github.com>.
Sin push: cambios comiteados en local. Las pruebas se hacen con TOML
de prueba en directorio temporal y tokens falsos; no se toca ningún
archivo real de cuentas ni se prueba contra cuentas reales de Modal
(no hay cuentas en la VM).

### Comportamiento

- `cuentas eliminar` sin `--si` solo muestra lo que borraría, como
  `apps detener` / `apps iniciar`. Con `--si` borra la sección del
  perfil y guarda `cuentas.toml.bak` antes de escribir.
- Borrar solo quita la credencial de esta PC; el token sigue válido
  hasta revocarlo en el dashboard de Modal (Settings > API Tokens).
  La ayuda del comando lo dice.
- `cuentas renombrar` valida el nombre nuevo (`[A-Za-z0-9_-]+`),
  da error si el viejo no existe o el nuevo ya existe, y renombra
  también su límite propio en `[limites]` si lo tiene.
- `--json` en ambos: eliminar lleva `ejecutado` (false sin `--si`);
  renombrar lleva `cuenta`, `nueva`, `archivo` y `respaldo`.

### Verificacion

- `go test ./...` en verde (tests nuevos en
  `internal/cuentas/perfiles_test.go`: eliminar, eliminar
  inexistente, renombrar con límite, renombrar con errores,
  validación de nombres).
- `go vet ./...` limpio, `GOOS=windows go build ./...` en verde.
- Prueba manual con binario y `cuentas.toml` de prueba: listar,
  eliminar sin `--si`, eliminar `--si --json`, renombrar `--json`.
- Sin probar en Windows real ni contra cuentas reales de Modal.
