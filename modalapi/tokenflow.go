// Flujo de `modal token new` en Go puro (sin el CLI de Python).
//
// Replica py/modal/token_flow.py y py/modal/cli/token.py del cliente
// oficial de Python:
//
//  1. Dial gRPC ANONIMO al plano de control (sin credenciales).
//  2. Servidor HTTP temporal en 127.0.0.1 con puerto aleatorio: GET /
//     devuelve el token_flow_id, solo al origen de la pagina web.
//  3. TokenFlowCreate -> web_url + code + wait_secret.
//  4. Se abre web_url en el navegador; el usuario inicia sesion y
//     Modal crea el token.
//  5. Se sondea TokenFlowWait (40 s por intento) hasta que responde
//     con token_id / token_secret.
//
// La verificacion del token y el guardado en el archivo de cuentas
// los hace quien llama (con Nuevo + cuentas.GuardarPerfilEn), igual
// que _set_token en Python.
package modalapi

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// ExpiracionMaximaSegundos es el maximo que acepta TokenFlowCreate
// (2^32 - 1 segundos, como en el cliente de Python).
const ExpiracionMaximaSegundos = uint32(0xFFFFFFFF)

// ParseExpiracion convierte "30m", "12h", "7d" o "90d" (tambien "s")
// a segundos, como parse_duration en el cliente de Python. "" es 0
// (sin caducidad explicita: la maxima del workspace).
func ParseExpiracion(texto string) (uint32, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return 0, nil
	}
	m := regexp.MustCompile(`^(\d+)([smhd])$`).FindStringSubmatch(texto)
	if m == nil {
		return 0, fmt.Errorf("la caducidad %q no es valida: usa un numero con s, m, h o d (por ejemplo 7d)", texto)
	}
	n, err := strconv.ParseUint(m[1], 10, 32)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("la caducidad %q no es valida: tiene que ser mayor que cero", texto)
	}
	multiplicador := map[string]uint64{"s": 1, "m": 60, "h": 3600, "d": 86400}[m[2]]
	segundos := n * multiplicador
	if segundos > uint64(ExpiracionMaximaSegundos) {
		return 0, fmt.Errorf("la caducidad %q supera el maximo permitido", texto)
	}
	return uint32(segundos), nil
}

// DialAnonimo abre un cliente gRPC anonimo al plano de control (sin
// credenciales), probando los endpoints en orden. Devuelve el stub y
// la conexion (hay que cerrarla con conn.Close()).
func DialAnonimo(ctx context.Context) (pb.ModalClientClient, *grpc.ClientConn, error) {
	ctx, cancelar := context.WithTimeout(ctx, 60*time.Second)
	defer cancelar()
	var ultimoErr error
	for _, endpoint := range endpoints {
		host := strings.TrimSuffix(endpoint, ":443")
		conn, err := grpc.NewClient(endpoint,
			grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})),
			grpc.WithUnaryInterceptor(interceptorAnonimo(host)),
		)
		if err != nil {
			ultimoErr = err
			continue
		}
		stub := pb.NewModalClientClient(conn)
		// Sonda: crear el flujo exige conexion, pero no se puede
		// probar sin puerto local; basta con que el dial no falle.
		// La llamada real (TokenFlowCreate) dara el error si no hay red.
		return stub, conn, nil
	}
	return nil, nil, fmt.Errorf("no se pudo conectar al plano de control de Modal: %w", ultimoErr)
}

// ResultadoToken es lo que devuelve el flujo al completarse.
type ResultadoToken struct {
	TokenID           string
	TokenSecret       string
	WorkspaceUsername string // usuario/workspace del token nuevo
}

// FlujoToken es el estado del flujo `token new` en curso.
type FlujoToken struct {
	stub       pb.ModalClientClient
	conn       *grpc.ClientConn // nil si el stub lo aporto quien llama
	flowID     string
	origenWeb  string
	esperaSec  string
	mu         sync.Mutex
	expiracion uint32
	servidor   *http.Server
}

// IniciarLogin es el login en una llamada: conecta en anonimo, crea
// el flujo y devuelve la URL de autorizacion (y el codigo, si lo
// hay) para mostrarla donde sea (navegador, panel web, QR). Luego
// flujo.Esperar(ctx) bloquea hasta que el usuario autoriza y
// devuelve el token nuevo, listo para guardar donde sea (toml, DB).
// expiracion es "" (maxima del workspace) o "30m"/"12h"/"7d"/"90d".
//
// Ojo: como el CLI oficial, el flujo levanta un servidor en
// 127.0.0.1 que la pagina de autorizacion consulta desde el
// navegador del usuario; funciona cuando este proceso corre en la
// misma maquina que el navegador (panel local). En un servidor
// remoto la pagina no alcanza ese 127.0.0.1.
func IniciarLogin(ctx context.Context, expiracion string) (flujo *FlujoToken, url string, codigo string, err error) {
	segundos, err := ParseExpiracion(expiracion)
	if err != nil {
		return nil, "", "", err
	}
	stub, conn, err := DialAnonimo(ctx)
	if err != nil {
		return nil, "", "", err
	}
	flujo, url, codigo, err = IniciarFlujo(ctx, stub, segundos, nil)
	if err != nil {
		_ = conn.Close()
		return nil, "", "", err
	}
	flujo.conn = conn
	return flujo, url, codigo, nil
}

// IniciarFlujo crea el flujo: levanta el servidor local, pide
// TokenFlowCreate y devuelve el flujo con la URL de autorizacion y el
// codigo (si lo hay). abrirNavegador se llama con la URL (nil = no
// abrir, solo imprimir la URL). El servidor local queda corriendo
// hasta que se llame a Esperar o se cancele el contexto.
func IniciarFlujo(ctx context.Context, stub pb.ModalClientClient, expiracion uint32, abrirNavegador func(string) bool) (*FlujoToken, string, string, error) {
	flujo := &FlujoToken{stub: stub, expiracion: expiracion}
	escucha, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", "", fmt.Errorf("no se pudo abrir el servidor local para el flujo de token: %w", err)
	}
	puerto := escucha.Addr().(*net.TCPAddr).Port
	servidor := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			flujo.mu.Lock()
			defer flujo.mu.Unlock()
			// Solo la pagina web de este flujo puede leer el id.
			w.Header().Set("Access-Control-Allow-Origin", flujo.origenWeb)
			fmt.Fprint(w, flujo.flowID)
		}),
	}
	go func() { _ = servidor.Serve(escucha) }()
	go func() {
		<-ctx.Done()
		_ = servidor.Close()
	}()

	resp, err := stub.TokenFlowCreate(ctx, pb.TokenFlowCreateRequest_builder{
		UtmSource:        "modal-cuentas-go",
		LocalhostPort:    int32(puerto),
		ExpiresInSeconds: expiracion,
	}.Build())
	if err != nil {
		_ = servidor.Close()
		return nil, "", "", fmt.Errorf("TokenFlowCreate: %w", err)
	}
	flujo.mu.Lock()
	flujo.flowID = resp.GetTokenFlowId()
	flujo.esperaSec = resp.GetWaitSecret()
	if u, err := url.Parse(resp.GetWebUrl()); err == nil {
		flujo.origenWeb = u.Scheme + "://" + u.Host
	}
	flujo.mu.Unlock()
	if abrirNavegador != nil {
		abrirNavegador(resp.GetWebUrl())
	}
	// Guardar el servidor para cerrarlo al terminar.
	flujo.servidor = servidor
	return flujo, resp.GetWebUrl(), resp.GetCode(), nil
}

// Esperar sondea TokenFlowWait hasta que el usuario autoriza en el
// navegador (40 s por intento, como en Python) o se agota el contexto.
// Devuelve el token nuevo. Cierra el servidor local al terminar.
func (f *FlujoToken) Esperar(ctx context.Context) (*ResultadoToken, error) {
	defer func() {
		if f.servidor != nil {
			_ = f.servidor.Close()
		}
		if f.conn != nil {
			_ = f.conn.Close()
		}
	}()
	for {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("el flujo de token se cancelo o agoto el tiempo: %w", err)
		}
		llamada, cancelar := context.WithTimeout(ctx, 45*time.Second)
		resp, err := f.stub.TokenFlowWait(llamada, pb.TokenFlowWaitRequest_builder{
			TokenFlowId: f.flowID,
			Timeout:     40,
			WaitSecret:  f.esperaSec,
		}.Build())
		cancelar()
		if err != nil {
			return nil, fmt.Errorf("TokenFlowWait: %w", err)
		}
		if resp.GetTimeout() {
			continue
		}
		return &ResultadoToken{
			TokenID:           resp.GetTokenId(),
			TokenSecret:       resp.GetTokenSecret(),
			WorkspaceUsername: resp.GetWorkspaceUsername(),
		}, nil
	}
}
