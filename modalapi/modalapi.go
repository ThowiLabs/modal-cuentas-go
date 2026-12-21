// Paquete modalapi: cliente de la API de Modal.
//
// Dos capas, separadas a proposito:
//
//  1. SDK oficial de Go (github.com/modal-labs/modal-client/go, v0.11.2):
//     Apps (FromName, Info, Stats, Stop), Environments, Functions,
//     Sandboxes, Volumes. Es la parte publica y estable de la API.
//
//  2. gRPC directo al plano de control (api.modal.com:443, servicio
//     ModalClient de modal_proto/api.proto): lo que el SDK de Go no cubre.
//     El SDK incluye el codigo generado del proto
//     (go/proto/modal_proto), asi que estas llamadas usan el mismo cliente
//     generado que el SDK. La API gRPC no es publica y puede cambiar sin
//     aviso; si cambia, solo hay que tocar este paquete.
//
// Autenticacion: TLS a api.modal.com:443 con los encabezados
// x-modal-token-id y x-modal-token-secret en cada llamada (igual que el
// cliente de Python, modal/client.py). El SDK de Go inyecta ademas en cada
// RPC los encabezados x-modal-client-type, x-modal-client-version,
// x-modal-libmodal-version y x-modal-host (client.go,
// injectRequiredHeaders), pero SOLO cuando marca el mismo: si se le inyecta
// un cliente gRPC ya creado, no los anade. Como este paquete crea la
// conexion y se la pasa al SDK, replica esos encabezados en la conexion
// para que tanto las llamadas directas como las del SDK los lleven, y
// anade x-modal-platform como el cliente de Python. Sin
// x-modal-client-version el servidor rechaza algunos RPCs con
// "No client version provided".
package modalapi

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	modal "github.com/modal-labs/modal-client/go"
	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
)

// Endpoints del plano de control, en orden de preferencia.
var endpoints = []string{"api.modal.com:443", "api.modal2.com:443"}

// versionSDK devuelve la version del SDK oficial de Go en uso (p. ej. "0.11.2").
func versionSDK() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "0.0.0"
	}
	for _, dep := range info.Deps {
		if dep.Path == "github.com/modal-labs/modal-client/go" {
			return strings.TrimPrefix(dep.Version, "v")
		}
	}
	return "0.0.0"
}

// encabezadosCliente son los encabezados de cliente que van en cada
// RPC, sin credenciales: los que inyecta el SDK oficial de Go
// (client.go, injectRequiredHeaders) mas x-modal-platform, que el
// cliente oficial de Python manda en cada llamada y el SDK de Go no
// (sin el, la pagina de autorizacion del flujo de token mostraba
// "Platform: Unknown").
func encabezadosCliente(host string, tipo pb.ClientType) []string {
	return []string{
		"x-modal-client-type", strconv.Itoa(int(tipo)),
		// Version de cliente: se comporta como esta version del SDK de Python.
		"x-modal-client-version", "1.0.0",
		"x-modal-libmodal-version", "modal-go/" + versionSDK(),
		"x-modal-host", host,
		"x-modal-platform", plataforma(),
	}
}

// encabezadosModal devuelve los encabezados que el SDK oficial inyecta en
// cada RPC (client.go, injectRequiredHeaders).
func encabezadosModal(tokenID, tokenSecret, host string) []string {
	return append(encabezadosCliente(host, pb.ClientType_CLIENT_TYPE_LIBMODAL_GO),
		"x-modal-token-id", tokenID,
		"x-modal-token-secret", tokenSecret,
	)
}

// interceptorAnonimo anade solo los encabezados de cliente (sin
// credenciales) a cada RPC unario. Es el dial anonimo del flujo de
// `token new` (py/modal/client.py, _Client.anonymous). En este flujo
// se identifica como el cliente oficial (CLIENT_TYPE_CLIENT, igual
// que el CLI de Python) para que la pagina de autorizacion muestre
// el mismo Client/Platform que con `modal token new`; el resto de
// llamadas se identifican como SDK de Go.
func interceptorAnonimo(host string) grpc.UnaryClientInterceptor {
	pares := encabezadosCliente(host, pb.ClientType_CLIENT_TYPE_CLIENT)
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = metadata.AppendToOutgoingContext(ctx, pares...)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// interceptorUnario anade los encabezados de Modal a cada RPC unario.
func interceptorUnario(tokenID, tokenSecret, host string) grpc.UnaryClientInterceptor {
	pares := encabezadosModal(tokenID, tokenSecret, host)
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = metadata.AppendToOutgoingContext(ctx, pares...)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// interceptorStream anade los encabezados de Modal a cada RPC de streaming.
func interceptorStream(tokenID, tokenSecret, host string) grpc.StreamClientInterceptor {
	pares := encabezadosModal(tokenID, tokenSecret, host)
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		ctx = metadata.AppendToOutgoingContext(ctx, pares...)
		return streamer(ctx, desc, cc, method, opts...)
	}
}

// Cliente agrupa el SDK oficial y el cliente gRPC directo sobre una misma
// conexion. Se crea uno por cuenta (perfil).
type Cliente struct {
	Perfil  cuentas.Perfil
	SDK     *modal.Client
	Stub    pb.ModalClientClient
	conn    *grpc.ClientConn
	Entorno string // nombre del entorno por defecto del workspace
	// Espacio es el nombre del workspace (para construir URLs si hace falta).
	Espacio string
}

// Nuevo abre la conexion gRPC y crea el cliente del SDK sobre ella.
func Nuevo(ctx context.Context, perfil cuentas.Perfil) (*Cliente, error) {
	ctx, cancelar := context.WithTimeout(ctx, 60*time.Second)
	defer cancelar()

	var conn *grpc.ClientConn
	var stub pb.ModalClientClient
	var ultimoErr error
	// El gestor del JWT se crea antes que la conexion porque el
	// interceptor lo captura; su stub se asigna al crear el stub.
	gestor := nuevoGestorAuthToken(nil)
	for _, endpoint := range endpoints {
		host := strings.TrimSuffix(endpoint, ":443")
		c, err := grpc.NewClient(endpoint,
			grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})),
			grpc.WithChainUnaryInterceptor(
				interceptorUnario(perfil.TokenID, perfil.TokenSecret, host),
				interceptorAuthToken(gestor),
			),
			grpc.WithStreamInterceptor(interceptorStream(perfil.TokenID, perfil.TokenSecret, host)),
		)
		if err != nil {
			ultimoErr = err
			continue
		}
		s := pb.NewModalClientClient(c)
		gestor.stub = s
		// Sonda barata: el nombre del workspace. Si responde, el
		// endpoint y las credenciales sirven.
		resp, err := s.WorkspaceNameLookup(ctx, &emptypb.Empty{})
		if err != nil {
			ultimoErr = fmt.Errorf("%s: %w", endpoint, err)
			_ = c.Close()
			continue
		}
		conn, stub = c, s
		ultimoErr = nil
		espacio := resp.GetWorkspaceName()
		if espacio == "" {
			espacio = resp.GetUsername()
		}
		cliente := &Cliente{Perfil: perfil, Stub: stub, conn: conn, Espacio: espacio}
		if err := cliente.completar(ctx); err != nil {
			_ = conn.Close()
			return nil, err
		}
		return cliente, nil
	}
	return nil, fmt.Errorf("no se pudo conectar al plano de control de Modal: %w", ultimoErr)
}

// NuevoConToken crea un cliente directamente con un token de Modal, sin
// pasar por un archivo de cuentas. Es el constructor pensado para usar
// modalapi como libreria desde otro proyecto.
func NuevoConToken(ctx context.Context, tokenID, tokenSecret string) (*Cliente, error) {
	return Nuevo(ctx, cuentas.Perfil{TokenID: tokenID, TokenSecret: tokenSecret})
}

// completar crea el cliente del SDK sobre la conexion ya abierta y resuelve
// el entorno por defecto del workspace.
func (c *Cliente) completar(ctx context.Context) error {
	params := &modal.ClientParams{
		TokenID:            c.Perfil.TokenID,
		TokenSecret:        c.Perfil.TokenSecret,
		ControlPlaneClient: c.Stub,
		ControlPlaneConn:   c.conn,
	}
	// MODAL_CUENTAS_GO_DEBUG=1 vuelca el log de depuracion del SDK
	// (incluido el error real que el sandbox esconde tras "Sandbox is
	// unavailable") a stderr. No lleva secretos.
	if os.Getenv("MODAL_CUENTAS_GO_DEBUG") != "" {
		params.Logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
	sdk, err := modal.NewClientWithOptions(params)
	if err != nil {
		return fmt.Errorf("no se pudo crear el cliente del SDK de Go: %w", err)
	}
	c.SDK = sdk
	c.Entorno = "main"
	if env, err := sdk.Environments.FromContext(ctx); err == nil && env.Name != "" {
		c.Entorno = env.Name
	}
	return nil
}

// Cerrar cierra el cliente del SDK y la conexion gRPC.
func (c *Cliente) Cerrar() {
	if c.SDK != nil {
		c.SDK.Close()
		return
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

// Resumen es el gasto del ciclo de facturacion en curso (este mes).
type Resumen struct {
	Inicio            time.Time
	Fin               time.Time
	Gastado           float64 // costo medido del ciclo (metered_cost)
	CobroReal         float64 // billed_cost: lo que se cobra tras creditos
	CreditosAplicados float64 // valor absoluto del ajuste "credits"
	Desglose          map[string]float64
	Ajustes           map[string]float64 // todos los ajustes del servidor (credits, free_storage, ...)
}

// ResumenCredito llama al RPC WorkspaceBillingSummary, el mismo que usa
// `modal billing summary` en el cliente de Python
// (modal/_workspace.py, _WorkspaceBillingManager.summary). El resumen cubre
// un mes completo alineado al dia 1 en UTC.
// ResumenCredito llama a ResumenCreditoDesde con el dia 1 del mes en
// curso (ver avanzado.go).
func (c *Cliente) ResumenCredito(ctx context.Context) (*Resumen, error) {
	ahora := time.Now().UTC()
	inicio := time.Date(ahora.Year(), ahora.Month(), 1, 0, 0, 0, 0, time.UTC)
	return c.ResumenCreditoDesde(ctx, inicio)
}

// App es una aplicacion de Modal tal como la devuelve el RPC AppList.
type App struct {
	ID          string
	Nombre      string
	Descripcion string
	Estado      string // deployed, stopped, detached, ...
	Creado      time.Time
	Detenido    *time.Time
	Tareas      int32
	Funciones   []string // nombres de funciones de la app
	Servidores  []string // nombres de servidores web de la app
}

// estadoCorto convierte APP_STATE_DEPLOYED en "deployed".
func estadoCorto(estado pb.AppState) string {
	return strings.ToLower(strings.TrimPrefix(estado.String(), "APP_STATE_"))
}

// ListarApps llama al RPC AppList y devuelve TODAS las apps del entorno,
// incluidas las detenidas y deshabilitadas. (El metodo List del SDK de Go
// las excluye; para el inventario del panel hacen falta todas.)
func (c *Cliente) ListarApps(ctx context.Context) ([]App, error) {
	resp, err := c.Stub.AppList(ctx, pb.AppListRequest_builder{
		EnvironmentName: c.Entorno,
	}.Build())
	if err != nil {
		return nil, fmt.Errorf("AppList: %w", err)
	}
	apps := make([]App, 0, len(resp.GetApps()))
	for _, item := range resp.GetApps() {
		app := App{
			ID:          item.GetAppId(),
			Nombre:      item.GetName(),
			Descripcion: item.GetDescription(),
			Estado:      estadoCorto(item.GetState()),
			Creado:      time.Unix(int64(item.GetCreatedAt()), 0).UTC(),
			Tareas:      item.GetNRunningTasks(),
		}
		if item.GetStoppedAt() > 0 {
			t := time.Unix(int64(item.GetStoppedAt()), 0).UTC()
			app.Detenido = &t
		}
		if md := item.GetMetadata(); md != nil {
			for nombre := range md.GetFunctions() {
				app.Funciones = append(app.Funciones, nombre)
			}
			for nombre := range md.GetServers() {
				app.Servidores = append(app.Servidores, nombre)
			}
		}
		apps = append(apps, app)
	}
	return apps, nil
}

// Activa dice si la app esta desplegada y atendiendo: estado
// deployed (o detached, desplegada sin cliente conectado). Una app
// activa puede tener 0 tareas si nadie la esta llamando; para saber
// si hay contenedores corriendo ahora mismo, mira Tareas > 0.
func (a App) Activa() bool {
	return a.Estado == "deployed" || a.Estado == "detached"
}

// ListarAppsActivas devuelve solo las apps activas de la cuenta.
func (c *Cliente) ListarAppsActivas(ctx context.Context) ([]App, error) {
	apps, err := c.ListarApps(ctx)
	if err != nil {
		return nil, err
	}
	var activas []App
	for _, app := range apps {
		if app.Activa() {
			activas = append(activas, app)
		}
	}
	return activas, nil
}

// AppsDeCuenta es el resultado de listar las apps de una cuenta en
// ListarAppsDeCuentas: o Apps o Error, nunca los dos.
type AppsDeCuenta struct {
	Cuenta string
	Apps   []App
	Error  error
}

// ListarAppsDeCuentas lista las apps de varias cuentas en paralelo,
// una entrada por cuenta, ordenadas por nombre de cuenta. Una cuenta
// que falla no tumba a las demas: su entrada lleva Error.
func ListarAppsDeCuentas(ctx context.Context, perfiles []cuentas.Perfil) []AppsDeCuenta {
	salida := make([]AppsDeCuenta, len(perfiles))
	var wg sync.WaitGroup
	for i, perfil := range perfiles {
		wg.Add(1)
		go func(i int, perfil cuentas.Perfil) {
			defer wg.Done()
			salida[i].Cuenta = perfil.Nombre
			cliente, err := Nuevo(ctx, perfil)
			if err != nil {
				salida[i].Error = err
				return
			}
			defer cliente.Cerrar()
			salida[i].Apps, salida[i].Error = cliente.ListarApps(ctx)
		}(i, perfil)
	}
	wg.Wait()
	sort.Slice(salida, func(i, j int) bool { return salida[i].Cuenta < salida[j].Cuenta })
	return salida
}

// URLsWeb resuelve la URL publica de cada funcion/servidor web de la app
// con el SDK oficial (Function.GetWebURL). Devuelve solo las que existen.
func (c *Cliente) URLsWeb(ctx context.Context, app App) []string {
	vistas := map[string]bool{}
	var urls []string
	for _, nombre := range append(append([]string{}, app.Funciones...), app.Servidores...) {
		if vistas[nombre] {
			continue
		}
		vistas[nombre] = true
		fn, err := c.SDK.Functions.FromName(ctx, app.Nombre, nombre, &modal.FunctionFromNameParams{
			Environment: c.Entorno,
		})
		if err != nil {
			continue
		}
		if url := fn.GetWebURL(); url != "" {
			urls = append(urls, url)
		}
	}
	return urls
}

// BuscarApp devuelve la app con ese id (o nombre, si no hay id igual).
func (c *Cliente) BuscarApp(ctx context.Context, idONombre string) (App, error) {
	apps, err := c.ListarApps(ctx)
	if err != nil {
		return App{}, err
	}
	for _, app := range apps {
		if app.ID == idONombre {
			return app, nil
		}
	}
	for _, app := range apps {
		if app.Nombre == idONombre {
			return app, nil
		}
	}
	return App{}, fmt.Errorf("no hay ninguna app con id o nombre %q en la cuenta %s", idONombre, c.Perfil.Nombre)
}

// DetenerApp detiene una app con el SDK oficial (App.Stop). Se resuelve el
// nombre a partir del id para poder usar el handle del SDK.
func (c *Cliente) DetenerApp(ctx context.Context, idONombre string) (App, error) {
	app, err := c.BuscarApp(ctx, idONombre)
	if err != nil {
		return App{}, err
	}
	handle, err := c.SDK.Apps.FromName(ctx, app.Nombre, &modal.AppFromNameParams{
		Environment: c.Entorno,
	})
	if err != nil {
		return App{}, fmt.Errorf("no se pudo abrir la app %q: %w", app.Nombre, err)
	}
	if err := handle.Stop(ctx, &modal.AppStopParams{}); err != nil {
		return App{}, fmt.Errorf("no se pudo detener la app %q: %w", app.Nombre, err)
	}
	return app, nil
}

// EliminarApp elimina una app: en Modal no hay borrado por API, asi
// que es detenerla de forma permanente, igual que delete_app en
// Python (alias de stop_app). La app deja de aparecer en la lista
// cuando Modal la retira; el borrado total es en el dashboard.
func (c *Cliente) EliminarApp(ctx context.Context, idONombre string) (App, error) {
	return c.DetenerApp(ctx, idONombre)
}

// El SDK de Go no tiene rollover, asi que se llama al RPC AppRollover
// directamente. Devuelve la URL de la app tras el rollover.
func (c *Cliente) IniciarApp(ctx context.Context, idONombre string) (App, string, error) {
	app, err := c.BuscarApp(ctx, idONombre)
	if err != nil {
		return App{}, "", err
	}
	resp, err := c.Stub.AppRollover(ctx, pb.AppRolloverRequest_builder{
		AppId: app.ID,
	}.Build())
	if err != nil {
		return App{}, "", fmt.Errorf("AppRollover: %w", err)
	}
	return app, resp.GetUrl(), nil
}

// InfoToken es lo que devuelve `modal token info` en el cliente de
// Python (RPC TokenInfoGet): a que workspace pertenece el token, quien
// es su dueno y cuando caduca. Es la verificacion real de un perfil:
// si el RPC responde, el token sirve; si falla, no.
type InfoToken struct {
	TokenID     string
	Workspace   string // nombre del workspace (o el usuario si no hay)
	WorkspaceID string
	NombreToken string
	Usuario     string
	Creado      time.Time // cero si el servidor no lo da
	Expira      time.Time // cero si el token no caduca o no lo da
}

// InfoToken llama al RPC TokenInfoGet con el perfil de este cliente.
func (c *Cliente) InfoToken(ctx context.Context) (*InfoToken, error) {
	resp, err := c.Stub.TokenInfoGet(ctx, pb.TokenInfoGetRequest_builder{}.Build())
	if err != nil {
		return nil, fmt.Errorf("TokenInfoGet: %w", err)
	}
	info := &InfoToken{
		TokenID:     resp.GetTokenId(),
		Workspace:   resp.GetWorkspaceName(),
		WorkspaceID: resp.GetWorkspaceId(),
		NombreToken: resp.GetTokenName(),
	}
	if info.Workspace == "" {
		info.Workspace = c.Espacio
	}
	if id := resp.GetUserIdentity(); id != nil {
		info.Usuario = id.GetUsername()
	} else if id := resp.GetServiceUserIdentity(); id != nil {
		info.Usuario = id.GetServiceUserName()
	}
	if ts := resp.GetCreatedAt(); ts != nil {
		info.Creado = ts.AsTime()
	}
	if ts := resp.GetExpiresAt(); ts != nil {
		info.Expira = ts.AsTime()
	}
	return info, nil
}
