// Resolver de cuenta compartido por todos los comandos que aceptan
// --cuenta.
//
// Precedencia para elegir UNA cuenta (resolverCuentaUnica):
//  1. --cuenta explicito.
//  2. --auto de una sola vez.
//  3. [modo] auto = true persistente en el archivo de cuentas.
//  4. Cuenta activa del toml.
//  5. Si hay una sola cuenta, esa.
//  6. Selector interactivo, si stdin es una terminal.
//  7. Error claro.
//
// El modo auto elige la cuenta con menos credito usable que alcance
// para el costo de la operacion (para seguir gastandola); desempate:
// la activa, luego el nombre. Usable = limite - gastado, nunca
// negativo (costos.UsableConLimite).
//
// Los comandos que por defecto miran TODAS las cuentas (credito,
// apps listar/buscar, volumenes) usan filtrarCuentas: --cuenta o
// --auto (una vez) estrechan a una; sin nada, siguen siendo todas.
// El modo persistente no estrecha esos listados: auto es decidir
// donde gastar, y listar no gasta.
package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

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

// activaNombre devuelve el nombre de la cuenta activa, o "".
func activaNombre(lista []cuentas.Perfil) string {
	for _, p := range lista {
		if p.Activo {
			return p.Nombre
		}
	}
	return ""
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

// elegirAuto elige el nombre de la cuenta con menor usable que cumpla
// el minimo. minimo <= 0 significa "cualquier usable mayor que cero".
// Desempate: la activa, luego el nombre. Devuelve ok=false si ninguna
// cumple.
func elegirAuto(usables map[string]float64, activa string, minimo float64) (string, float64, bool) {
	mejor := ""
	var mejorUsable float64
	primero := true
	for nombre, usable := range usables {
		if usable <= 0 {
			continue
		}
		if minimo > 0 && usable < minimo {
			continue
		}
		if primero || usable < mejorUsable ||
			(usable == mejorUsable && nombre == activa && mejor != activa) ||
			(usable == mejorUsable && mejor != activa && nombre != activa && nombre < mejor) {
			mejor, mejorUsable, primero = nombre, usable, false
		}
	}
	return mejor, mejorUsable, !primero
}

// sugerirCuentas formatea las cuentas con usable suficiente, ordenadas
// de menor a mayor usable: "nombre $X.XX, nombre $Y.YY". Devuelve ""
// si ninguna cumple.
func sugerirCuentas(usables map[string]float64, minimo float64) string {
	type par struct {
		nombre string
		usable float64
	}
	var pares []par
	for nombre, usable := range usables {
		if usable <= 0 {
			continue
		}
		if minimo > 0 && usable < minimo {
			continue
		}
		pares = append(pares, par{nombre, usable})
	}
	sort.Slice(pares, func(i, j int) bool {
		if pares[i].usable != pares[j].usable {
			return pares[i].usable < pares[j].usable
		}
		return pares[i].nombre < pares[j].nombre
	})
	partes := make([]string, 0, len(pares))
	for _, p := range pares {
		partes = append(partes, fmt.Sprintf("%s %s", p.nombre, dinero(p.usable)))
	}
	return strings.Join(partes, ", ")
}

// resolverCuentaUnica elige UN perfil con la precedencia documentada
// arriba. costo es el coste estimado de la operacion (0 si no hay);
// el auto solo considera cuentas con usable >= costo.
func resolverCuentaUnica(lista []cuentas.Perfil, ruta string, limites cuentas.Limites, o opcionesCuenta, costo float64) (cuentas.Perfil, error) {
	if o.cuenta != "" && o.auto {
		return cuentas.Perfil{}, fmt.Errorf("usa --cuenta o --auto, no los dos")
	}
	if o.cuenta != "" {
		return cuentas.Buscar(lista, o.cuenta)
	}
	if o.auto || modoAutoActivo(ruta) {
		usables := usablesCuentas(lista, limites)
		nombre, _, ok := elegirAuto(usables, activaNombre(lista), costo)
		if !ok {
			if len(usables) == 0 {
				return cuentas.Perfil{}, fmt.Errorf("el modo auto no pudo consultar el credito de ninguna cuenta")
			}
			detalle := sugerirCuentas(usables, 0)
			if costo > 0 {
				return cuentas.Perfil{}, fmt.Errorf("ninguna cuenta tiene credito usable suficiente para %s; usables: %s", dinero(costo), detalle)
			}
			return cuentas.Perfil{}, fmt.Errorf("ninguna cuenta tiene credito usable; usables: %s", detalle)
		}
		return cuentas.Buscar(lista, nombre)
	}
	for _, p := range lista {
		if p.Activo {
			return p, nil
		}
	}
	if len(lista) == 1 {
		return lista[0], nil
	}
	if hayTerminal() {
		usables := usablesCuentas(lista, limites)
		return seleccionarCuenta(lista, usables)
	}
	return cuentas.Perfil{}, fmt.Errorf("no hay cuenta activa ni modo auto; indica una con --cuenta, elige una con cuentas usar <nombre> o activa el modo auto con cuentas modo auto")
}

// filtrarCuentas estrecha la lista para comandos que por defecto miran
// todas las cuentas: --cuenta deja solo esa; --auto (una vez) deja
// solo la auto-elegida; sin nada, todas. El modo persistente no
// estrecha estos listados.
func filtrarCuentas(lista []cuentas.Perfil, ruta string, limites cuentas.Limites, o opcionesCuenta, costo float64) ([]cuentas.Perfil, error) {
	if o.cuenta != "" && o.auto {
		return nil, fmt.Errorf("usa --cuenta o --auto, no los dos")
	}
	if o.cuenta != "" {
		p, err := cuentas.Buscar(lista, o.cuenta)
		if err != nil {
			return nil, err
		}
		return []cuentas.Perfil{p}, nil
	}
	if o.auto {
		usables := usablesCuentas(lista, limites)
		nombre, _, ok := elegirAuto(usables, activaNombre(lista), costo)
		if !ok {
			if len(usables) == 0 {
				return nil, fmt.Errorf("el modo auto no pudo consultar el credito de ninguna cuenta")
			}
			return nil, fmt.Errorf("ninguna cuenta tiene credito usable; usables: %s", sugerirCuentas(usables, 0))
		}
		p, err := cuentas.Buscar(lista, nombre)
		if err != nil {
			return nil, err
		}
		return []cuentas.Perfil{p}, nil
	}
	return lista, nil
}
