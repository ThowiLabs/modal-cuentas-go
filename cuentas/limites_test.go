package cuentas

import (
	"os"
	"path/filepath"
	"testing"
)

const tomlPrueba = `[presupuesto]
mensual = 30.0

[limites]
por_defecto = 29.0
cuenta-a = 10.0
cuenta-b = 20.0

[cuenta-a]
token_id = "id-falso"
token_secret = "secreto-falso"

[cuenta-b]
token_id = "id-falso"
token_secret = "secreto-falso"

[cuenta-c]
token_id = "id-falso"
token_secret = "secreto-falso"
`

func escribirTomlPrueba(t *testing.T) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "cuentas.toml")
	if err := os.WriteFile(ruta, []byte(tomlPrueba), 0600); err != nil {
		t.Fatalf("no se pudo escribir el toml de prueba: %v", err)
	}
	return ruta
}

// El limite global modifica los limites propios al valor global: no
// los borra, quedan en el archivo con ese valor.
func TestEstablecerLimiteTodasModificaLosPropios(t *testing.T) {
	ruta := escribirTomlPrueba(t)
	if err := EstablecerLimiteTodas(ruta, 25.0); err != nil {
		t.Fatalf("EstablecerLimiteTodas devolvio error: %v", err)
	}
	limites, err := LeerLimites(ruta)
	if err != nil {
		t.Fatalf("LeerLimites devolvio error: %v", err)
	}
	if limites.PorDefecto != 25.0 {
		t.Errorf("por_defecto = %.2f, se esperaba 25.00", limites.PorDefecto)
	}
	for _, nombre := range []string{"cuenta-a", "cuenta-b"} {
		if limites.Para(nombre) != 25.0 {
			t.Errorf("Para(%q) = %.2f, se esperaba 25.00", nombre, limites.Para(nombre))
		}
		if monto, ok := limites.PorCuenta[nombre]; !ok || monto != 25.0 {
			t.Errorf("el limite propio de %q no quedo en 25.00 (existe=%v, valor=%.2f)", nombre, ok, monto)
		}
	}
	if limites.Para("cuenta-c") != 25.0 {
		t.Errorf("Para(cuenta-c) = %.2f, se esperaba 25.00 (usa el global)", limites.Para("cuenta-c"))
	}
}

func TestOrigenGlobalOEspecifico(t *testing.T) {
	ruta := escribirTomlPrueba(t)
	limites, err := LeerLimites(ruta)
	if err != nil {
		t.Fatalf("LeerLimites devolvio error: %v", err)
	}
	if limites.Origen("cuenta-a") != "especifico" {
		t.Errorf("Origen(cuenta-a) = %q, se esperaba especifico", limites.Origen("cuenta-a"))
	}
	if limites.Origen("cuenta-c") != "global" {
		t.Errorf("Origen(cuenta-c) = %q, se esperaba global", limites.Origen("cuenta-c"))
	}
	// Despues del global, las cuentas con propio siguen siendo
	// especificas (su valor es el global, pero el origen no cambia).
	if err := EstablecerLimiteTodas(ruta, 25.0); err != nil {
		t.Fatalf("EstablecerLimiteTodas devolvio error: %v", err)
	}
	limites, err = LeerLimites(ruta)
	if err != nil {
		t.Fatalf("LeerLimites devolvio error: %v", err)
	}
	if limites.Origen("cuenta-a") != "especifico" {
		t.Errorf("Origen(cuenta-a) tras el global = %q, se esperaba especifico", limites.Origen("cuenta-a"))
	}
	if limites.Origen("cuenta-c") != "global" {
		t.Errorf("Origen(cuenta-c) tras el global = %q, se esperaba global", limites.Origen("cuenta-c"))
	}
}

// Un limite especifico despues del global solo cambia esa cuenta.
func TestEstablecerLimiteSoloTocaEsaCuenta(t *testing.T) {
	ruta := escribirTomlPrueba(t)
	if err := EstablecerLimiteTodas(ruta, 25.0); err != nil {
		t.Fatalf("EstablecerLimiteTodas devolvio error: %v", err)
	}
	if err := EstablecerLimite(ruta, "cuenta-a", 15.0); err != nil {
		t.Fatalf("EstablecerLimite devolvio error: %v", err)
	}
	limites, err := LeerLimites(ruta)
	if err != nil {
		t.Fatalf("LeerLimites devolvio error: %v", err)
	}
	if limites.Para("cuenta-a") != 15.0 {
		t.Errorf("Para(cuenta-a) = %.2f, se esperaba 15.00", limites.Para("cuenta-a"))
	}
	if limites.Para("cuenta-b") != 25.0 {
		t.Errorf("Para(cuenta-b) = %.2f, se esperaba 25.00", limites.Para("cuenta-b"))
	}
	if limites.Para("cuenta-c") != 25.0 {
		t.Errorf("Para(cuenta-c) = %.2f, se esperaba 25.00", limites.Para("cuenta-c"))
	}
}
