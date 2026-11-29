package guardia

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// relojFalso es un reloj que solo avanza cuando se duerme: las pruebas
// no esperan tiempo real.
type relojFalso struct {
	mu    sync.Mutex
	ahora time.Time
}

func (r *relojFalso) Ahora() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ahora
}

func (r *relojFalso) Dormir(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ahora = r.ahora.Add(d)
}

func TestConfigValidar(t *testing.T) {
	base := ValoresPorDefecto()
	base.App = "mi-app"
	base.LibreMinimo = 0.50
	if err := base.Validar(); err != nil {
		t.Fatalf("config valida rechazada: %v", err)
	}
	casos := []struct {
		nombre string
		cambio func(*Config)
	}{
		{"sin app", func(c *Config) { c.App = "" }},
		{"umbral cero", func(c *Config) { c.LibreMinimo = 0 }},
		{"umbral negativo", func(c *Config) { c.LibreMinimo = -1 }},
		{"intervalo corto", func(c *Config) { c.IntervaloSegundos = 4 }},
		{"espera negativa", func(c *Config) { c.EsperaSegundos = -1 }},
		{"espera maxima menor que la espera", func(c *Config) { c.EsperaMaximaSegundos = 10 }},
		{"timeout de hook cero", func(c *Config) { c.HookTimeoutSegundos = 0 }},
	}
	for _, caso := range casos {
		c := base
		caso.cambio(&c)
		if err := c.Validar(); err == nil {
			t.Errorf("%s: se esperaba error y no hubo", caso.nombre)
		}
	}
}

func TestDebeApagar(t *testing.T) {
	if !DebeApagar(0.50, 0.50) {
		t.Error("libre igual al umbral tiene que apagar")
	}
	if !DebeApagar(0.49, 0.50) {
		t.Error("libre por debajo del umbral tiene que apagar")
	}
	if DebeApagar(0.51, 0.50) {
		t.Error("libre por encima del umbral no tiene que apagar")
	}
}

func TestVariablesHook(t *testing.T) {
	cfg := ValoresPorDefecto()
	cfg.App = "mi-app"
	cfg.LibreMinimo = 0.50
	vars := VariablesHook(cfg, "ap-123", "https://ejemplo.modal.run", "cuenta-x", 0.40)
	esperadas := []string{
		"MODAL_CUENTAS_APP_ID=ap-123",
		"MODAL_CUENTAS_APP_URL=https://ejemplo.modal.run",
		"MODAL_CUENTAS_CUENTA=cuenta-x",
		"MODAL_CUENTAS_CREDITO_LIBRE=0.40",
		"MODAL_CUENTAS_UMBRAL=0.50",
	}
	if len(vars) != len(esperadas) {
		t.Fatalf("variables = %v, se esperaban %v", vars, esperadas)
	}
	for i, e := range esperadas {
		if vars[i] != e {
			t.Errorf("variable %d = %q, se esperaba %q", i, vars[i], e)
		}
	}
}

func TestRutasEstado(t *testing.T) {
	estado, log := RutasEstado(filepath.Join("C:", "dir", "guardia-mi-app.json"))
	if !strings.HasSuffix(estado, "guardia-mi-app.estado.json") {
		t.Errorf("estado = %q", estado)
	}
	if !strings.HasSuffix(log, "guardia-mi-app.log") {
		t.Errorf("log = %q", log)
	}
}

func TestConfigYEstadoRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cfg := ValoresPorDefecto()
	cfg.App = "mi-app"
	cfg.LibreMinimo = 0.50
	rutaCfg := filepath.Join(dir, "guardia-mi-app.json")
	if err := GuardarConfig(rutaCfg, cfg); err != nil {
		t.Fatalf("GuardarConfig: %v", err)
	}
	leida, err := CargarConfig(rutaCfg)
	if err != nil {
		t.Fatalf("CargarConfig: %v", err)
	}
	if leida.App != "mi-app" || leida.LibreMinimo != 0.50 || leida.IntervaloSegundos != 60 {
		t.Errorf("config leida = %+v", leida)
	}
	estado := Estado{PID: 1234, App: "mi-app", AppID: "ap-1", Cuenta: "cuenta-x", LibreMinimo: 0.50, Activa: true, UltimoCreditoLibre: 12.34}
	rutaEstado := filepath.Join(dir, "guardia-mi-app.estado.json")
	if err := EscribirEstado(rutaEstado, estado); err != nil {
		t.Fatalf("EscribirEstado: %v", err)
	}
	leido, err := LeerEstado(rutaEstado)
	if err != nil {
		t.Fatalf("LeerEstado: %v", err)
	}
	if leido.PID != 1234 || leido.UltimoCreditoLibre != 12.34 || !leido.Activa {
		t.Errorf("estado leido = %+v", leido)
	}
}

// depsPrueba agrupa los fakes del bucle y lo que registraron.
type depsPrueba struct {
	reloj           *relojFalso
	libres          []float64
	indiceLibre     int
	errLibre        error
	estadosApp      []string
	indiceEstado    int
	detenerLlamadas int
	hookLlamadas    int
	hookError       error
	eventos         []Evento
	disparado       bool
	mu              sync.Mutex
}

func (d *depsPrueba) dependencias() Dependencias {
	return Dependencias{
		Libre: func(ctx context.Context) (float64, error) {
			d.mu.Lock()
			defer d.mu.Unlock()
			if d.errLibre != nil {
				return 0, d.errLibre
			}
			if d.indiceLibre >= len(d.libres) {
				return d.libres[len(d.libres)-1], nil
			}
			v := d.libres[d.indiceLibre]
			d.indiceLibre++
			return v, nil
		},
		EstadoApp: func(ctx context.Context) (string, error) {
			d.mu.Lock()
			defer d.mu.Unlock()
			if d.indiceEstado >= len(d.estadosApp) {
				return d.estadosApp[len(d.estadosApp)-1], nil
			}
			v := d.estadosApp[d.indiceEstado]
			d.indiceEstado++
			return v, nil
		},
		Detener: func(ctx context.Context) error {
			d.mu.Lock()
			defer d.mu.Unlock()
			d.detenerLlamadas++
			return nil
		},
		Hook: func(ctx context.Context, libre float64) error {
			d.mu.Lock()
			defer d.mu.Unlock()
			d.hookLlamadas++
			return d.hookError
		},
		Dormir:           d.reloj.Dormir,
		Registrar:        func(e Evento) { d.mu.Lock(); defer d.mu.Unlock(); d.eventos = append(d.eventos, e) },
		Ahora:            d.reloj.Ahora,
		ActualizarEstado: func(libre float64, ahora time.Time) {},
		MarcarDisparado:  func(t time.Time) { d.mu.Lock(); defer d.mu.Unlock(); d.disparado = true },
	}
}

func configPrueba() Config {
	cfg := ValoresPorDefecto()
	cfg.App = "mi-app"
	cfg.LibreMinimo = 0.50
	cfg.EsperaSegundos = 5
	cfg.EsperaMaximaSegundos = 10
	return cfg
}

func TestVigilarDisparaYDetiene(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	d := &depsPrueba{reloj: reloj, libres: []float64{10.0, 0.40}, estadosApp: []string{"deployed"}}
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	err := Vigilar(ctx, configPrueba(), d.dependencias())
	if err != nil {
		t.Fatalf("Vigilar devolvio error: %v", err)
	}
	if d.hookLlamadas != 1 {
		t.Errorf("hook llamado %d veces, se esperaba 1", d.hookLlamadas)
	}
	if d.detenerLlamadas != 1 {
		t.Errorf("detener llamado %d veces, se esperaba 1", d.detenerLlamadas)
	}
	if !d.disparado {
		t.Error("no se marco disparado")
	}
}

func TestVigilarUmbralYaAlcanzado(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	d := &depsPrueba{reloj: reloj, libres: []float64{0.40}, estadosApp: []string{"deployed"}}
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	err := Vigilar(ctx, configPrueba(), d.dependencias())
	if !errors.Is(err, ErrUmbralYaAlcanzado) {
		t.Fatalf("se esperaba ErrUmbralYaAlcanzado, se obtuvo %v", err)
	}
	if d.detenerLlamadas != 0 {
		t.Errorf("no se tenia que detener nada, se llamo %d veces", d.detenerLlamadas)
	}
	if d.hookLlamadas != 0 {
		t.Errorf("no se tenia que ejecutar el hook, se llamo %d veces", d.hookLlamadas)
	}
}

func TestVigilarAppDetenida(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	d := &depsPrueba{reloj: reloj, libres: []float64{10.0}, estadosApp: []string{"stopped"}}
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	err := Vigilar(ctx, configPrueba(), d.dependencias())
	if !errors.Is(err, ErrAppDetenida) {
		t.Fatalf("se esperaba ErrAppDetenida, se obtuvo %v", err)
	}
	if d.detenerLlamadas != 0 {
		t.Errorf("no se tenia que detener nada, se llamo %d veces", d.detenerLlamadas)
	}
}

func TestVigilarErrorCreditoSigueVigilando(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	d := &depsPrueba{reloj: reloj, errLibre: errors.New("la API no responde"), estadosApp: []string{"deployed"}}
	ctx, cancelar := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancelar()
	err := Vigilar(ctx, configPrueba(), d.dependencias())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("se esperaba que el contexto expirara sin apagar, se obtuvo %v", err)
	}
	if d.detenerLlamadas != 0 {
		t.Errorf("un error de lectura no tenia que apagar nada, se llamo %d veces", d.detenerLlamadas)
	}
	huboError := false
	for _, e := range d.eventos {
		if e.Tipo == "error" {
			huboError = true
		}
	}
	if !huboError {
		t.Error("no se registro ningun suceso de error")
	}
}

func TestVigilarHookFallaAbortar(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	d := &depsPrueba{reloj: reloj, libres: []float64{10.0, 0.40}, estadosApp: []string{"deployed"}, hookError: errors.New("el hook fallo")}
	cfg := configPrueba()
	cfg.AbortarSiHookFalla = true
	ctx, cancelar := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancelar()
	err := Vigilar(ctx, cfg, d.dependencias())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("se esperaba que el contexto expirara sin apagar, se obtuvo %v", err)
	}
	if d.detenerLlamadas != 0 {
		t.Errorf("con el hook abortado no se tenia que detener nada, se llamo %d veces", d.detenerLlamadas)
	}
	if d.hookLlamadas < 2 {
		t.Errorf("el hook tenia que reintentarse en el siguiente intervalo, se llamo %d veces", d.hookLlamadas)
	}
}

func TestVigilarAppSeDetieneSola(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	inicio := reloj.Ahora()
	d := &depsPrueba{reloj: reloj, libres: []float64{10.0, 0.40}, estadosApp: []string{"deployed"}}
	deps := d.dependencias()
	// La app pasa a "stopped" 20 s despues del inicio (dentro de la espera).
	deps.EstadoApp = func(ctx context.Context) (string, error) {
		if reloj.Ahora().After(inicio.Add(20 * time.Second)) {
			return "stopped", nil
		}
		return "deployed", nil
	}
	cfg := configPrueba()
	cfg.EsperaSegundos = 30
	cfg.EsperaMaximaSegundos = 60
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	err := Vigilar(ctx, cfg, deps)
	if err != nil {
		t.Fatalf("Vigilar devolvio error: %v", err)
	}
	if d.detenerLlamadas != 0 {
		t.Errorf("la app se detuvo sola; no se tenia que llamar a detener, se llamo %d veces", d.detenerLlamadas)
	}
	if !d.disparado {
		t.Error("no se marco disparado aunque la app se detuvo")
	}
}

func TestEjecutarHook(t *testing.T) {
	dir := t.TempDir()
	var ruta string
	if runtime.GOOS == "windows" {
		ruta = filepath.Join(dir, "hook.bat")
		if err := os.WriteFile(ruta, []byte("@echo off\r\necho %MODAL_CUENTAS_APP_ID%\r\nexit /b 0\r\n"), 0600); err != nil {
			t.Fatal(err)
		}
	} else {
		ruta = filepath.Join(dir, "hook.sh")
		if err := os.WriteFile(ruta, []byte("#!/bin/sh\necho $MODAL_CUENTAS_APP_ID\nexit 0\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := configPrueba()
	env := VariablesHook(cfg, "ap-1", "https://ejemplo.modal.run", "cuenta-x", 0.40)
	if err := EjecutarHook(context.Background(), ruta, env, 30*time.Second); err != nil {
		t.Fatalf("el hook bueno fallo: %v", err)
	}

	// Un hook que falla tiene que devolver error.
	var rutaMalo string
	if runtime.GOOS == "windows" {
		rutaMalo = filepath.Join(dir, "malo.bat")
		if err := os.WriteFile(rutaMalo, []byte("@echo off\r\nexit /b 1\r\n"), 0600); err != nil {
			t.Fatal(err)
		}
	} else {
		rutaMalo = filepath.Join(dir, "malo.sh")
		if err := os.WriteFile(rutaMalo, []byte("#!/bin/sh\nexit 1\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := EjecutarHook(context.Background(), rutaMalo, env, 30*time.Second); err == nil {
		t.Error("el hook que falla tenia que devolver error")
	}

	// Un hook que tarda mas que el tiempo maximo tiene que expirar.
	var rutaLento string
	if runtime.GOOS == "windows" {
		rutaLento = filepath.Join(dir, "lento.bat")
		if err := os.WriteFile(rutaLento, []byte("@echo off\r\nping -n 10 127.0.0.1 >nul\r\n"), 0600); err != nil {
			t.Fatal(err)
		}
	} else {
		rutaLento = filepath.Join(dir, "lento.sh")
		if err := os.WriteFile(rutaLento, []byte("#!/bin/sh\nsleep 5\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := EjecutarHook(context.Background(), rutaLento, env, 1*time.Second); err == nil || !strings.Contains(err.Error(), "expiro") {
		t.Errorf("el hook lento tenia que expirar, se obtuvo %v", err)
	}
}
