# Tarea 20: apps activas y todas las opciones de listado

Pregunta del usuario (2026-12-20): ver si hay apps activas en
alguna cuenta, listar todas las apps y su estado, "todas las
opciones posible", en CLI y como libreria.

Ya existia: `apps listar` (todas las cuentas, estado, tareas, URL
con `--con-url`, `--json`), `apps buscar`, y en libreria
`ListarApps`/`BuscarApp`/`URLsWeb` por cuenta.

Faltaba y se implementa:

- Libreria: `App.Activa()` (deployed/detached),
  `ListarAppsActivas` por cuenta y `ListarAppsDeCuentas` para
  varias cuentas en paralelo con error por cuenta.
- CLI `apps listar` y `apps buscar`: filtros `--activas`,
  `--con-tareas` y `--estado <estado>` combinables.
- CLI `apps listar --resumen`: conteos por cuenta (total, activas,
  con tareas, detenidas), en texto y JSON.
- JSON de apps completo: activa, descripcion, creado, detenido,
  servidores, ademas de lo que ya salia.

Docs al dia en el mismo trabajo: ayuda, completion, README, skill,
docs de libreria y CHANGELOG. Verificacion en vivo contra las
cuentas reales.
