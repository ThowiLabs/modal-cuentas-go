# 16. Completado Fase 3: guardián + esperar URL

## Cambios

- `cmd/guardian.go` (+ tests) y `cmd/espera.go` (+ tests).
- `cmd/proyectos.go`: flags y cableado en `proyectosDesplegar`;
  JSON con `url_lista` y `espera_segundos`.
- README y ayuda de `main.go`.

## Verificado

- `go test ./...` verde, `go vet` limpio, `GOOS=windows` verde,
  `gofmt` limpio.
- Nota: el primer commit de esta fase se hizo con
  `TestEsperarURLAgota` en rojo (la cadena `go test | grep` ocultó
  el código de salida). Se corrigió `esperarURL` (dormir lo que
  queda hasta el límite, no salir antes) y se enmendó el commit; la
  lección: capturar el exit code de `go test` sin tubería.
