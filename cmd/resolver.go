// Resolver de cuenta compartido por todos los comandos que aceptan
// --cuenta. La logica pura vive en la libreria (cuentas.ResolverUnica
// y cuentas.Filtrar); aqui solo quedan el selector interactivo y la
// consulta de usables contra la API.
package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/costos"
	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"golang.org/x/term"
)

// opcionesCuenta es lo que el usuario pidio para elegir cuenta en un
// comando: --cuenta y/o --auto.
type opcionesCuenta struct {
	cuenta string
	auto   bool
}

// hayTerminal dice si stdin es una terminal (y por tanto se puede
// preguntar al usuario).
func hayTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

// modoAutoActivo lee [modo] del archivo de cuentas. Si no se puede
// leer, el modo es manual (false).
func modoAutoActivo(ruta string) bool {
	modo, err := cuentas.LeerModo(ruta)
	if err != nil {
		return false
	}
	return modo.Auto
}

// usablesCuentas consulta el usable (limite - gastado) de cada perfil.
// Las cuentas con error se omiten del mapa.
func usablesCuentas(lista []cuentas.Perfil, limites cuentas.Limites) map[string]float64 {
	usables := map[string]float64{}
	for _, r := range resumenes(lista) {
		if r.Error != nil {
			continue
		}
		usables[r.Perfil.Nombre] = costos.UsableConLimite(r.Valor.Gastado, limites.Para(r.Perfil.Nombre))
	}
	return usables
}

// resolverCuentaUnica elige UN perfil con la precedencia de la
// libreria; si no hay forma de decidir y hay terminal, pregunta con
// el selector de flechas.
func resolverCuentaUnica(lista []cuentas.Perfil, ruta string, limites cuentas.Limites, o opcionesCuenta, costo float64) (cuentas.Perfil, error) {
	opciones := cuentas.OpcionesResolver{
		Cuenta:   o.cuenta,
		Auto:     o.auto,
		ModoAuto: modoAutoActivo(ruta),
		Costo:    costo,
	}
	if o.auto || opciones.ModoAuto {
		opciones.Usables = usablesCuentas(lista, limites)
	}
	perfil, err := cuentas.ResolverUnica(lista, opciones)
	if errors.Is(err, cuentas.ErrSinCuentaElegida) && hayTerminal() {
		return seleccionarCuenta(lista, usablesCuentas(lista, limites))
	}
	if errors.Is(err, cuentas.ErrSinCuentaElegida) {
		return cuentas.Perfil{}, fmt.Errorf("no hay cuenta activa ni modo auto; indica una con --cuenta, elige una con cuentas usar <nombre> o activa el modo auto con cuentas modo auto")
	}
	return perfil, err
}

// filtrarCuentas estrecha la lista para comandos que por defecto miran
// todas las cuentas (cuentas.Filtrar de la libreria).
func filtrarCuentas(lista []cuentas.Perfil, ruta string, limites cuentas.Limites, o opcionesCuenta, costo float64) ([]cuentas.Perfil, error) {
	opciones := cuentas.OpcionesResolver{
		Cuenta: o.cuenta,
		Auto:   o.auto,
		Costo:  costo,
	}
	if o.auto {
		opciones.Usables = usablesCuentas(lista, limites)
	}
	return cuentas.Filtrar(lista, opciones)
}
