# 15. Completado: publicacion v0.5.0

## Lo publicado

- Push a `main`: `2dbbb5e..4dd88d9` (3 commits: hibrido, API de
  libreria, docs/licencia/version). Verificado con `ls-remote`.
- Tag anotado `v0.5.0` sobre `4dd88d9`, pusheado. El tag es la
  fuente de verdad para `go get`.

## Contenido de v0.5.0

- Hibrido CLI + libreria en el mismo repo y rama `main`
  (`bfd9f34` + `c535f56`).
- `docs/libreria.md`: guia completa con firmas verificadas contra
  el codigo (se corrigieron antes de publicar: `Agregar` devuelve
  `(string, error)`, y las firmas reales de `costos`:
  `CostoPorHora`, `Estimar`, `DetectarGPU`, `TablaIncluida`,
  `ActualizarPrecios`).
- `LICENSE` MIT (elegida por defecto para una libreria publica;
  cambiar si el usuario prefiere otra), `CHANGELOG.md`, version
  0.5.0 en `main.go` y README.
- Todos los simbolos exportados de los 5 paquetes publicos tienen
  comentario de doc (verificado por script); `go mod tidy` limpio;
  `gofmt`, `go build`, `go vet`, `go test ./...` y
  `GOOS=windows go build` en verde.

## Verificacion post-publicacion (la prueba decisiva)

Modulo consumidor limpio en `/tmp/mcg-consumidor-limpio`, SIN
`replace`: `go get github.com/ThowiLabs/modal-cuentas-go@v0.5.0`
descargo del proxy y compilo; el programa (que usa
`NuevoConToken` + `ResumenCredito`) corrio en vivo con cuenta real:
"workspace kagglecuenta, gastado $0.01". El CLI v0.5.0 tambien
verificado: `--version` dice 0.5.0 y `cuentas listar` devuelve las
8 cuentas.

## Pendiente / notas

- pkg.go.dev indexa el modulo al pedir la version; no se forzo.
- Si el usuario prefiere otra licencia que MIT, se cambia el
  archivo y se saca v0.5.1 (o se re-etiqueta antes de que alguien
  dependa de v0.5.0).
- La API exportada es compromiso publico desde este tag.
