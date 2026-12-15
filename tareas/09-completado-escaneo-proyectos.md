# 09 - Escaneo de proyectos en disco (completado)

## Summary

`proyectos listar --escanear <carpeta> [--profundidad N] [--json]`,
port de `find_projects` de modal-cuentas (Python): busca archivos
`.py` con `import modal` y marcadores de app, hasta 2 niveles de
carpetas, saltando `__pycache__` y `.venv`.

## Description

Trabajo en la VM, proyecto `~/workspace/modal-cuentas-go`, autor de
los commits ThowiLabs <291061271+ThowiLabs@users.noreply.github.com>.
Sin push: cambios comiteados en local. Las pruebas usan árboles de
prueba en directorio temporal; no se ejecuta ningún `.py`.

### Comportamiento

- Sin `--escanear`, `proyectos listar` sigue mostrando el registro
  local de despliegues. Con `--escanear` muestra archivo y nombre de
  la app de cada proyecto encontrado.
- `DetectarNombreApp` se movió a `internal/proyectos` para no
  duplicar la expresión regular.

### Verificacion

- `go test ./...` en verde (tests nuevos en
  `internal/proyectos/proyectos_test.go`).
- `go vet ./...` limpio, `GOOS=windows go build ./...` en verde.
- Prueba manual con binario y árbol de prueba, en texto y `--json`.
- Sin probar en Windows real.
