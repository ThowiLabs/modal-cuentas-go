# Tarea 18: Client/Platform en la pagina de autorizacion

La pagina que abre `cuentas agregar --navegador` mostraba
`Client: Unknown` y `Platform: Unknown`, a diferencia del CLI
oficial. Causa: no se mandaba el encabezado `x-modal-platform` y el
flujo de token se identificaba como SDK de Go
(`CLIENT_TYPE_LIBMODAL_GO`, tipo 9), que esa pagina no mapea.

Decision del usuario (2026-12-19): igual que el CLI oficial.

- `x-modal-platform` en todas las llamadas, formato del cliente de
  Python: `Sistema-version-arquitectura` (Windows-11-AMD64,
  Darwin-14.5-arm64, Linux-<kernel>_x86_64), guiones internos como
  `_`.
- Solo en el flujo anonimo de token: `x-modal-client-type` =
  `CLIENT_TYPE_CLIENT` (1), como `modal token new`. El resto de
  llamadas sigue identificandose como SDK de Go.
- Sin cambios de comandos ni flags: la skill no cambia.
