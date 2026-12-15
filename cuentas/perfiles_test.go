package cuentas

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const tomlPerfiles = `# comentario que debe conservarse
[presupuesto]
mensual = 30.0

[limites]
por_defecto = 29.0
vieja = 10.0

[vieja]
token_id = "ak-vieja"
token_secret = "secreto-vieja"
active = true

[otra]
token_id = "ak-otra"
token_secret = "secreto-otra"
`

func escribirTomlPerfiles(t *testing.T, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "cuentas.toml")
	if err := os.WriteFile(ruta, []byte(contenido), 0600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestEliminar(t *testing.T) {
	ruta := escribirTomlPerfiles(t, tomlPerfiles)
	if err := Eliminar(ruta, "vieja"); err != nil {
		t.Fatalf("Eliminar: %v", err)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(datos)
	if strings.Contains(texto, "[vieja]") || strings.Contains(texto, "ak-vieja") {
		t.Errorf("el perfil eliminado sigue en el archivo:\n%s", texto)
	}
	if !strings.Contains(texto, "# comentario que debe conservarse") {
		t.Errorf("se perdio el comentario:\n%s", texto)
	}
	if !strings.Contains(texto, "[otra]") || !strings.Contains(texto, "ak-otra") {
		t.Errorf("se perdio el otro perfil:\n%s", texto)
	}
	// La copia .bak guarda el archivo original.
	respaldo, err := os.ReadFile(ruta + ".bak")
	if err != nil {
		t.Fatalf("no se creo la copia .bak: %v", err)
	}
	if string(respaldo) != tomlPerfiles {
		t.Errorf("la copia .bak no es el archivo original:\n%s", respaldo)
	}
}

func TestEliminarInexistente(t *testing.T) {
	ruta := escribirTomlPerfiles(t, tomlPerfiles)
	if err := Eliminar(ruta, "no-existe"); err == nil {
		t.Error("Eliminar de un perfil inexistente deberia dar error")
	}
	if _, err := os.Stat(ruta + ".bak"); err == nil {
		t.Error("no se deberia crear .bak si no se elimino nada")
	}
}

func TestRenombrar(t *testing.T) {
	ruta := escribirTomlPerfiles(t, tomlPerfiles)
	if err := Renombrar(ruta, "vieja", "nueva"); err != nil {
		t.Fatalf("Renombrar: %v", err)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(datos)
	if strings.Contains(texto, "[vieja]") {
		t.Errorf("la seccion vieja sigue:\n%s", texto)
	}
	if !strings.Contains(texto, "[nueva]") || !strings.Contains(texto, "ak-vieja") {
		t.Errorf("la seccion renombrada no esta:\n%s", texto)
	}
	if !strings.Contains(texto, "nueva = 10.0") || strings.Contains(texto, "vieja = 10.0") {
		t.Errorf("el limite propio no siguio al renombre:\n%s", texto)
	}
	if !strings.Contains(texto, "# comentario que debe conservarse") {
		t.Errorf("se perdio el comentario:\n%s", texto)
	}
	respaldo, err := os.ReadFile(ruta + ".bak")
	if err != nil {
		t.Fatalf("no se creo la copia .bak: %v", err)
	}
	if string(respaldo) != tomlPerfiles {
		t.Errorf("la copia .bak no es el archivo original")
	}
}

func TestRenombrarErrores(t *testing.T) {
	casos := []struct {
		viejo, nuevo string
	}{
		{"no-existe", "nueva"},    // viejo inexistente
		{"vieja", "otra"},         // nuevo ya existe
		{"vieja", "con espacios"}, // nombre nuevo no valido
		{"vieja", ""},             // nombre nuevo vacio
	}
	for _, c := range casos {
		ruta := escribirTomlPerfiles(t, tomlPerfiles)
		if err := Renombrar(ruta, c.viejo, c.nuevo); err == nil {
			t.Errorf("Renombrar(%q, %q) deberia dar error", c.viejo, c.nuevo)
		}
	}
}

func TestValidarNombrePerfil(t *testing.T) {
	for _, bueno := range []string{"cuenta-1", "mi_cuenta", "ABC123"} {
		if err := ValidarNombrePerfil(bueno); err != nil {
			t.Errorf("ValidarNombrePerfil(%q): %v", bueno, err)
		}
	}
	for _, malo := range []string{"", "con espacios", "con.puntos", "con/slash"} {
		if err := ValidarNombrePerfil(malo); err == nil {
			t.Errorf("ValidarNombrePerfil(%q) deberia dar error", malo)
		}
	}
}

func TestMascararToken(t *testing.T) {
	casos := map[string]string{
		"ak-1234567890abcdef":     "ak-...cdef",
		"ak-12345":                "***",
		"":                        "***",
		"  ak-1234567890abcdef  ": "ak-...cdef",
	}
	for entrada, esperado := range casos {
		if got := MascararToken(entrada); got != esperado {
			t.Errorf("MascararToken(%q) = %q, quiero %q", entrada, got, esperado)
		}
	}
}

func TestSincronizar(t *testing.T) {
	dir := t.TempDir()
	origen := filepath.Join(dir, "origen.toml")
	destino := filepath.Join(dir, "sub", "cuentas.toml")
	if err := os.WriteFile(origen, []byte(tomlPerfiles), 0600); err != nil {
		t.Fatal(err)
	}
	nombres, err := Sincronizar(origen, destino)
	if err != nil {
		t.Fatalf("Sincronizar: %v", err)
	}
	if len(nombres) != 2 || nombres[0] != "otra" || nombres[1] != "vieja" {
		t.Errorf("nombres = %v", nombres)
	}
	datos, err := os.ReadFile(destino)
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != tomlPerfiles {
		t.Errorf("el destino no es copia del origen")
	}
	// Mismo archivo: no copia, devuelve los perfiles.
	nombres, err = Sincronizar(origen, origen)
	if err != nil || len(nombres) != 2 {
		t.Errorf("mismo archivo: nombres = %v, err = %v", nombres, err)
	}
	// Origen inexistente: lista vacia sin error.
	nombres, err = Sincronizar(filepath.Join(dir, "no-existe.toml"), destino)
	if err != nil || len(nombres) != 0 {
		t.Errorf("origen inexistente: nombres = %v, err = %v", nombres, err)
	}
}

func TestSanitizarNombrePerfil(t *testing.T) {
	casos := map[string]string{
		"Mi Workspace": "Mi-Workspace",
		"  a b/c  ":    "a-b-c",
		"cuenta-1_x":   "cuenta-1_x",
		"---nombre---": "nombre",
		"":             "",
	}
	for entrada, esperado := range casos {
		if got := SanitizarNombrePerfil(entrada); got != esperado {
			t.Errorf("SanitizarNombrePerfil(%q) = %q, quiero %q", entrada, got, esperado)
		}
	}
}

func TestGuardarPerfilEn(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "cuentas.toml")
	if err := GuardarPerfilEn(ruta, "nueva", "ak-1", "s1", true, false); err != nil {
		t.Fatalf("GuardarPerfilEn: %v", err)
	}
	if err := GuardarPerfilEn(ruta, "nueva", "ak-2", "s2", false, false); err == nil {
		t.Error("sobrescribir sin --forzar deberia dar error")
	}
	if err := GuardarPerfilEn(ruta, "nueva", "ak-2", "s2", false, true); err != nil {
		t.Fatalf("GuardarPerfilEn con forzar: %v", err)
	}
	perfiles, _, err := Cargar(ruta)
	if err != nil || len(perfiles) != 1 || perfiles[0].TokenID != "ak-2" {
		t.Errorf("perfiles = %v, err = %v", perfiles, err)
	}
}
