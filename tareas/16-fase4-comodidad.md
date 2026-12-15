# 16. Fase 4: comodidad diaria

## Qué se hizo

- `apps detener --todas` y `apps eliminar --todas`: actúan sobre
  todas las apps (respetan `--cuenta`/`--auto`); sin `--si` solo
  muestran lo que harían. `--todas` con nombres es error.
- `apps registros --seguir`: sondea cada 2 s e imprime solo los
  registros nuevos; Ctrl+C sale con código 0. `--json` + `--seguir`
  es error de uso.
- `apps abrir <app>`: atajo de `apps url --abrir` (usa
  `internal/navegador.Abrir`); si no hay URL web, error claro.
- `completion <bash|zsh|fish|powershell>`: scripts estáticos
  generados desde el árbol de comandos en `cmd/completion.go`
  (hay que actualizar el árbol cuando cambien los comandos);
  stdout es el script limpio, instrucciones por stderr.

## Verificación

- `go test ./...` verde (tests nuevos de los 4 generadores),
  `go vet` limpio, `GOOS=windows` verde.
- Selector y pregunta del guardián: verificar en PTY (ver nota en
  el completado de la fase).
