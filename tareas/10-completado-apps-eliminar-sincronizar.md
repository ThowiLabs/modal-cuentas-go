# 10 - Apps eliminar y cuentas sincronizar (completado)

## Summary

`apps eliminar <id|nombre>... [--si] [--json]` (port de `delete_app`
de Python: detener permanente, sin `app delete` en la API) y
`cuentas sincronizar [--origen RUTA] [--json]` (port de
`sync_local_accounts`: copia `~/.modal.toml` al archivo portable).

## Description

Trabajo en la VM, proyecto `~/workspace/modal-cuentas-go`, autor de
los commits ThowiLabs <291061271+ThowiLabs@users.noreply.github.com>.
Sin push: cambios comiteados en local. Las pruebas usan archivos de
prueba en directorio temporal; no se toca ningún archivo real de
cuentas ni apps reales de Modal.

### Comportamiento

- `apps eliminar` comparte cuerpo con `apps detener` (sin duplicar
  código): sin `--si` solo muestra lo que eliminaría; con `--si`
  detiene de forma permanente. JSON con clave `eliminadas`.
- `cuentas sincronizar` copia el archivo de cuentas tal cual;
  mismo archivo no copia; origen inexistente no da error.

### Verificacion

- `go test ./...` en verde (test nuevo `TestSincronizar`).
- `go vet ./...` limpio, `GOOS=windows go build ./...` en verde.
- Prueba manual con binario: ayudas de eliminar/detener y
  sincronizar con `--json`.
- `apps eliminar --si` no probado contra la API real (sin cuentas
  en la VM); usa el mismo camino que `apps detener`.
