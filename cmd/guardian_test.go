package cmd

import (
	"strings"
	"testing"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

func TestConfirmarDetener(t *testing.T) {
	for _, caso := range []struct {
		entrada string
		si      bool
	}{
		{"s\n", true},
		{"S\n", true},
		{"si\n", true},
		{"sí\n", true},
		{"n\n", false},
		{"\n", false},
		{"", false},
		{"otra cosa\n", false},
	} {
		if got := confirmarDetener(strings.NewReader(caso.entrada)); got != caso.si {
			t.Errorf("entrada %q: esperaba %v, salio %v", caso.entrada, caso.si, got)
		}
	}
}

func TestDescribirTareas(t *testing.T) {
	corriendo := []tareaCorriendo{
		{Perfil: cuentas.Perfil{Nombre: "b"}, App: modalapi.App{Nombre: "app2", Tareas: 2}},
		{Perfil: cuentas.Perfil{Nombre: "a"}, App: modalapi.App{Nombre: "app1", Tareas: 1}},
	}
	// describirTareas no ordena; el orden lo da tareasCorriendo.
	if s := describirTareas(corriendo); s != "b/app2 (2 tareas), a/app1 (1 tareas)" {
		t.Errorf("descripcion inesperada: %q", s)
	}
	if s := describirTareas(nil); s != "" {
		t.Errorf("sin tareas deberia ser vacio: %q", s)
	}
}
