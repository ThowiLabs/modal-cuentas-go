# Completado 19: secretos desde .env y tokens proxy

Dos commits sobre `e219536`:

1. `37905f4` Secretos: `modalapi/dotenv.go` (`LeerDotenv`, formato
   python-dotenv sin interpolacion), `modalapi/secretos.go`
   (`CrearSecreto` con CREATE_FAIL_IF_EXISTS / OVERWRITE,
   `ListarSecretos`, `BuscarSecreto`, `ActualizarSecreto` con
   borrado de claves, `EliminarSecreto`) y `cmd/secretos.go`
   (crear/listar/actualizar/eliminar; listar entre cuentas, el
   resto resuelve una cuenta; eliminar sin `--si` no toca nada).
2. Tokens proxy: `modalapi/proxy.go` (`CrearTokenProxy` sin
   alcance, `ListarTokensProxy`, `BuscarTokenProxy` con error si el
   nombre se repite, `EliminarTokenProxy`) y `cmd/proxy.go`
   (crear/listar/eliminar; el secreto se muestra una sola vez).

Cada commit actualizo ayuda, completion, README, skill (verificada
identica a `--help` por diff), docs de libreria y CHANGELOG.

Verificacion en vivo en kagglecuenta, todo borrado al final:
secreto `mcg-prueba-borrar` creado desde un .env temporal (2
claves), duplicado sin `--sobrescribir` rechazado con
AlreadyExists, actualizado (borrar una clave y anadir otra),
eliminado con `--si` tras el aviso sin `--si`, listado final
vacio. Token proxy `mcg-prueba-borrar` creado (id `wk-...`, secreto
presente, no impreso en el chat), listado, eliminado y listado
final vacio.

Con esto el flujo de modal-gpu-workspace ya es completo con el CLI
de Go: `secretos crear gpu-workspace --desde-env .env`,
`proyectos desplegar app.py` y `proxy crear` para la credencial
MCP. Pendiente: push y release para usarlo en la PC.
