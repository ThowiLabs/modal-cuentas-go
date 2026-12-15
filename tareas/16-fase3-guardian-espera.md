# 16. Fase 3: guardián + esperar URL

## Qué se hizo

- `cmd/guardian.go`: `tareasCorriendo` (barre todas las cuentas con
  `ListarApps`, apps con `Tareas > 0`), `aplicarGuardian` y
  `confirmarDetener` (solo s/si/sí es sí). Si una cuenta no se puede
  listar, avisa y sigue con las demás.
- `cmd/espera.go`: `esperarURL` sondea con GET cada 2 s hasta 2xx/3xx
  o el timeout (120 s por defecto).
- `proyectos desplegar`: flags `--solo-uno`, `--sin-guardian`,
  `--sin-esperar`, `--espera-segundos`. El guardián corre después del
  costo estimado y antes de verificar el crédito y del `--seco` (en
  seco solo informa). Tras desplegar y registrar, espera la URL y
  dice `Listo, tardó Xs — URL`; si se agota, avisa y sale 0. Sin URL
  web no espera. JSON añade `url_lista` y `espera_segundos`.
- README: secciones del guardián y la espera; ayuda actualizada.

## Verificación

- `go test ./...` verde (nuevos tests: confirmarDetener,
  describirTareas, esperarURL con httptest), `go vet` limpio,
  `GOOS=windows` verde.
- Humo con cuentas reales al final de la v0.6.0 (guardián con tarea
  corriendo, esperar URL con app web).
