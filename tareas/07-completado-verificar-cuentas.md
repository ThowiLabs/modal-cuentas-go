# 07 - Verificar cuentas y token enmascarado (completado)

## Summary

`cuentas verificar [--cuenta NOMBRE] [--json]`, port de `token_info`
de modal-cuentas (Python): RPC `TokenInfoGet` por cuenta, en
paralelo, con workspace, dueño y caducidad del token. Y token
enmascarado (`ak-...abcd`) en `cuentas listar`.

## Description

Trabajo en la VM, proyecto `~/workspace/modal-cuentas-go`, autor de
los commits ThowiLabs <291061271+ThowiLabs@users.noreply.github.com>.
Sin push: cambios comiteados en local. Las pruebas se hacen con
servidor gRPC falso local y con TOML de prueba (tokens falsos); no se
toca ningún archivo real de cuentas ni se prueba contra cuentas
reales de Modal (no hay cuentas en la VM).

### Comportamiento

- `cuentas verificar` consulta cada cuenta contra la API; si el RPC
  responde, el token sirve. Muestra workspace, usuario, nombre del
  token, creado y expira (omitido si no caduca).
- Una cuenta que falla lleva `estado: "error"` y su `error` en JSON;
  el comando sale con codigo 1 si alguna fallo.
- `cuentas listar` añade la columna/campo `token` enmascarado, como
  `mask_token` en Python. Nunca se muestra el token completo.

### Verificacion

- `go test ./...` en verde (test nuevo `TestInfoToken` con servidor
  gRPC falso en `internal/modalapi/modalapi_test.go`, y
  `TestMascararToken`).
- `go vet ./...` limpio, `GOOS=windows go build ./...` en verde.
- Prueba manual con binario y `cuentas.toml` de prueba: listar con
  token enmascarado, verificar con token falso (error controlado,
  codigo 1).
- Sin probar en Windows real ni contra cuentas reales de Modal.
