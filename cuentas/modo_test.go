package cuentas

import (
	"os"
	"path/filepath"
	"testing"
)

func escribirTomlModo(t *testing.T, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "cuentas.toml")
	if err := os.WriteFile(ruta, []byte(contenido), 0600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestLeerModoSinTabla(t *testing.T) {
	ruta := escribirTomlModo(t, "[cuenta]\ntoken_id = \"ak-1\"\ntoken_secret = \"as-1\"\n")
	modo, err := LeerModo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if modo.Auto {
		t.Errorf("sin tabla [modo], Auto deberia ser false")
	}
}

func TestEstablecerModoIdaYVuelta(t *testing.T) {
	ruta := escribirTomlModo(t, "[cuenta]\ntoken_id = \"ak-1\"\ntoken_secret = \"as-1\"\n")
	if err := EstablecerModo(ruta, true); err != nil {
		t.Fatal(err)
	}
	modo, err := LeerModo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !modo.Auto {
		t.Errorf("tras EstablecerModo(true), Auto deberia ser true")
	}
	// La cuenta sigue intacta.
	perfiles, _, err := Cargar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(perfiles) != 1 || perfiles[0].Nombre != "cuenta" {
		t.Errorf("EstablecerModo toco los perfiles: %v", perfiles)
	}
	if err := EstablecerModo(ruta, false); err != nil {
		t.Fatal(err)
	}
	modo, err = LeerModo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if modo.Auto {
		t.Errorf("tras EstablecerModo(false), Auto deberia ser false")
	}
}

func TestEstablecerModoCreaTabla(t *testing.T) {
	ruta := escribirTomlModo(t, "")
	if err := EstablecerModo(ruta, true); err != nil {
		t.Fatal(err)
	}
	modo, err := LeerModo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !modo.Auto {
		t.Errorf("Auto deberia ser true tras crearse la tabla")
	}
}
