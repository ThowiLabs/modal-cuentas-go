// Modo automatico de eleccion de cuenta: cuando esta activo, los
// comandos que necesitan una cuenta y no reciben --cuenta eligen solos
// la cuenta con menos credito usable que alcance para lo que se va a
// hacer. Se guarda en la tabla [modo] del archivo de cuentas:
//
//	[modo]
//	auto = true
//
// Sigue el mismo patron que [presupuesto], [limites] y [alarmas]: la
// tabla es opcional y si no existe el modo es manual (auto = false).
// Solo toca ese archivo local; nunca toca tokens.
package cuentas

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// Modo es el modo de eleccion de cuenta guardado en el archivo de
// cuentas. Auto true significa "el CLI decide solo".
type Modo struct {
	Auto bool
}

// LeerModo lee [modo] del archivo de cuentas. Si no hay tabla o no
// tiene auto, devuelve manual (Auto false) sin error.
func LeerModo(ruta string) (Modo, error) {
	salida := Modo{}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return salida, fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	var crudo map[string]any
	if err := toml.Unmarshal(datos, &crudo); err != nil {
		return salida, fmt.Errorf("el archivo %s no es TOML valido: %w", ruta, err)
	}
	tabla, ok := crudo["modo"].(map[string]any)
	if !ok {
		return salida, nil
	}
	if auto, ok := tabla["auto"].(bool); ok {
		salida.Auto = auto
	}
	return salida, nil
}

// EstablecerModo fija el modo automatico en la tabla [modo] del
// archivo de cuentas. Crea la tabla si no existe. No toca ninguna
// otra tabla (ni los tokens).
func EstablecerModo(ruta string, auto bool) error {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	var crudo map[string]any
	if err := toml.Unmarshal(datos, &crudo); err != nil {
		return fmt.Errorf("el archivo %s no es TOML valido: %w", ruta, err)
	}
	if crudo == nil {
		crudo = map[string]any{}
	}
	tabla, ok := crudo["modo"].(map[string]any)
	if !ok {
		tabla = map[string]any{}
		crudo["modo"] = tabla
	}
	tabla["auto"] = auto
	salida, err := toml.Marshal(crudo)
	if err != nil {
		return fmt.Errorf("no se pudo generar %s: %w", ruta, err)
	}
	if err := os.WriteFile(ruta, salida, 0600); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return nil
}
