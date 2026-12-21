package cmd

import (
	"testing"

	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

func TestFiltroApps(t *testing.T) {
	desplegada := modalapi.App{Nombre: "a", Estado: "deployed", Tareas: 0}
	corriendo := modalapi.App{Nombre: "b", Estado: "deployed", Tareas: 2}
	detenida := modalapi.App{Nombre: "c", Estado: "stopped", Tareas: 0}
	detached := modalapi.App{Nombre: "d", Estado: "detached", Tareas: 1}

	casos := []struct {
		filtro   filtroApps
		app      modalapi.App
		esperado bool
	}{
		{filtroApps{}, detenida, true},
		{filtroApps{activas: true}, desplegada, true},
		{filtroApps{activas: true}, detached, true},
		{filtroApps{activas: true}, detenida, false},
		{filtroApps{conTareas: true}, desplegada, false},
		{filtroApps{conTareas: true}, corriendo, true},
		{filtroApps{estado: "stopped"}, detenida, true},
		{filtroApps{estado: "stopped"}, desplegada, false},
		{filtroApps{activas: true, conTareas: true}, desplegada, false},
		{filtroApps{activas: true, conTareas: true}, corriendo, true},
	}
	for _, caso := range casos {
		if got := caso.filtro.pasa(caso.app); got != caso.esperado {
			t.Errorf("filtro %+v sobre %q (%s, %d tareas) = %v, quiero %v",
				caso.filtro, caso.app.Nombre, caso.app.Estado, caso.app.Tareas, got, caso.esperado)
		}
	}
}
