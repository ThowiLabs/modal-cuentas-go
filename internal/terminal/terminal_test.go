package terminal

import (
	"os"
	"strings"
	"testing"
)

func TestTitulo(t *testing.T) {
	if got := Titulo("mi-cuenta"); got != "Modal - mi-cuenta" {
		t.Errorf("Titulo = %q", got)
	}
	if got := Titulo(""); got != "Modal - perfil activo" {
		t.Errorf("Titulo vacio = %q", got)
	}
}

func TestEntorno(t *testing.T) {
	env := Entorno("mi-cuenta", "/ruta/cuentas.toml")
	encontrado := map[string]bool{}
	for _, e := range env {
		if strings.HasPrefix(e, "MODAL_PROFILE=") {
			encontrado["perfil"] = e == "MODAL_PROFILE=mi-cuenta"
		}
		if strings.HasPrefix(e, "MODAL_CONFIG_PATH=") {
			encontrado["config"] = e == "MODAL_CONFIG_PATH=/ruta/cuentas.toml"
		}
	}
	if !encontrado["perfil"] || !encontrado["config"] {
		t.Errorf("entorno incompleto: %v", encontrado)
	}
	if env2 := Entorno("", ""); len(env2) != len(os.Environ()) {
		t.Errorf("sin perfil ni config el entorno deberia ser el actual")
	}
}

func TestAbrirCarpetaInexistente(t *testing.T) {
	if _, err := Abrir("mi-cuenta", "", "/no/existe/esta/carpeta"); err == nil {
		t.Error("Abrir con carpeta inexistente deberia dar error")
	}
}
