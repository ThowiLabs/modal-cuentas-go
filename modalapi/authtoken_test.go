package modalapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"sync"
	"testing"
	"time"

	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// jwtPrueba construye un JWT sin firmar con el `exp` dado (solo para
// probar el parseo y la cache; nunca se verifica la firma).
func jwtPrueba(t *testing.T, expira time.Time) string {
	t.Helper()
	cabecera, _ := json.Marshal(map[string]string{"alg": "none"})
	payload, _ := json.Marshal(map[string]int64{"exp": expira.Unix()})
	return base64.RawURLEncoding.EncodeToString(cabecera) + "." +
		base64.RawURLEncoding.EncodeToString(payload) + ".firma"
}

func TestExpiracionJWT(t *testing.T) {
	ahora := time.Now()
	if got := expiracionJWT(jwtPrueba(t, ahora.Add(time.Hour))); got != ahora.Add(time.Hour).Unix() {
		t.Errorf("expiracion = %d", got)
	}
	for _, malo := range []string{"", "a.b", "a.!!!.c", "a." + base64.RawURLEncoding.EncodeToString([]byte("no-json")) + ".c"} {
		if got := expiracionJWT(malo); got != 0 {
			t.Errorf("expiracionJWT(%q) = %d, quiero 0", malo, got)
		}
	}
}

// servidorAuthToken cuenta las llamadas a AuthTokenGet y guarda el
// encabezado x-modal-auth-token que llega en TokenInfoGet.
type servidorAuthToken struct {
	pb.UnimplementedModalClientServer
	mu             sync.Mutex
	llamadasAuth   int
	tokensVistos   []string
	tokenEntregado string
}

func (s *servidorAuthToken) AuthTokenGet(ctx context.Context, _ *pb.AuthTokenGetRequest) (*pb.AuthTokenGetResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.llamadasAuth++
	return pb.AuthTokenGetResponse_builder{Token: s.tokenEntregado}.Build(), nil
}

func (s *servidorAuthToken) TokenInfoGet(ctx context.Context, _ *pb.TokenInfoGetRequest) (*pb.TokenInfoGetResponse, error) {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		s.mu.Lock()
		s.tokensVistos = append(s.tokensVistos, md.Get("x-modal-auth-token")...)
		s.mu.Unlock()
	}
	return pb.TokenInfoGetResponse_builder{TokenId: "ak-1"}.Build(), nil
}

func (s *servidorAuthToken) llamadas() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.llamadasAuth
}

func (s *servidorAuthToken) vistos() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.tokensVistos...)
}

func TestInterceptorAuthToken(t *testing.T) {
	servidor := &servidorAuthToken{tokenEntregado: jwtPrueba(t, time.Now().Add(time.Hour))}
	escucha, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	grpcServidor := grpc.NewServer()
	pb.RegisterModalClientServer(grpcServidor, servidor)
	go grpcServidor.Serve(escucha)
	defer grpcServidor.Stop()

	gestor := nuevoGestorAuthToken(nil)
	conn, err := grpc.NewClient(escucha.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			interceptorUnario("ak-1", "secreto", "127.0.0.1"),
			interceptorAuthToken(gestor),
		),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	stub := pb.NewModalClientClient(conn)
	gestor.stub = stub

	ctx := context.Background()
	// Dos llamadas: el JWT se pide una sola vez (cache) y llega en
	// las dos como encabezado.
	for i := 0; i < 2; i++ {
		if _, err := stub.TokenInfoGet(ctx, &pb.TokenInfoGetRequest{}); err != nil {
			t.Fatalf("TokenInfoGet %d: %v", i, err)
		}
	}
	if got := servidor.llamadas(); got != 1 {
		t.Errorf("AuthTokenGet se llamo %d veces, quiero 1", got)
	}
	vistos := servidor.vistos()
	if len(vistos) != 2 {
		t.Fatalf("x-modal-auth-token llego %d veces, quiero 2", len(vistos))
	}
	for _, v := range vistos {
		if v != servidor.tokenEntregado {
			t.Errorf("x-modal-auth-token = %q", v)
		}
	}

	// Con el token caducado se vuelve a pedir.
	servidor.mu.Lock()
	servidor.tokenEntregado = jwtPrueba(t, time.Now().Add(time.Hour))
	servidor.mu.Unlock()
	gestor.mu.Lock()
	gestor.token = jwtPrueba(t, time.Now().Add(-time.Hour))
	gestor.refrescarEn = time.Now().Add(-time.Minute)
	gestor.mu.Unlock()
	if _, err := stub.TokenInfoGet(ctx, &pb.TokenInfoGetRequest{}); err != nil {
		t.Fatalf("TokenInfoGet tras caducar: %v", err)
	}
	if got := servidor.llamadas(); got != 2 {
		t.Errorf("AuthTokenGet se llamo %d veces, quiero 2", got)
	}
}
