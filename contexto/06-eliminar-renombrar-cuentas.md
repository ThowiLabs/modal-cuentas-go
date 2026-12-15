# 06 - Eliminar y renombrar cuentas (port de Python, 0 dependencias)

## Decisiones de diseno

### Edicion por lineas, no reescritura del TOML

- `delete_profile` / `rename_profile` de modal-cuentas (Python)
  editan el archivo por lineas. El port hace lo mismo en
  `internal/cuentas/perfiles.go` (`Eliminar`, `Renombrar`): se
  conservan comentarios, orden de secciones y tablas que no son
  perfiles (`[limites]`, `[presupuesto]`, `[alarmas]`). Esto corrige
  de paso una diferencia conocida del resto del CLI Go, que reescribe
  el TOML con `toml.Marshal` y pierde comentarios.
- Antes de escribir se guarda copia de seguridad con sufijo `.bak`
  (`cuentas.toml.bak`), igual que Python (`path.with_suffix(".toml.bak")`).
  Si el perfil no existe (o el renombre no es valido) no se escribe
  nada ni se crea `.bak`.

### Eliminar

- `cuentas eliminar <nombre> [--config RUTA] [--si] [--json]`.
- Sin `--si` solo muestra lo que borraria, como `apps detener` /
  `apps iniciar`: el borrado es destructivo y pide confirmacion
  explicita. Con `--json` sin `--si`: `{"ejecutado": false}`.
- Borrar solo quita la credencial de esta PC. El texto de ayuda lo
  dice: para revocar el token en el servidor hay que borrarlo en el
  dashboard de Modal (Settings > API Tokens). Igual que Python.
- No se toca la entrada de `[limites]` del perfil borrado (Python
  tampoco lo hacia: no tenia limites). Queda huérfana e inofensiva.

### Renombrar

- `cuentas renombrar <viejo> <nuevo> [--config RUTA] [--json]`.
- Nombre nuevo validado con `[A-Za-z0-9_-]+`, como Python. Error si
  el viejo no existe o si ya existe uno con el nombre nuevo.
- Renombra tambien su limite propio en `[limites]` si lo tiene, para
  que el tope siga a la cuenta (Python no tenia limites; esto es
  coherencia propia de Go, no invento de comportamiento Python).

## Verificacion

- Tests en `internal/cuentas/perfiles_test.go` con TOML de prueba en
  directorio temporal: eliminar (seccion fuera, comentario y demas
  perfiles intactos, `.bak` igual al original), eliminar inexistente
  (error, sin `.bak`), renombrar (seccion + limite propio renombrados,
  `.bak` intacto), renombrar con errores (viejo inexistente, nuevo ya
  existente, nombre invalido o vacio), validacion de nombres.
- Prueba manual con binario y `cuentas.toml` de prueba (tokens falsos):
  `listar`, `eliminar` sin `--si` (vista previa), `eliminar --si --json`
  (borrado + `.bak`), `renombrar --json`.
- `go test ./...` en verde, `go vet ./...` limpio,
  `GOOS=windows go build ./...` en verde. Sin probar en Windows real
  ni contra cuentas reales de Modal (no hay cuentas en la VM).
