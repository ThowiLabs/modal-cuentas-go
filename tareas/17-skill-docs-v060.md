# 17. Skill y documentación al día con v0.6.0

## Objetivo

La skill (`skill/SKILL.md`) la usan agentes de IA y estaba
desactualizada: su lista de comandos era anterior a v0.6.0 (sin
`doctor`, `cuentas usar`, `cuentas modo`, `--todas`, `--seguir`,
`apps abrir`, `completion`, `--solo-uno`, `--auto`) e incluso le
faltaban comandos viejos (`verificar`, `eliminar`, `renombrar`,
`terminal`, `sincronizar`, `apps eliminar`). El README sí estaba al
día con v0.6.0; `docs/libreria.md` solo le faltaba la nueva API de
`cuentas`.

## Cambios

- `skill/SKILL.md`:
  - Lista de comandos reescrita para ser idéntica a la ayuda real
    del CLI (`modal-cuentas-go --help`, v0.6.0), verificada por
    diff automático.
  - "When to use" con doctor, modo auto, guardián, esperar URL y
    completion.
  - Reglas nuevas: resolución de cuenta (precedencia completa),
    modo auto persistente, guardián pre-despliegue, esperar URL,
    doctor, `--todas` / `--seguir` / `apps abrir`, completion, GPU
    detectada (`--gpu` opcional).
- `docs/libreria.md`: `cuentas.LeerModo` / `EstablecerModo` /
  `cuentas.Modo` (única API nueva de la librería en v0.6.0).

## Verificación

- Diff de la lista de comandos de la skill contra `--help`: idéntica.
- `go build`, `go vet`, `go test ./...` en verde (cambio solo de
  docs, sin tocar código).
