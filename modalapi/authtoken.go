// Token de autenticacion efimero (JWT) para los RPCs del plano de control.
//
// El SDK oficial de Go, cuando marca su propia conexion, anade a cada RPC
// unario (salvo AuthTokenGet) el encabezado `x-modal-auth-token`: un JWT
// efimero que se obtiene con el RPC AuthTokenGet (client.go,
// authTokenInterceptor, y auth_token_manager.go para la cache y el
// refresco). Al inyectarle al SDK nuestra propia conexion
// (ControlPlaneClient/Conn), el SDK no instala esos interceptores; este
// paquete ya replicaba los encabezados de cliente y de token, pero no el
// JWT. La mayoria de RPCs funcionan sin el, pero SandboxCreate lo exige
// y el servidor responde "Unauthenticated: Jwt is missing". Este archivo
// replica ese interceptor, con cache y refresco antes de caducar.
package modalapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// metodoAuthTokenGet es el RPC que entrega el JWT; no lleva el propio
// JWT (igual que en el SDK: salta el interceptor para no atascarse).
const metodoAuthTokenGet = "/modal.client.ModalClient/AuthTokenGet"

// claveSinAuthToken marca en el contexto que la llamada no debe llevar
// el JWT: es la via por la que el gestor pide su propio AuthTokenGet.
type claveSinAuthToken struct{}

func sinAuthToken(ctx context.Context) context.Context {
	return context.WithValue(ctx, claveSinAuthToken{}, true)
}

func llevaAuthToken(ctx context.Context) bool {
	v, _ := ctx.Value(claveSinAuthToken{}).(bool)
	return !v
}

// expiracionJWT lee el `exp` (epoch, segundos) del payload de un JWT
// sin verificar la firma: solo se usa para decidir cuando refrescar.
// Devuelve 0 si no se puede leer.
func expiracionJWT(token string) int64 {
	partes := strings.Split(token, ".")
	if len(partes) != 3 {
		return 0
	}
	datos, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil {
		return 0
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(datos, &claims); err != nil {
		return 0
	}
	return claims.Exp
}

// gestorAuthToken pide el JWT con AuthTokenGet y lo guarda hasta poco
// antes de caducar (80% de su vida restante, como el refresco
// proactivo del SDK). Sin `exp` legible usa 20 minutos, el valor por
// defecto del SDK.
type gestorAuthToken struct {
	stub pb.ModalClientClient

	mu          sync.Mutex
	token       string
	refrescarEn time.Time
}

func nuevoGestorAuthToken(stub pb.ModalClientClient) *gestorAuthToken {
	return &gestorAuthToken{stub: stub}
}

func (g *gestorAuthToken) obtener(ctx context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.token != "" && time.Now().Before(g.refrescarEn) {
		return g.token, nil
	}
	resp, err := g.stub.AuthTokenGet(sinAuthToken(ctx), &pb.AuthTokenGetRequest{})
	if err != nil {
		return "", fmt.Errorf("no se pudo obtener el token de autenticacion: %w", err)
	}
	token := resp.GetToken()
	if token == "" {
		return "", fmt.Errorf("el servidor no devolvio token de autenticacion")
	}
	expira := expiracionJWT(token)
	vida := time.Duration(20 * time.Minute)
	if expira > 0 {
		vida = time.Until(time.Unix(expira, 0))
		if vida <= 0 {
			vida = time.Minute
		}
	}
	g.token = token
	g.refrescarEn = time.Now().Add(vida * 80 / 100)
	return token, nil
}

// interceptorAuthToken replica el authTokenInterceptor del SDK: anade
// `x-modal-auth-token` a cada RPC unario salvo AuthTokenGet (y salvo
// las llamadas marcadas con sinAuthToken).
func interceptorAuthToken(gestor *gestorAuthToken) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, metodo string, req, resp any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if metodo == metodoAuthTokenGet || !llevaAuthToken(ctx) {
			return invoker(ctx, metodo, req, resp, cc, opts...)
		}
		token, err := gestor.obtener(ctx)
		if err != nil {
			return fmt.Errorf("no se pudo obtener el token de autenticacion: %w", err)
		}
		ctx = metadata.AppendToOutgoingContext(ctx, "x-modal-auth-token", token)
		return invoker(ctx, metodo, req, resp, cc, opts...)
	}
}
