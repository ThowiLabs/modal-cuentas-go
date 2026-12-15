// Funciones avanzadas de cuentas: cambiar la cuenta activa y leer los
// limites de alarma del archivo de cuentas.
package cuentas

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// EstablecerActiva marca `nombre` como la cuenta activa en el archivo de
// cuentas `ruta` y quita la marca a las demas. Solo toca ese archivo
// local; nunca toca tokens (los deja tal cual estan).
func EstablecerActiva(ruta, nombre string) error {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	var crudo map[string]any
	if err := toml.Unmarshal(datos, &crudo); err != nil {
		return fmt.Errorf("el archivo %s no es TOML valido: %w", ruta, err)
	}
	encontrada := false
	for clave, valor := range crudo {
		tabla, ok := valor.(map[string]any)
		if !ok {
			continue
		}
		if _, tieneToken := tabla["token_id"]; !tieneToken {
			continue
		}
		if clave == nombre {
			tabla["active"] = true
			encontrada = true
		} else {
			delete(tabla, "active")
		}
	}
	if !encontrada {
		return fmt.Errorf("la cuenta %q no existe en %s", nombre, ruta)
	}
	salida, err := toml.Marshal(crudo)
	if err != nil {
		return fmt.Errorf("no se pudo generar %s: %w", ruta, err)
	}
	if err := os.WriteFile(ruta, salida, 0600); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return nil
}

// Alarmas son los limites de alarma de credito en dolares, leidos de la
// tabla [alarmas] del archivo de cuentas:
//
//	[alarmas]
//	minima_cuenta = 5.0
//	minima_total = 20.0
//
// Cero significa "sin alarma configurada" para ese limite.
type Alarmas struct {
	MinimaCuenta float64
	MinimaTotal  float64
}

// LeerAlarmas lee [alarmas] del archivo de cuentas. Si no hay tabla,
// devuelve ceros sin error.
func LeerAlarmas(ruta string) (Alarmas, error) {
	var salida Alarmas
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return salida, fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	var crudo map[string]any
	if err := toml.Unmarshal(datos, &crudo); err != nil {
		return salida, fmt.Errorf("el archivo %s no es TOML valido: %w", ruta, err)
	}
	tabla, ok := crudo["alarmas"].(map[string]any)
	if !ok {
		return salida, nil
	}
	if v, ok := tabla["minima_cuenta"].(float64); ok {
		salida.MinimaCuenta = v
	}
	if v, ok := tabla["minima_total"].(float64); ok {
		salida.MinimaTotal = v
	}
	return salida, nil
}
