package modalapi

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
)

// servidorFalso implementa solo los RPCs que usan los tests de este
// paquete, sobre un servidor gRPC local. Nada toca la API real.
type servidorFalso struct {
	pb.UnimplementedModalClientServer
}

func (s *servidorFalso) TokenFlowCreate(ctx context.Context, req *pb.TokenFlowCreateRequest) (*pb.TokenFlowCreateResponse, error) {
	if req.GetLocalhostPort() == 0 {
		return nil, fmt.Errorf("falta el puerto local")
	}
	if req.GetExpiresInSeconds() != 604800 {
		return nil, fmt.Errorf("expires_in_seconds = %d", req.GetExpiresInSeconds())
	}
	return pb.TokenFlowCreateResponse_builder{
		TokenFlowId: "flujo-1",
		WebUrl:      "https://modal.com/token/abc",
		Code:        "ABC-123",
		WaitSecret:  "secreto-espera",
	}.Build(), nil
}

func (s *servidorFalso) TokenFlowWait(ctx context.Context, req *pb.TokenFlowWaitRequest) (*pb.TokenFlowWaitResponse, error) {
	if req.GetTokenFlowId() != "flujo-1" || req.GetWaitSecret() != "secreto-espera" {
		return nil, fmt.Errorf("flujo o secreto incorrectos")
	}
	return pb.TokenFlowWaitResponse_builder{
		TokenId:           "ak-nuevo1234567890",
		TokenSecret:       "secreto-nuevo",
		WorkspaceUsername: "Mi Workspace",
	}.Build(), nil
}

func (s *servidorFalso) TokenInfoGet(ctx context.Context, _ *pb.TokenInfoGetRequest) (*pb.TokenInfoGetResponse, error) {
	return pb.TokenInfoGetResponse_builder{
		TokenId:       "ak-1234567890abcdef",
		WorkspaceId:   "ws-1",
		WorkspaceName: "mi-workspace",
		UserIdentity: pb.UserIdentity_builder{
			Username: "usuario-prueba",
		}.Build(),
		CreatedAt: timestamppb.New(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)),
		ExpiresAt: timestamppb.New(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)),
		TokenName: "token-prueba",
	}.Build(), nil
}

// clienteFalso abre un Cliente contra el servidor gRPC falso local.
func clienteFalso(t *testing.T) (*Cliente, func()) {
	t.Helper()
	escucha, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	servidor := grpc.NewServer()
	pb.RegisterModalClientServer(servidor, &servidorFalso{})
	go servidor.Serve(escucha)
	conn, err := grpc.NewClient(escucha.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	cliente := &Cliente{
		Perfil:  cuentas.Perfil{Nombre: "prueba", TokenID: "ak-1234567890abcdef", TokenSecret: "secreto"},
		Stub:    pb.NewModalClientClient(conn),
		Entorno: "main",
		Espacio: "mi-workspace",
	}
	return cliente, func() {
		_ = conn.Close()
		servidor.Stop()
	}
}

func TestInfoToken(t *testing.T) {
	cliente, cerrar := clienteFalso(t)
	defer cerrar()
	info, err := cliente.InfoToken(context.Background())
	if err != nil {
		t.Fatalf("InfoToken: %v", err)
	}
	if info.Workspace != "mi-workspace" || info.WorkspaceID != "ws-1" {
		t.Errorf("workspace = %q/%q", info.Workspace, info.WorkspaceID)
	}
	if info.Usuario != "usuario-prueba" || info.NombreToken != "token-prueba" {
		t.Errorf("usuario/token = %q/%q", info.Usuario, info.NombreToken)
	}
	if info.TokenID != "ak-1234567890abcdef" {
		t.Errorf("token id = %q", info.TokenID)
	}
	if info.Creado.Year() != 2026 || info.Creado.Month() != time.January || info.Creado.Day() != 2 {
		t.Errorf("creado = %v", info.Creado)
	}
	if info.Expira.Year() != 2026 || info.Expira.Month() != time.December || info.Expira.Day() != 31 {
		t.Errorf("expira = %v", info.Expira)
	}
}

func TestFlujoToken(t *testing.T) {
	cliente, cerrar := clienteFalso(t)
	defer cerrar()
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	abierta := ""
	flujo, webURL, codigo, err := IniciarFlujo(ctx, cliente.Stub, 604800, func(url string) bool {
		abierta = url
		return true
	})
	if err != nil {
		t.Fatalf("IniciarFlujo: %v", err)
	}
	if webURL != "https://modal.com/token/abc" || codigo != "ABC-123" || abierta != webURL {
		t.Errorf("webURL/codigo/abierta = %q/%q/%q", webURL, codigo, abierta)
	}
	resultado, err := flujo.Esperar(ctx)
	if err != nil {
		t.Fatalf("Esperar: %v", err)
	}
	if resultado.TokenID != "ak-nuevo1234567890" || resultado.TokenSecret != "secreto-nuevo" {
		t.Errorf("resultado = %+v", resultado)
	}
	if resultado.WorkspaceUsername != "Mi Workspace" {
		t.Errorf("workspace = %q", resultado.WorkspaceUsername)
	}
}

func TestParseExpiracion(t *testing.T) {
	casos := map[string]uint32{
		"":    0,
		"30m": 1800,
		"12h": 43200,
		"7d":  604800,
		"90d": 7776000,
		"60s": 60,
	}
	for entrada, esperado := range casos {
		got, err := ParseExpiracion(entrada)
		if err != nil || got != esperado {
			t.Errorf("ParseExpiracion(%q) = %d, %v; quiero %d", entrada, got, err, esperado)
		}
	}
	for _, malo := range []string{"0d", "7", "7x", "-1d", "1w", "999999999999d"} {
		if _, err := ParseExpiracion(malo); err == nil {
			t.Errorf("ParseExpiracion(%q) deberia dar error", malo)
		}
	}
}
