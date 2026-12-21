package cuentas

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Resolver de cuenta como libreria: la misma precedencia que usa el
// CLI, sin terminal ni archivos. Quien llama aporta los perfiles
// (de donde sea: toml, base de datos, memoria), si el modo auto
// persistente esta activo y, para el auto, el credito usable de
// cada cuenta (modalapi.UsablesDeCuentas los consulta).
//
// Precedencia para elegir UNA cuenta (ResolverUnica):
//  1. Cuenta explicita.
//  2. Auto de una sola vez, o modo auto persistente.
//  3. Cuenta activa (Perfil.Activo).
//  4. Si hay una sola cuenta, esa.
//  5. ErrSinCuentaElegida (el CLI ofrece ahi su selector; un panel
//     puede pedir la cuenta en su interfaz).
//
// El auto elige la cuenta con menos credito usable que alcance para
// el costo; desempate: la activa, luego el nombre.

// ErrSinCuentaElegida: no hay cuenta explicita, ni auto, ni activa,
// y hay varias cuentas.
var ErrSinCuentaElegida = errors.New("no hay cuenta activa ni modo auto; indica una cuenta o activa el modo auto")

// OpcionesResolver es lo que se pide al resolver una cuenta.
type OpcionesResolver struct {
	Cuenta   string             // cuenta explicita ("" = ninguna)
	Auto     bool               // auto de una sola vez
	ModoAuto bool               // modo auto persistente configurado
	Costo    float64            // coste estimado; el auto exige usable >= Costo (0 = cualquiera > 0)
	Usables  map[string]float64 // usable por cuenta, para el auto
}

// Activa devuelve el perfil marcado activo, si lo hay.
func Activa(perfiles []Perfil) (Perfil, bool) {
	for _, p := range perfiles {
		if p.Activo {
			return p, true
		}
	}
	return Perfil{}, false
}

// ElegirAuto elige el nombre de la cuenta con menor usable que cumpla
// el minimo. minimo <= 0 significa "cualquier usable mayor que cero".
// Desempate: la activa, luego el nombre.
func ElegirAuto(usables map[string]float64, activa string, minimo float64) (string, float64, bool) {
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

// ResumenUsables formatea las cuentas con usable suficiente,
// ordenadas de menor a mayor: "nombre $X.XX, nombre $Y.YY".
func ResumenUsables(usables map[string]float64, minimo float64) string {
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
		partes = append(partes, fmt.Sprintf("%s $%.2f", p.nombre, p.usable))
	}
	return strings.Join(partes, ", ")
}

// ResolverUnica elige UN perfil con la precedencia documentada.
func ResolverUnica(perfiles []Perfil, o OpcionesResolver) (Perfil, error) {
	if o.Cuenta != "" && o.Auto {
		return Perfil{}, fmt.Errorf("usa una cuenta explicita o el modo auto, no los dos")
	}
	if o.Cuenta != "" {
		return Buscar(perfiles, o.Cuenta)
	}
	if o.Auto || o.ModoAuto {
		activa, _ := Activa(perfiles)
		nombre, _, ok := ElegirAuto(o.Usables, activa.Nombre, o.Costo)
		if !ok {
			if len(o.Usables) == 0 {
				return Perfil{}, fmt.Errorf("el modo auto no pudo consultar el credito de ninguna cuenta")
			}
			detalle := ResumenUsables(o.Usables, 0)
			if o.Costo > 0 {
				return Perfil{}, fmt.Errorf("ninguna cuenta tiene credito usable suficiente para $%.2f; usables: %s", o.Costo, detalle)
			}
			return Perfil{}, fmt.Errorf("ninguna cuenta tiene credito usable; usables: %s", detalle)
		}
		return Buscar(perfiles, nombre)
	}
	if activa, ok := Activa(perfiles); ok {
		return activa, nil
	}
	if len(perfiles) == 1 {
		return perfiles[0], nil
	}
	return Perfil{}, ErrSinCuentaElegida
}

// Filtrar estrecha la lista para operaciones que por defecto miran
// todas las cuentas: cuenta explicita deja solo esa; auto de una vez
// deja solo la auto-elegida; sin nada, todas. El modo auto
// persistente no estrecha listados (listar no gasta).
func Filtrar(perfiles []Perfil, o OpcionesResolver) ([]Perfil, error) {
	if o.Cuenta != "" && o.Auto {
		return nil, fmt.Errorf("usa una cuenta explicita o el modo auto, no los dos")
	}
	if o.Cuenta != "" {
		p, err := Buscar(perfiles, o.Cuenta)
		if err != nil {
			return nil, err
		}
		return []Perfil{p}, nil
	}
	if o.Auto {
		o.ModoAuto = false
		p, err := ResolverUnica(perfiles, o)
		if err != nil {
			return nil, err
		}
		return []Perfil{p}, nil
	}
	return perfiles, nil
}

// AlarmaDisparada es una alarma de credito que se cumplio.
type AlarmaDisparada struct {
	Cuenta string  // "" = alarma del total
	Usable float64 // usable que disparo la alarma
	Umbral float64
}

// EvaluarAlarmas comprueba las alarmas contra los usables por
// cuenta: MinimaCuenta avisa por cada cuenta por debajo (solo
// cuentas presentes en usables), MinimaTotal por la suma. Umbral
// <= 0 desactiva esa alarma.
func EvaluarAlarmas(alarmas Alarmas, usables map[string]float64) []AlarmaDisparada {
	var disparadas []AlarmaDisparada
	if alarmas.MinimaCuenta > 0 {
		nombres := make([]string, 0, len(usables))
		for nombre := range usables {
			nombres = append(nombres, nombre)
		}
		sort.Strings(nombres)
		for _, nombre := range nombres {
			if usables[nombre] < alarmas.MinimaCuenta {
				disparadas = append(disparadas, AlarmaDisparada{Cuenta: nombre, Usable: usables[nombre], Umbral: alarmas.MinimaCuenta})
			}
		}
	}
	if alarmas.MinimaTotal > 0 {
		total := 0.0
		for _, usable := range usables {
			total += usable
		}
		if total < alarmas.MinimaTotal {
			disparadas = append(disparadas, AlarmaDisparada{Usable: total, Umbral: alarmas.MinimaTotal})
		}
	}
	return disparadas
}
