# 15. Publicacion v0.5.0: produccion como libreria + CLI

## Objetivo

Dejar el proyecto listo para produccion y publicarlo: push de los
commits hibridos, documentacion de la libreria, licencia, version
0.5.0 y tag `v0.5.0` para que `go get` funcione desde cualquier
proyecto.

## Tareas

1. Licencia MIT (`LICENSE`): sin licencia, una libreria publica no
   se puede usar legalmente desde otros proyectos. Si el usuario
   quiere otra licencia, se cambia despues.
2. Version 0.5.0 en `main.go` y en el README.
3. Documentacion completa en `docs/libreria.md`: instalacion,
   autenticacion, inicio rapido, tabla de paquetes, API principal
   con ejemplos, errores y reintentos, ciclo de vida, versionado.
   Todas las firmas verificadas contra el codigo antes de publicar
   (no se inventa ninguna firma).
4. `CHANGELOG.md` con la entrada de v0.5.0.
5. Verificaciones antes de publicar: `gofmt -l` limpio, `go build`,
   `go vet`, `go test ./...`, `GOOS=windows go build`, `go mod tidy`
   sin cambios, todos los simbolos exportados con comentario de doc,
   ejemplo `examples/credito` verificado en vivo con cuenta real.
6. Commit, push a `main`, tag anotado `v0.5.0`, push del tag.
7. Verificacion externa post-publicacion: modulo consumidor limpio
   en `/tmp` que haga `go get ...@v0.5.0` SIN `replace` y corra el
   ejemplo con un token real. Esa es la prueba de que la publicacion
   funciona.

## Criterios de aceptacion

- `go get github.com/ThowiLabs/modal-cuentas-go@v0.5.0` funciona
  desde un modulo ajeno al repo.
- El CLI sigue igual (humo con cuentas reales).
- pkg.go.dev indexa el modulo al pedir la version (automatico).
