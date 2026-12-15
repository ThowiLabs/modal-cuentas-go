# 09 - Escaneo de proyectos en disco (port de Python)

## Decisiones de diseno

### Comando

- `proyectos listar --escanear <carpeta> [--profundidad N] [--json]`.
- Sin `--escanear`, `proyectos listar` sigue mostrando el registro
  local de despliegues (`despliegues.json`); el escaneo es una via
  aparte, no cambia el comportamiento existente.
- Port de `find_projects` de modal-cuentas (Python), en
  `internal/proyectos/proyectos.go` (`Escanear`, `Hallazgo`).

### Criterio (igual que Python)

- Archivo `.py` que contiene `import modal` y alguno de los
  marcadores: `modal.App`, `@app.function`, `@modal.web_server`,
  `modal.web_server`, `@app.local_entrypoint`.
- Profundidad 2 por defecto: archivos hasta 2 niveles de carpetas
  por debajo de la raiz (igual que `len(rel.parts) > depth + 1` en
  Python). Se saltan `__pycache__` y `.venv`.
- No ejecuta nada, solo lee texto. Devuelve archivo y nombre de la
  app (`modal.App("nombre")`, "" si no se detecta).
- `DetectarNombreApp` se movio de `cmd/proyectos.go` a
  `internal/proyectos` para no duplicar la expresion regular;
  `proyectos estimar` / `desplegar` la usan desde ahi.

## Verificacion

- Tests en `internal/proyectos/proyectos_test.go`: arbol con app en
  raiz, app sin nombre en subcarpeta, app a 2 niveles, archivo a 3
  niveles (fuera), `.py` sin `import modal`, `.py` sin marcador,
  `__pycache__`, `.venv` y `.txt` (todos excluidos); raiz
  inexistente (sin hallazgos, sin error); deteccion del nombre.
- Prueba manual con binario y arbol de prueba: `listar --escanear`
  en texto y `--json` encuentran los dos proyectos y excluyen el
  resto.
- `go test ./...` en verde, `go vet ./...` limpio,
  `GOOS=windows go build ./...` en verde. Sin probar en Windows real.
