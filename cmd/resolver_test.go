package cmd

import (
	"strings"
	"testing"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
)

func TestElegirAuto(t *testing.T) {
	usables := map[string]float64{
		"botsorah":     15.94,
		"hircoir":      16.74,
		"panelvoid":    0,
		"kagglecuenta": 28.99,
	}
	nombre, usable, ok := elegirAuto(usables, "", 0)
	if !ok || nombre != "botsorah" || usable != 15.94 {
		t.Errorf("sin minimo, esperaba botsorah $15.94, salio %q $%.2f ok=%v", nombre, usable, ok)
	}
	// Con costo: solo las que alcanzan.
	nombre, _, ok = elegirAuto(usables, "", 16)
	if !ok || nombre != "hircoir" {
		t.Errorf("con minimo 16, esperaba hircoir, salio %q ok=%v", nombre, ok)
	}
	nombre, _, ok = elegirAuto(usables, "", 100)
	if ok {
		t.Errorf("con minimo 100 ninguna deberia cumplir, salio %q", nombre)
	}
	// Desempate: misma usable, gana la activa.
	empate := map[string]float64{"a": 10, "b": 10}
	nombre, _, ok = elegirAuto(empate, "b", 0)
	if !ok || nombre != "b" {
		t.Errorf("en empate deberia ganar la activa b, salio %q", nombre)
	}
	// Desempate sin activa: alfabetico.
	nombre, _, ok = elegirAuto(empate, "", 0)
	if !ok || nombre != "a" {
		t.Errorf("en empate sin activa deberia ganar a, salio %q", nombre)
	}
	// Todas en cero: nadie.
	nombre, _, ok = elegirAuto(map[string]float64{"a": 0, "b": 0}, "", 0)
	if ok {
		t.Errorf("todas en cero, nadie deberia cumplir, salio %q", nombre)
	}
}

func TestSugerirCuentas(t *testing.T) {
	usables := map[string]float64{"botsorah": 15.94, "hircoir": 16.74, "panelvoid": 0}
	s := sugerirCuentas(usables, 0)
	if s != "botsorah $15.94, hircoir $16.74" {
		t.Errorf("sugerencias inesperadas: %q", s)
	}
	if s := sugerirCuentas(usables, 16); s != "hircoir $16.74" {
		t.Errorf("con minimo 16: %q", s)
	}
	if s := sugerirCuentas(usables, 100); s != "" {
		t.Errorf("con minimo 100 deberia ser vacio: %q", s)
	}
}

func perfilesPrueba() []cuentas.Perfil {
	return []cuentas.Perfil{
		{Nombre: "botsorah", Activo: false},
		{Nombre: "hircoir", Activo: true},
		{Nombre: "panelvoid", Activo: false},
	}
}

func TestResolverCuentaUnicaExplicita(t *testing.T) {
	limites := cuentas.Limites{PorDefecto: 29, PorCuenta: map[string]float64{}}
	p, err := resolverCuentaUnica(perfilesPrueba(), "", limites, opcionesCuenta{cuenta: "panelvoid"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if p.Nombre != "panelvoid" {
		t.Errorf("esperaba panelvoid, salio %q", p.Nombre)
	}
	if _, err := resolverCuentaUnica(perfilesPrueba(), "", limites, opcionesCuenta{cuenta: "noexiste"}, 0); err == nil {
		t.Errorf("cuenta inexistente deberia dar error")
	}
	if _, err := resolverCuentaUnica(perfilesPrueba(), "", limites, opcionesCuenta{cuenta: "botsorah", auto: true}, 0); err == nil {
		t.Errorf("--cuenta + --auto deberia dar error")
	}
}

func TestResolverCuentaUnicaActivaYUnica(t *testing.T) {
	limites := cuentas.Limites{PorDefecto: 29, PorCuenta: map[string]float64{}}
	p, err := resolverCuentaUnica(perfilesPrueba(), "", limites, opcionesCuenta{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if p.Nombre != "hircoir" {
		t.Errorf("sin flags deberia elegir la activa hircoir, salio %q", p.Nombre)
	}
	uno := []cuentas.Perfil{{Nombre: "sola"}}
	p, err = resolverCuentaUnica(uno, "", limites, opcionesCuenta{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if p.Nombre != "sola" {
		t.Errorf("con una sola cuenta deberia elegirla, salio %q", p.Nombre)
	}
}

func TestResolverCuentaUnicaSinTerminalDaErrorClaro(t *testing.T) {
	// En `go test` stdin no es una terminal: sin activa ni auto, el
	// resolver debe fallar con un error que diga que hacer.
	limites := cuentas.Limites{PorDefecto: 29, PorCuenta: map[string]float64{}}
	sinActiva := []cuentas.Perfil{{Nombre: "a"}, {Nombre: "b"}}
	_, err := resolverCuentaUnica(sinActiva, "", limites, opcionesCuenta{}, 0)
	if err == nil {
		t.Fatal("deberia dar error sin cuenta resoluble")
	}
	if !strings.Contains(err.Error(), "--cuenta") || !strings.Contains(err.Error(), "cuentas modo auto") {
		t.Errorf("el error deberia decir que hacer: %v", err)
	}
}

func TestFiltrarCuentas(t *testing.T) {
	limites := cuentas.Limites{PorDefecto: 29, PorCuenta: map[string]float64{}}
	lista := perfilesPrueba()
	todas, err := filtrarCuentas(lista, "", limites, opcionesCuenta{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(todas) != 3 {
		t.Errorf("sin flags deberian ser todas (3), salieron %d", len(todas))
	}
	una, err := filtrarCuentas(lista, "", limites, opcionesCuenta{cuenta: "botsorah"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(una) != 1 || una[0].Nombre != "botsorah" {
		t.Errorf("con --cuenta deberia ser solo botsorah: %v", una)
	}
	if _, err := filtrarCuentas(lista, "", limites, opcionesCuenta{cuenta: "botsorah", auto: true}, 0); err == nil {
		t.Errorf("--cuenta + --auto deberia dar error")
	}
}
