# 16. Fase 2: doctor

## Qué se hizo

- Nuevo comando top-level `doctor` (`cmd/doctor.go`): una corrida
  con salida OK / AVISO / ERROR por revisión y código de salida 1
  si hay algún error. Con `--json` devuelve las revisiones y los
  conteos.
- Revisiones: archivo de cuentas (existe, TOML válido, perfiles),
  permisos 0600 en Unix (aviso con el chmod; en Windows no aplica),
  tokens vivos con InfoToken, crédito por cuenta (aviso si usable
  $0), contenedores con Tareas > 0 en todas las cuentas (aviso),
  conectividad TCP a api.modal.com:443, versión del CLI.
- `cmd.Version`, fijada por `main.go`, para que el doctor (y quien
  lo necesite) conozca la versión sin importar `main`.
- Solo avisa: no hay `--arreglar` (decisión resuelta del plan).

## Verificación

- `go test ./...` verde (nuevo test de `revisarPermisos`),
  `go vet` limpio, `GOOS=windows` verde.
- Humo con cuentas reales al final de la v0.6.0.
