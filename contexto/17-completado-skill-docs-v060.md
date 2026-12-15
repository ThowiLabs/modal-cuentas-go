# 17. Completado: skill y documentación al día con v0.6.0

Ver `tareas/17-skill-docs-v060.md` para el objetivo.

La skill no se había actualizado en el trabajo de v0.6.0: el último
cambio de `skill/` era 5bd6003 (despliegue en sandbox). Se reescribió
su lista de comandos para que sea idéntica a la ayuda real del CLI
y se añadieron las reglas de v0.6.0 (resolución de cuenta, modo auto,
guardián, esperar URL, doctor, bulk, completion).

Verificado por diff automático skill vs `--help` (idéntico, tras
corregir `[--copiar|--abrir]` por `[--copiar] [--abrir]`, que es
como lo muestra la ayuda real). README ya estaba al día;
`docs/libreria.md` solo necesitaba `LeerModo`/`EstablecerModo`.
