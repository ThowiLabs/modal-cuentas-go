# Librería modal-cuentas-go

Guía de uso de `modal-cuentas-go` como librería Go, además de CLI.
El proyecto es híbrido: el mismo repo, la misma rama `main`, es CLI y
librería a la vez. Versión mínima: `v0.5.0`.

Documentación de referencia generada (godoc):
https://pkg.go.dev/github.com/ThowiLabs/modal-cuentas-go

## Instalación

```bash
go get github.com/ThowiLabs/modal-cuentas-go@v0.5.0
```

Requisitos: Go 1.27 o superior. La librería no necesita nada
instalado en la máquina: ni Python, ni el CLI de Modal, ni `pip`.
Solo necesita salida a internet hacia `api.modal.com:443` y un token
de Modal válido. Las dependencias (SDK oficial de Go de Modal, gRPC,
go-toml) se compilan dentro del binario de quien la importe.

## Autenticación

Cada cliente trabaja con **un** token de Modal (un par
`token_id` / `token_secret`, los `ak-...` / `as-...` de
`modal token new`). Para varias cuentas, crea un cliente por cuenta.
El token nunca se escribe en logs ni en salidas de error.

```go
import (
	"context"

	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

cliente, err := modalapi.NuevoConToken(ctx, tokenID, tokenSecret)
if err != nil {
	// No se pudo conectar al plano de control o el token no sirve.
	return err
}
defer cliente.Cerrar()
```

`NuevoConToken` verifica la conexión con una sonda barata
(`WorkspaceNameLookup`); si responde, el endpoint y el token sirven.
El cliente crea su propia conexión gRPC con TLS 1.2+ y renueva solo
el JWT efímero que exige `SandboxCreate` (ver `modalapi/authtoken.go`).

Si ya tienes un archivo de cuentas (`cuentas.toml`), usa
`cuentas.Cargar` y `modalapi.Nuevo(ctx, perfil)` en su lugar:

```go
perfiles, _, err := cuentas.Cargar("cuentas.toml")
perfil, err := cuentas.Buscar(perfiles, "kagglecuenta")
cliente, err := modalapi.Nuevo(ctx, perfil)
```

## Inicio rápido

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

func main() {
	ctx := context.Background()
	cliente, err := modalapi.NuevoConToken(ctx,
		os.Getenv("MODAL_TOKEN_ID"),
		os.Getenv("MODAL_TOKEN_SECRET"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer cliente.Cerrar()

	resumen, err := cliente.ResumenCredito(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("workspace: %s\n", cliente.Espacio)
	fmt.Printf("gastado: $%.2f  cobro real: $%.2f\n",
		resumen.Gastado, resumen.CobroReal)
}
```

Ejemplo completo y ejecutable en `examples/credito/main.go`:

```bash
MODAL_TOKEN_ID=ak-... MODAL_TOKEN_SECRET=as-... go run ./examples/credito
```

## Paquetes

| Paquete | Uso |
|---|---|
| `modalapi` | Cliente de la API de Modal: crédito, apps, métricas, registros, volúmenes, despliegue remoto, secretos, tokens proxy, login por navegador, operaciones multi-cuenta, doctor e informe como datos. |
| `cuentas` | Perfiles (struct plano, guardable en DB), resolver de cuenta y modo auto, alarmas, límites de gasto, y la configuración TOML portable. |
| `costos` | Tarifas por GPU y estimaciones de costo. |
| `proyectos` | Escaneo de proyectos `.py` y detección del nombre de la app. |
| `guardia` | Vigilancia que apaga una app cuando el crédito libre baja de un umbral (hook, gracia, apagado en seco). |
| `estado` | Historial de gasto y registro local de despliegues (JSON junto al ejecutable). |

Lo que queda en `internal/` (`terminal`, `navegador`) es propio del
CLI (abrir ventanas del sistema) y no forma parte de la librería.
Todo lo demás que hace el CLI se puede hacer con estos paquetes,
sin archivos: ver "Panel con base de datos".

## API principal (`modalapi`)

El cliente es `*modalapi.Cliente`. Cierra siempre con `Cerrar()`.
Todas las operaciones reciben `context.Context`; `Nuevo`/`NuevoConToken`
aplican un timeout interno de 60 s a la conexión inicial.

### Crédito

```go
resumen, err := cliente.ResumenCredito(ctx)
// resumen.Gastado, resumen.CobroReal, resumen.CreditosAplicados,
// resumen.Desglose (map concepto -> monto), resumen.Ajustes

dias, err := cliente.InformeGasto(ctx, inicio, fin)
// []modalapi.GastoDia: gasto por día para historiales
```

Es el mismo `WorkspaceBillingSummary` que usa `modal billing summary`.

### Apps

```go
apps, err := cliente.ListarApps(ctx)          // []modalapi.App
activas, err := cliente.ListarAppsActivas(ctx) // solo deployed/detached
app, err := cliente.BuscarApp(ctx, "nombre-o-id")
app, err := cliente.DetenerApp(ctx, "nombre-o-id")
app, err := cliente.IniciarApp(ctx, "nombre-o-id") // app, url, error
app, err := cliente.EliminarApp(ctx, "nombre-o-id")
urls := cliente.URLsWeb(ctx, app)              // URLs web de la app
activa := app.Activa()                         // deployed o detached

// Varias cuentas en paralelo, con error por cuenta:
resultados := modalapi.ListarAppsDeCuentas(ctx, perfiles)
// []modalapi.AppsDeCuenta{Cuenta, Apps, Error}, ordenadas por cuenta

// Métricas y registros
app, stats, err := cliente.EstadisticasApp(ctx, "nombre-o-id", desde)
app, salida, registros, err := cliente.RegistrosApp(ctx, "nombre-o-id", "funcion", desde, limite)
```

`EliminarApp` detiene la app (`AppStop`); Modal no tiene borrado
definitivo por API: la app queda en estado `stopped` y su eliminación
total solo se hace en el dashboard de Modal.

### Volúmenes

```go
vols, err := cliente.ListarVolumenes(ctx)      // []modalapi.Volumen
tamano, archivos, ok, err := cliente.TamanoVolumen(ctx, "vol-id")
```

### Secretos

```go
valores, orden, err := modalapi.LeerDotenv(".env") // mapa + claves en orden
secreto, err := cliente.CrearSecreto(ctx, "gpu-workspace", valores, false)
secretos, err := cliente.ListarSecretos(ctx)       // []modalapi.Secreto
secreto, err = cliente.BuscarSecreto(ctx, "gpu-workspace")
secreto, err = cliente.ActualizarSecreto(ctx, "gpu-workspace", map[string]string{"HF_TOKEN": "..."}, []string{"CLAVE_VIEJA"})
secreto, err = cliente.EliminarSecreto(ctx, "gpu-workspace")
```

`CrearSecreto` sin `sobrescribir` falla si el secreto ya existe.
`Secreto` trae nombre, id y nombres de claves; los valores nunca
salen de la API de Modal. `LeerDotenv` sigue el formato de
python-dotenv (comentarios, `export`, comillas simples y dobles con
escapes), sin interpolación de variables.

### Tokens proxy

```go
token, secreto, err := cliente.CrearTokenProxy(ctx, "mi-endpoint")
tokens, err := cliente.ListarTokensProxy(ctx)      // []modalapi.TokenProxy
token, err = cliente.BuscarTokenProxy(ctx, "mi-endpoint")
token, err = cliente.EliminarTokenProxy(ctx, token.ID)
```

El token se crea sin alcance (sirve para cualquier endpoint con
Proxy Auth del workspace). El `secreto` solo se conoce al crearlo;
la API no lo devuelve después.

### Despliegue remoto

```go
// Despliega un .py (o una carpeta con .py) en un Sandbox de Modal.
err := cliente.DesplegarRemoto(ctx, "app.py", os.Stdout)
```

El SDK de Go no cubre el despliegue y definir funciones seguirá
siendo exclusivo de Python, así que el despliegue real (`modal deploy`)
corre **dentro** de un Sandbox de Modal en la nube: se crea el
sandbox con una imagen Python, se instala `modal` con `pip`, se suben
los archivos del proyecto y se ejecuta `modal deploy` ahí. En tu
máquina no se ejecuta Python ni Modal. El sandbox factura tiempo de
ejecución a la cuenta (el `pip install` y el despliegue) y queda
registrado en `despliegues.json`.

## `cuentas`: perfiles y límites

```go
perfiles, presupuesto, err := cuentas.Cargar("cuentas.toml")
perfil, err := cuentas.Buscar(perfiles, "nombre")
cuentas.MascararToken(perfil.TokenID) // "ak-...3y2j"

// Límites de gasto por cuenta (se guardan en el mismo TOML)
limites, err := cuentas.LeerLimites("cuentas.toml")
err = cuentas.EstablecerLimite("cuentas.toml", "nombre", 30.0)

// Modo auto persistente (tabla [modo] del TOML, v0.6.0)
modo, err := cuentas.LeerModo("cuentas.toml") // modo.Auto == true si está activo
err = cuentas.EstablecerModo("cuentas.toml", true)

// Gestión de perfiles (escriben el TOML; Agregar devuelve la ruta)
_, err = cuentas.Agregar("nueva", tokenID, tokenSecret, true, false)
err = cuentas.Renombrar("cuentas.toml", "viejo", "nuevo")
err = cuentas.Eliminar("cuentas.toml", "nombre")
```

Formato del TOML (ver `cuentas.toml.example`): una tabla por cuenta
con `token_id` y `token_secret`, y opcionalmente `active = true`.
`cuentas.Cargar` también entiende el formato de `~/.modal.toml`.

## `costos`: tarifas y estimaciones

```go
// Tarifas por GPU (map[string]float64, $/hora con CPU+RAM incluidos)
costos.Tarifas["T4"]

tarifa, ok := costos.CostoPorHora("T4")
total, err := costos.Estimar("T4", 2) // costo de 2 horas

// Detecta la GPU mencionada en el código de una app
gpu := costos.DetectarGPU(contenidoPython)

// Tabla de precios incluida en el binario o actualizada desde la web
tabla := costos.TablaIncluida()
tabla, err := costos.ActualizarPrecios()
```

Los precios se actualizan desde `modal.com/pricing` con
`precios --actualizar` en el CLI; la librería usa la tabla incluida
en el binario.

## `proyectos` y `estado`

```go
hallazgos, err := proyectos.Escanear("carpeta", 3) // []proyectos.Hallazgo
nombre := proyectos.DetectarNombreApp(contenidoPython)

// Registro local de despliegues e historial de gasto
err = estado.RegistrarDespliegue(estado.Despliegue{...})
despliegues, err := estado.LeerDespliegues()
err = estado.GuardarGasto([]estado.Instantanea{...})
```

`estado` guarda los JSON junto al ejecutable (o en el directorio de
trabajo); si tu programa es una librería de servidor, prefiere tus
propios almacenes y usa `estado` solo como formato compatible con el
CLI.

## Panel con base de datos

Todo el CLI es integrable sin el archivo TOML: los perfiles son un
struct plano (`cuentas.Perfil{Nombre, TokenID, TokenSecret, Activo}`,
con tags JSON) que puedes guardar en texto plano en tu DB y cargar
tal cual. Nada de la librería exige archivos.

**Login (crear un token desde el panel):**

```go
flujo, url, codigo, err := modalapi.IniciarLogin(ctx, "7d")
// Muestra url (y codigo) en tu panel; el usuario autoriza en su
// navegador. Esperar bloquea hasta que autoriza:
resultado, err := flujo.Esperar(ctx)
// resultado.TokenID / TokenSecret / WorkspaceUsername
perfil, err := cuentas.NuevoPerfil(resultado.WorkspaceUsername,
	resultado.TokenID, resultado.TokenSecret)
// INSERT INTO cuentas (nombre, token_id, token_secret) ...
```

Ojo: como el CLI oficial, el flujo levanta un servidor en
`127.0.0.1` que la página de autorización consulta desde el
navegador del usuario; funciona cuando el panel corre en la misma
máquina que el navegador. En un servidor remoto esa página no
alcanza el `127.0.0.1` del servidor. Para tokens pegados a mano,
`modalapi.VerificarToken(ctx, id, secret)` los comprueba antes de
guardarlos.

**Varias cuentas y modo auto:**

```go
perfiles := cargarDesdeDB() // []cuentas.Perfil
limites := cuentas.Limites{} // cero = límite por defecto ($29)

creditos := modalapi.CreditoDeCuentas(ctx, perfiles, limites)
usables := modalapi.UsablesDeCuentas(ctx, perfiles, limites)
elegida, err := cuentas.ResolverUnica(perfiles, cuentas.OpcionesResolver{
	Auto: true, Costo: 1.50, Usables: usables,
})
alarmas := cuentas.EvaluarAlarmas(cuentas.Alarmas{MinimaCuenta: 1}, usables)
verificaciones := modalapi.VerificarCuentas(ctx, perfiles)
corriendo, _ := modalapi.TareasCorriendo(ctx, perfiles)
apps := modalapi.ListarAppsDeCuentas(ctx, perfiles)
revisiones := modalapi.RevisionesCuentas(ctx, perfiles, limites, 0) // doctor
informe := modalapi.Informe(ctx, perfiles, limites, true)           // reporte
```

`cuentas.ResolverUnica` aplica la misma precedencia que el CLI
(explícita > auto > activa > única) y devuelve
`cuentas.ErrSinCuentaElegida` si tu interfaz tiene que preguntar.
`cuentas.Filtrar` es la variante para listados (todas salvo que se
estreche). Tras desplegar, `modalapi.EsperarURL(ctx, url, timeout)`
espera a que la URL responda. La guardia es el paquete `guardia`
(`guardia.Vigilar` con dependencias inyectables, o su config JSON
compatible con el CLI).

## Errores y reintentos

- Los errores de red y de autenticación llegan como `error` normal
  de Go; el mensaje incluye el endpoint que falló (`api.modal.com`
  o `api.modal2.com`, el cliente prueba ambos en orden).
- `Nuevo`/`NuevoConToken` fallan si ningún endpoint responde o el
  token no autoriza: trata ese error como "sin conexión o token
  inválido", no reintentes en bucle sin pausa.
- `DesplegarRemoto` reintenta la subida de archivos al sandbox
  (3 intentos, 5 s entre ellos) porque el router del sandbox puede
  no estar listo al crear. Con `MODAL_CUENTAS_GO_DEBUG=1` el log de
  depuración del SDK va a stderr (sin secretos).
- Una llamada a una herramienta cortada por el límite de salida del
  modelo no es un error de la librería: es el modelo; la librería
  solo transporta la llamada.

## Ciclo de vida

- Llama a `Cerrar()` con `defer` tras crear el cliente, para cerrar
  la conexión gRPC y el cliente del SDK.
- Los tokens viven solo en memoria dentro del cliente; no se
  persisten salvo que tu código llame a `cuentas.GuardarPerfilEn`.

## Versionado

SemVer. La API exportada es un compromiso público: se mantiene
compatible dentro de la misma versión mayor y solo cambia con un
tag nuevo (`v0.5.0`, `v0.6.0`, ...). El tag es la única fuente de
verdad para `go get`; el CLI muestra su versión con
`modal-cuentas-go --version`.

## Licencia

MIT. Ver `LICENSE`.
