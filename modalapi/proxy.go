package modalapi

import (
	"context"
	"fmt"
	"sort"
	"time"

	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

// TokenProxy es un Proxy Token de Modal: la credencial con la que un
// cliente externo se autentica contra un endpoint web con Proxy Auth
// (encabezados Modal-Key / Modal-Secret). El secreto solo se conoce
// al crearlo; despues la API no lo devuelve.
type TokenProxy struct {
	ID         string
	Nombre     string
	Creado     time.Time
	ConAlcance bool // limitado a entornos concretos (scoped)
}

// CrearTokenProxy crea un token proxy sin alcance (sirve para
// cualquier endpoint con Proxy Auth del workspace, como el que crea
// el dashboard) y devuelve el token y su secreto. El secreto se
// muestra una sola vez: hay que guardarlo al momento.
func (c *Cliente) CrearTokenProxy(ctx context.Context, nombre string) (TokenProxy, string, error) {
	resp, err := c.Stub.WebhookTokenCreate(ctx, pb.WebhookTokenCreateRequest_builder{
		Scoped: false,
		Name:   nombre,
	}.Build())
	if err != nil {
		return TokenProxy{}, "", fmt.Errorf("no se pudo crear el token proxy: %w", err)
	}
	return TokenProxy{ID: resp.GetTokenId(), Nombre: nombre, Creado: time.Now().UTC()}, resp.GetTokenSecret(), nil
}

// ListarTokensProxy devuelve los tokens proxy del workspace,
// ordenados por nombre y luego id.
func (c *Cliente) ListarTokensProxy(ctx context.Context) ([]TokenProxy, error) {
	resp, err := c.Stub.WebhookTokenList(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, fmt.Errorf("no se pudieron listar los tokens proxy: %w", err)
	}
	var salida []TokenProxy
	for _, token := range resp.GetTokens() {
		item := TokenProxy{
			ID:         token.GetTokenId(),
			Nombre:     token.GetName(),
			ConAlcance: token.GetScoped(),
		}
		if token.GetCreatedAt() > 0 {
			item.Creado = time.Unix(int64(token.GetCreatedAt()), 0).UTC()
		}
		salida = append(salida, item)
	}
	sort.Slice(salida, func(i, j int) bool {
		if salida[i].Nombre != salida[j].Nombre {
			return salida[i].Nombre < salida[j].Nombre
		}
		return salida[i].ID < salida[j].ID
	})
	return salida, nil
}

// BuscarTokenProxy localiza un token proxy por id o nombre. Si el
// nombre lo comparten varios tokens, es error: hay que usar el id.
func (c *Cliente) BuscarTokenProxy(ctx context.Context, idONombre string) (TokenProxy, error) {
	tokens, err := c.ListarTokensProxy(ctx)
	if err != nil {
		return TokenProxy{}, err
	}
	var porNombre []TokenProxy
	for _, token := range tokens {
		if token.ID == idONombre {
			return token, nil
		}
		if token.Nombre == idONombre && idONombre != "" {
			porNombre = append(porNombre, token)
		}
	}
	switch len(porNombre) {
	case 1:
		return porNombre[0], nil
	case 0:
		return TokenProxy{}, fmt.Errorf("no hay ningun token proxy con id o nombre %q", idONombre)
	default:
		return TokenProxy{}, fmt.Errorf("hay %d tokens proxy llamados %q: usa el id", len(porNombre), idONombre)
	}
}

// EliminarTokenProxy revoca un token proxy por id o nombre y
// devuelve el que se elimino. Lo que lo estuviera usando deja de
// autenticarse al momento.
func (c *Cliente) EliminarTokenProxy(ctx context.Context, idONombre string) (TokenProxy, error) {
	token, err := c.BuscarTokenProxy(ctx, idONombre)
	if err != nil {
		return TokenProxy{}, err
	}
	if _, err := c.Stub.WebhookTokenDelete(ctx, pb.TokenDeleteRequest_builder{
		TokenId: token.ID,
	}.Build()); err != nil {
		return TokenProxy{}, fmt.Errorf("no se pudo eliminar el token proxy %q: %w", token.ID, err)
	}
	return token, nil
}
