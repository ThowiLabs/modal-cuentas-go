package cuentas

import (
	"errors"
	"testing"
)

func perfilesPrueba() []Perfil {
	return []Perfil{
		{Nombre: "a", TokenID: "ak-a", TokenSecret: "as-a"},
		{Nombre: "b", TokenID: "ak-b", TokenSecret: "as-b", Activo: true},
		{Nombre: "c", TokenID: "ak-c", TokenSecret: "as-c"},
	}
}

func TestResolverUnica(t *testing.T) {
	perfiles := perfilesPrueba()
	usables := map[string]float64{"a": 5, "b": 20, "c": 1}

	p, err := ResolverUnica(perfiles, OpcionesResolver{Cuenta: "c"})
	if err != nil || p.Nombre != "c" {
		t.Errorf("explicita: %v %v", p, err)
	}
	p, err = ResolverUnica(perfiles, OpcionesResolver{Auto: true, Usables: usables})
	if err != nil || p.Nombre != "c" {
		t.Errorf("auto menor usable: %v %v", p, err)
	}
	p, err = ResolverUnica(perfiles, OpcionesResolver{ModoAuto: true, Costo: 10, Usables: usables})
	if err != nil || p.Nombre != "b" {
		t.Errorf("auto con costo: %v %v", p, err)
	}
	if _, err = ResolverUnica(perfiles, OpcionesResolver{Auto: true, Costo: 100, Usables: usables}); err == nil {
		t.Error("auto sin usable suficiente debia fallar")
	}
	p, err = ResolverUnica(perfiles, OpcionesResolver{})
	if err != nil || p.Nombre != "b" {
		t.Errorf("activa: %v %v", p, err)
	}
	sinActiva := perfilesPrueba()
	sinActiva[1].Activo = false
	if _, err = ResolverUnica(sinActiva, OpcionesResolver{}); !errors.Is(err, ErrSinCuentaElegida) {
		t.Errorf("sin activa: err = %v", err)
	}
	p, err = ResolverUnica(sinActiva[:1], OpcionesResolver{})
	if err != nil || p.Nombre != "a" {
		t.Errorf("unica: %v %v", p, err)
	}
	if _, err = ResolverUnica(perfiles, OpcionesResolver{Cuenta: "a", Auto: true}); err == nil {
		t.Error("cuenta y auto a la vez debia fallar")
	}
}

func TestFiltrar(t *testing.T) {
	perfiles := perfilesPrueba()
	todas, err := Filtrar(perfiles, OpcionesResolver{ModoAuto: true})
	if err != nil || len(todas) != 3 {
		t.Errorf("modo persistente no estrecha: %v %v", todas, err)
	}
	una, err := Filtrar(perfiles, OpcionesResolver{Auto: true, Usables: map[string]float64{"a": 5, "b": 20, "c": 1}})
	if err != nil || len(una) != 1 || una[0].Nombre != "c" {
		t.Errorf("auto estrecha: %v %v", una, err)
	}
}

func TestEvaluarAlarmas(t *testing.T) {
	usables := map[string]float64{"a": 0.5, "b": 20}
	disparadas := EvaluarAlarmas(Alarmas{MinimaCuenta: 1, MinimaTotal: 30}, usables)
	if len(disparadas) != 2 || disparadas[0].Cuenta != "a" || disparadas[1].Cuenta != "" {
		t.Errorf("alarmas: %+v", disparadas)
	}
	if d := EvaluarAlarmas(Alarmas{}, usables); len(d) != 0 {
		t.Errorf("sin umbrales: %+v", d)
	}
}

func TestNuevoPerfil(t *testing.T) {
	p, err := NuevoPerfil(" cuenta ", " ak-1 ", " as-1 ")
	if err != nil || p.Nombre != "cuenta" || p.TokenID != "ak-1" {
		t.Errorf("perfil: %+v %v", p, err)
	}
	if _, err = NuevoPerfil("x", "", "as"); err == nil {
		t.Error("sin token_id debia fallar")
	}
}
