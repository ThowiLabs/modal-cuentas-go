package modalapi

import (
	"context"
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
