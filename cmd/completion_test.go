package cmd

import (
	"strings"
	"testing"
)

func TestCompletarBash(t *testing.T) {
	script := completarBash()
	for _, quiero := range []string{
		"modal-cuentas-go",
		"complete -F _modal_cuentas_go",
		"cuentas", "credito", "apps", "proyectos", "doctor",
		"listar", "desplegar", "registros", "--seguir", "--todas",
		"abrir", "guardia",
	} {
		if !strings.Contains(script, quiero) {
			t.Errorf("bash: falta %q", quiero)
		}
	}
}

func TestCompletarZsh(t *testing.T) {
	script := completarZsh()
	for _, quiero := range []string{"#compdef modal-cuentas-go", "cuentas", "doctor", "desplegar", "--seguir"} {
		if !strings.Contains(script, quiero) {
			t.Errorf("zsh: falta %q", quiero)
		}
	}
}

func TestCompletarFish(t *testing.T) {
	script := completarFish()
	for _, quiero := range []string{"complete -c modal-cuentas-go", "cuentas", "doctor", "abrir"} {
		if !strings.Contains(script, quiero) {
			t.Errorf("fish: falta %q", quiero)
		}
	}
}

func TestCompletarPowershell(t *testing.T) {
	script := completarPowershell()
	for _, quiero := range []string{"Register-ArgumentCompleter", "modal-cuentas-go", "cuentas", "doctor"} {
		if !strings.Contains(script, quiero) {
			t.Errorf("powershell: falta %q", quiero)
		}
	}
}

func TestArbolCompletadoSinDuplicados(t *testing.T) {
	vistos := map[string]bool{}
	for _, top := range arbolCompletado() {
		if vistos[top.nombre] {
			t.Errorf("comando duplicado: %s", top.nombre)
		}
		vistos[top.nombre] = true
		if top.nombre == "" {
			t.Error("comando sin nombre")
		}
	}
}
