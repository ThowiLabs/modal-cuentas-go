# 12 - Despliegue remoto en Sandbox (completado)

## Summary

`proyectos desplegar` ya no usa el CLI de Python: corre el
`modal deploy` real dentro de un Sandbox de Modal con el SDK de Go
(imagen Python, pip install modal, subida del proyecto, `Exec`).
Es la última dependencia externa del CLI: el binario queda con 0
dependencias en tiempo de ejecución.

## Description

Trabajo en la VM, proyecto `~/workspace/modal-cuentas-go`, autor de
los commits ThowiLabs <291061271+ThowiLabs@users.noreply.github.com>.
Sin push: cambios comiteados en local. Las pruebas usan archivos de
prueba en directorio temporal; no se toca ningún proyecto real ni
cuentas reales de Modal.

### Comportamiento

- El despliegue remoto sube la carpeta entera del proyecto (sin
  `.git`, `__pycache__`, `.venv`, `node_modules` ni `*.pyc`) y
  ejecuta `modal deploy` en el sandbox, con la salida en vivo.
- El token viaja como variable de entorno del sandbox (misma
  cuenta). El sandbox factura tiempo de ejecución a la cuenta
  (hasta 1 hora por despliegue).
- `--seco`, verificación de crédito y registro en
  `despliegues.json` no cambian. No hay despliegue nativo por gRPC:
  desplegar una app Python arbitraria exige ejecutar su código, y
  eso solo lo hace el propio `modal deploy` (ver contexto/12).

### Verificacion

- `go test ./...` en verde (test nuevo `TestArchivosProyecto`).
- `go vet ./...` limpio, `GOOS=windows go build ./...` en verde.
- Prueba manual con binario: `--seco` en texto y `--json`.
- El despliegue remoto real NO se probó: falta probarlo en la PC
  del usuario con cuenta real y un proyecto de prueba.
