package modalapi

import (
	"context"
	"fmt"
	"sort"
	"time"

	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
)

// Secreto es un Modal Secret del workspace: nombre, id y los nombres
// de sus claves. Los valores nunca salen de la API de Modal.
type Secreto struct {
	Nombre    string
	ID        string
	Claves    []string
	Creado    time.Time
	UltimoUso time.Time // cero si nunca se ha usado
}

// CrearSecreto crea un secreto con los valores dados, como
// `modal secret create`. Sin sobrescribir, falla si ya existe uno
// con ese nombre; con sobrescribir, reemplaza sus valores.
func (c *Cliente) CrearSecreto(ctx context.Context, nombre string, valores map[string]string, sobrescribir bool) (Secreto, error) {
	if nombre == "" {
		return Secreto{}, fmt.Errorf("el secreto necesita un nombre")
	}
	if len(valores) == 0 {
		return Secreto{}, fmt.Errorf("el secreto %q no tiene valores: pasa un .env o pares CLAVE=VALOR", nombre)
	}
	tipo := pb.ObjectCreationType_OBJECT_CREATION_TYPE_CREATE_FAIL_IF_EXISTS
	if sobrescribir {
		tipo = pb.ObjectCreationType_OBJECT_CREATION_TYPE_CREATE_OVERWRITE_IF_EXISTS
	}
	resp, err := c.Stub.SecretGetOrCreate(ctx, pb.SecretGetOrCreateRequest_builder{
		DeploymentName:     nombre,
		EnvironmentName:    c.Entorno,
		ObjectCreationType: tipo,
		EnvDict:            valores,
	}.Build())
	if err != nil {
		if !sobrescribir {
			return Secreto{}, fmt.Errorf("no se pudo crear el secreto %q (si ya existe, usa sobrescribir): %w", nombre, err)
		}
		return Secreto{}, fmt.Errorf("no se pudo crear el secreto %q: %w", nombre, err)
	}
	claves := make([]string, 0, len(valores))
	for clave := range valores {
		claves = append(claves, clave)
	}
	sort.Strings(claves)
	return Secreto{Nombre: nombre, ID: resp.GetSecretId(), Claves: claves}, nil
}

// ListarSecretos devuelve los secretos del entorno por defecto,
// ordenados por nombre.
func (c *Cliente) ListarSecretos(ctx context.Context) ([]Secreto, error) {
	resp, err := c.Stub.SecretList(ctx, pb.SecretListRequest_builder{
		EnvironmentName: c.Entorno,
	}.Build())
	if err != nil {
		return nil, fmt.Errorf("no se pudieron listar los secretos: %w", err)
	}
	var salida []Secreto
	for _, item := range resp.GetItems() {
		secreto := Secreto{
			Nombre: item.GetLabel(),
			ID:     item.GetSecretId(),
			Claves: item.GetMetadata().GetKeys(),
		}
		if secreto.Nombre == "" {
			secreto.Nombre = item.GetMetadata().GetName()
		}
		if item.GetCreatedAt() > 0 {
			secreto.Creado = time.Unix(int64(item.GetCreatedAt()), 0).UTC()
		}
		if item.GetLastUsedAt() > 0 {
			secreto.UltimoUso = time.Unix(int64(item.GetLastUsedAt()), 0).UTC()
		}
		salida = append(salida, secreto)
	}
	sort.Slice(salida, func(i, j int) bool { return salida[i].Nombre < salida[j].Nombre })
	return salida, nil
}

// BuscarSecreto localiza un secreto por nombre o id.
func (c *Cliente) BuscarSecreto(ctx context.Context, nombreOID string) (Secreto, error) {
	secretos, err := c.ListarSecretos(ctx)
	if err != nil {
		return Secreto{}, err
	}
	for _, secreto := range secretos {
		if secreto.Nombre == nombreOID || secreto.ID == nombreOID {
			return secreto, nil
		}
	}
	return Secreto{}, fmt.Errorf("no hay ningun secreto con nombre o id %q", nombreOID)
}

// EliminarSecreto borra un secreto por nombre o id y devuelve el que
// se elimino.
func (c *Cliente) EliminarSecreto(ctx context.Context, nombreOID string) (Secreto, error) {
	secreto, err := c.BuscarSecreto(ctx, nombreOID)
	if err != nil {
		return Secreto{}, err
	}
	if _, err := c.Stub.SecretDelete(ctx, pb.SecretDeleteRequest_builder{
		SecretId: secreto.ID,
	}.Build()); err != nil {
		return Secreto{}, fmt.Errorf("no se pudo eliminar el secreto %q: %w", secreto.Nombre, err)
	}
	return secreto, nil
}

// ActualizarSecreto pone o cambia claves de un secreto existente y
// borra las claves indicadas en borrar. Las demas claves quedan como
// estan.
func (c *Cliente) ActualizarSecreto(ctx context.Context, nombreOID string, valores map[string]string, borrar []string) (Secreto, error) {
	if len(valores) == 0 && len(borrar) == 0 {
		return Secreto{}, fmt.Errorf("nada que actualizar: pasa pares CLAVE=VALOR o claves a borrar")
	}
	secreto, err := c.BuscarSecreto(ctx, nombreOID)
	if err != nil {
		return Secreto{}, err
	}
	var cambios []*pb.SecretUpdateRequest_Update
	claves := make([]string, 0, len(valores))
	for clave := range valores {
		claves = append(claves, clave)
	}
	sort.Strings(claves)
	for _, clave := range claves {
		valor := valores[clave]
		cambios = append(cambios, pb.SecretUpdateRequest_Update_builder{
			Key:   clave,
			Value: &valor,
		}.Build())
	}
	for _, clave := range borrar {
		cambios = append(cambios, pb.SecretUpdateRequest_Update_builder{
			Key: clave,
		}.Build())
	}
	if _, err := c.Stub.SecretUpdate(ctx, pb.SecretUpdateRequest_builder{
		SecretId: secreto.ID,
		Updates:  cambios,
	}.Build()); err != nil {
		return Secreto{}, fmt.Errorf("no se pudo actualizar el secreto %q: %w", secreto.Nombre, err)
	}
	return c.BuscarSecreto(ctx, secreto.ID)
}
