# 11 - Agregar cuenta por navegador (completado)

## Summary

`cuentas agregar --navegador [--nombre NOMBRE] [--expira 7d]
[--activo] [--json]`: flujo `modal token new` replicado en Go puro
(gRPC anónimo + servidor HTTP local en `127.0.0.1` + navegador), sin
el CLI de Python. Verifica el token nuevo y lo guarda con el nombre
del workspace.

## Description

Trabajo en la VM, proyecto `~/workspace/modal-cuentas-go`, autor de
los commits ThowiLabs <291061271+ThowiLabs@users.noreply.github.com>.
Sin push: cambios comiteados en local. Las pruebas usan servidor
gRPC falso local y TOML de prueba; no se toca ningún archivo real de
cuentas ni se abre ningún navegador real en la VM.

### Comportamiento

- Abre el navegador para autorizar con Modal; espera hasta 15
  minutos (Ctrl+C cancela). Muestra la URL y el código si el
  navegador no se abre.
- Sin `--nombre` usa el workspace sanitizado, con `-2`, `-3`... si
  ya existe. `--expira` con `s/m/h/d`; sin ella, máxima del
  workspace. `--sin-verificar` salta la verificación.
- Avisa si hay variables de entorno que sobreescribirían el token.

### Verificacion

- `go test ./...` en verde (tests nuevos `TestFlujoToken`,
  `TestParseExpiracion`, `TestSanitizarNombrePerfil`,
  `TestGuardarPerfilEn`).
- `go vet ./...` limpio, `GOOS=windows go build ./...` en verde.
- Prueba manual con binario: validaciones de `--expira` y `--nombre`.
- El flujo completo contra Modal real NO se probó: falta probarlo en
  la PC del usuario con cuenta real y navegador.
