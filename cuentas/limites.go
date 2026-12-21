// Limites de gasto por cuenta: tope configurable de gasto, guardado en
// la tabla [limites] del archivo de cuentas:
//
//	[limites]
//	por_defecto = 29.0
//	cuenta-ejemplo = 10.0
//
// Cada cuenta usa su limite propio si lo tiene, o por_defecto si no.
// El limite por defecto es $29, el mismo tope usable que usa
// modal-cuentas (Python). Un limite propio es "especifico" y
// por_defecto es el limite "global": el listado distingue ambos.
// El limite global tambien se puede imponer a todas las cuentas a
// la vez (EstablecerLimiteTodas): pone por_defecto y fija cada
// limite propio que exista al mismo monto, para que ninguna cuenta
// conserve un tope distinto. Solo toca ese archivo local; nunca
// toca tokens (los deja tal cual estan).
package cuentas

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// LimitePorDefecto es el tope de gasto por cuenta cuando no hay uno
// propio configurado.
const LimitePorDefecto = 29.0

// Limites son los topes de gasto por cuenta leidos del archivo de
// cuentas: un valor por defecto y, opcionalmente, uno por cuenta.
type Limites struct {
	PorDefecto float64
	PorCuenta  map[string]float64
}

// LeerLimites lee [limites] del archivo de cuentas. Si no hay tabla,
// devuelve el limite por defecto ($29) sin error. Si hay tabla pero
// sin por_defecto, el defecto sigue siendo $29.
func LeerLimites(ruta string) (Limites, error) {
	salida := Limites{PorDefecto: LimitePorDefecto, PorCuenta: map[string]float64{}}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return salida, fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	var crudo map[string]any
	if err := toml.Unmarshal(datos, &crudo); err != nil {
		return salida, fmt.Errorf("el archivo %s no es TOML valido: %w", ruta, err)
	}
	tabla, ok := crudo["limites"].(map[string]any)
	if !ok {
		return salida, nil
	}
	for clave, valor := range tabla {
		monto, ok := valor.(float64)
		if !ok || monto <= 0 {
			continue
		}
		if clave == "por_defecto" {
			salida.PorDefecto = monto
		} else {
			salida.PorCuenta[clave] = monto
		}
	}
	return salida, nil
}

// Para devuelve el limite de gasto de una cuenta: su limite propio si
// lo tiene, o el limite por defecto.
func (l Limites) Para(nombre string) float64 {
	if monto, ok := l.PorCuenta[nombre]; ok && monto > 0 {
		return monto
	}
	if l.PorDefecto > 0 {
		return l.PorDefecto
	}
	// Limites{} sin configurar: el limite por defecto, para que
	// quien usa la libreria no tenga que construirlo a mano.
	return LimitePorDefecto
}

// Origen dice de donde sale el limite efectivo de una cuenta:
// "especifico" si tiene limite propio en [limites], "global" si
// usa por_defecto. Un limite propio que vale lo mismo que el global
// sigue siendo especifico: el origen es donde esta guardado, no el
// valor.
func (l Limites) Origen(nombre string) string {
	if _, ok := l.PorCuenta[nombre]; ok {
		return "especifico"
	}
	return "global"
}

// EstablecerLimite fija el limite de gasto de una cuenta en la tabla
// [limites] del archivo de cuentas. El monto tiene que ser mayor que
// cero. No toca ninguna otra tabla (ni los tokens).
func EstablecerLimite(ruta, nombre string, monto float64) error {
	if monto <= 0 {
		return fmt.Errorf("el limite tiene que ser mayor que cero (se pidio $%.2f)", monto)
	}
	return guardarLimites(ruta, func(tabla map[string]any) {
		tabla[nombre] = monto
	})
}

// EstablecerLimiteTodas fija el mismo limite para todas las cuentas:
// pone por_defecto y fija cada limite propio que exista al mismo
// monto, para que ninguna cuenta conserve un tope distinto. Los
// limites propios no se borran: quedan en el archivo con el valor
// global.
func EstablecerLimiteTodas(ruta string, monto float64) error {
	if monto <= 0 {
		return fmt.Errorf("el limite tiene que ser mayor que cero (se pidio $%.2f)", monto)
	}
	return guardarLimites(ruta, func(tabla map[string]any) {
		for clave := range tabla {
			if clave != "por_defecto" {
				tabla[clave] = monto
			}
		}
		tabla["por_defecto"] = monto
	})
}

// guardarLimites aplica cambiar a la tabla [limites] del archivo y lo
// reescribe (permiso 0600). Crea la tabla si no existe.
func guardarLimites(ruta string, cambiar func(tabla map[string]any)) error {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	var crudo map[string]any
	if err := toml.Unmarshal(datos, &crudo); err != nil {
		return fmt.Errorf("el archivo %s no es TOML valido: %w", ruta, err)
	}
	tabla, ok := crudo["limites"].(map[string]any)
	if !ok {
		tabla = map[string]any{}
		crudo["limites"] = tabla
	}
	cambiar(tabla)
	salida, err := toml.Marshal(crudo)
	if err != nil {
		return fmt.Errorf("no se pudo generar %s: %w", ruta, err)
	}
	if err := os.WriteFile(ruta, salida, 0600); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return nil
}
