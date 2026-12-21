# Completado 20: apps activas y opciones de listado

- Libreria: `App.Activa()`, `Cliente.ListarAppsActivas` y
  `ListarAppsDeCuentas` (paralelo, error por cuenta, ordenado).
- CLI: `apps listar`/`apps buscar` con `--activas`, `--con-tareas`
  y `--estado` combinables; `apps listar --resumen` con conteos por
  cuenta en texto y JSON. JSON de apps con activa, descripcion,
  creado, detenido y servidores.
- Ayuda, completion, README, skill (identica a `--help` por diff),
  docs de libreria y CHANGELOG al dia. Test nuevo del filtro.
- Verificado en vivo contra las 8 cuentas: resumen (3 cuentas con
  1 app activa, la `modal-cuentas-go-deploy`, 0 con tareas, 0
  detenidas), `--activas`, `--con-tareas` vacio, `--estado stopped`
  vacio y JSON completo.
