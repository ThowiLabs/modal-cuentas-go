package modalapi

import (
	"strconv"
	"strings"
	"testing"

	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
)

// La cadena de plataforma tiene el formato del cliente oficial:
// Sistema-version-arquitectura, tres partes sin guiones internos.
func TestPlataformaFormato(t *testing.T) {
	p := plataforma()
	partes := strings.Split(p, "-")
	if len(partes) != 3 {
		t.Fatalf("plataforma() = %q, quiero 3 partes separadas por guion", p)
	}
	for _, parte := range partes {
		if parte == "" {
			t.Fatalf("plataforma() = %q, parte vacia", p)
		}
	}
	if partes[0] != sistemaSO() || partes[2] != maquinaSO() {
		t.Fatalf("plataforma() = %q, sistema/maquina no cuadran", p)
	}
	t.Logf("plataforma() = %q", p)
}

func valorEncabezado(pares []string, clave string) string {
	for i := 0; i+1 < len(pares); i += 2 {
		if pares[i] == clave {
			return pares[i+1]
		}
	}
	return ""
}

// Los encabezados llevan x-modal-platform siempre; el tipo de
// cliente es el que pide quien llama (Go en general, cliente oficial
// en el flujo de token).
func TestEncabezadosClientePlataformaYTipo(t *testing.T) {
	anonimo := encabezadosCliente("api.modal.com", pb.ClientType_CLIENT_TYPE_CLIENT)
	if got := valorEncabezado(anonimo, "x-modal-client-type"); got != strconv.Itoa(int(pb.ClientType_CLIENT_TYPE_CLIENT)) {
		t.Fatalf("tipo anonimo = %q, quiero CLIENT_TYPE_CLIENT", got)
	}
	if got := valorEncabezado(anonimo, "x-modal-platform"); got != plataforma() {
		t.Fatalf("x-modal-platform anonimo = %q, quiero %q", got, plataforma())
	}
	normal := encabezadosModal("ak-x", "as-y", "api.modal.com")
	if got := valorEncabezado(normal, "x-modal-client-type"); got != strconv.Itoa(int(pb.ClientType_CLIENT_TYPE_LIBMODAL_GO)) {
		t.Fatalf("tipo normal = %q, quiero CLIENT_TYPE_LIBMODAL_GO", got)
	}
	if got := valorEncabezado(normal, "x-modal-platform"); got != plataforma() {
		t.Fatalf("x-modal-platform normal = %q, quiero %q", got, plataforma())
	}
}
