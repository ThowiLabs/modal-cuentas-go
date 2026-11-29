// Comandos de la guardia de apagado automatico: `apps guardia`.
//
// La guardia vigila una app y la apaga cuando el credito libre de su
// cuenta baja de un umbral. Se lanza con `apps guardia start`, que deja
// un proceso en fondo y un archivo de estado junto a la configuracion.
// No sobrevive a reinicios: si la maquina se apaga, la guardia muere;
// quien la instale puede envolverla en su propio .service, systemd o
// Task Scheduler segun el sistema. La guardia nunca vuelve a prender
// la app.
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/internal/guardia"
	"github.com/ThowiLabs/modal-cuentas-go/internal/modalapi"
)

// guardiaEstadoJSON es la salida de `apps guardia estado --json` y de
// `apps guardia detener --json`.
type guardiaEstadoJSON struct {
	guardia.Estado
	Config    string `json:"config"`
	Corriendo bool   `json:"corriendo"`
}

// AppsGuardia ejecuta el subcomando apps guardia: crear, start, estado
// y detener. `vigilar` es interno: lo lanza `start` en fondo o en
// primer plano para depurar.
func AppsGuardia(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps guardia <crear|start|estado|detener>")
		os.Exit(2)
	}
	switch args[0] {
	case "crear":
		guardiaCrear(args[1:])
	case "start":
		guardiaStart(args[1:])
	case "estado":
		guardiaEstado(args[1:])
	case "detener":
		guardiaDetener(args[1:])
	case "vigilar":
		os.Exit(ejecutarVigilia(args[1:]))
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: apps guardia %s\n", args[0])
		os.Exit(2)
	}
}

// sanitizarNombreArchivo deja solo caracteres seguros para un nombre de
// archivo.
func sanitizarNombreArchivo(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

func guardiaCrear(args []string) {
	fs := flag.NewFlagSet("apps guardia crear", flag.ExitOnError)
	app := fs.String("app", "", "nombre o id de la app a vigilar (obligatorio)")
	cuenta := fs.String("cuenta", "", "cuenta duena de la app (si se omite, se resuelve con apps buscar; tiene que ser unica)")
	libreMinimo := fs.Float64("libre-minimo", 0, "credito libre en dolares al que se apaga la app (obligatorio, por ejemplo 0.50)")
	intervalo := fs.Int("intervalo", 60, "segundos entre consultas de credito")
	hook := fs.String("hook", "", "script a ejecutar antes del apagado (.bat, .cmd, .ps1, .sh o ejecutable)")
	espera := fs.Int("espera", 30, "segundos de gracia tras el hook para que la app guarde")
	esperaMaxima := fs.Int("espera-maxima", 60, "segundos maximos desde la senal; pasado ese tiempo se detiene en seco")
	hookTimeout := fs.Int("hook-timeout", 120, "segundos maximos para el hook")
	abortarSiHookFalla := fs.Bool("abortar-si-hook-falla", false, "si el hook falla o expira, abortar el apagado y reintentar en el siguiente intervalo (por defecto: apagar de todos modos)")
	salida := fs.String("salida", "", "ruta del JSON de configuracion (por defecto: guardia-<app>.json en el directorio actual)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps guardia crear --app <nombre-o-id> --libre-minimo 0.50 [--cuenta NOMBRE] [--intervalo 60] [--hook RUTA] [--espera 30] [--espera-maxima 60] [--hook-timeout 120] [--abortar-si-hook-falla] [--salida RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Genera el JSON de configuracion para lanzar la guardia. No toca la API ni la app.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if *app == "" || *libreMinimo == 0 {
		fs.Usage()
		os.Exit(2)
	}
	cfg := guardia.ValoresPorDefecto()
	cfg.App = *app
	cfg.Cuenta = *cuenta
	cfg.LibreMinimo = *libreMinimo
	cfg.IntervaloSegundos = *intervalo
	cfg.Hook = *hook
	cfg.EsperaSegundos = *espera
	cfg.EsperaMaximaSegundos = *esperaMaxima
	cfg.HookTimeoutSegundos = *hookTimeout
	cfg.AbortarSiHookFalla = *abortarSiHookFalla
	ruta := *salida
	if ruta == "" {
		ruta = "guardia-" + sanitizarNombreArchivo(*app) + ".json"
	}
	if err := guardia.GuardarConfig(ruta, cfg); err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(struct {
			Config      string  `json:"config"`
			App         string  `json:"app"`
			Cuenta      string  `json:"cuenta,omitempty"`
			LibreMinimo float64 `json:"libre_minimo"`
		}{Config: ruta, App: cfg.App, Cuenta: cfg.Cuenta, LibreMinimo: cfg.LibreMinimo})
		return
	}
	fmt.Printf("Configuracion de guardia guardada en %s\n", ruta)
	fmt.Printf("  app: %s\n", cfg.App)
	if cfg.Cuenta != "" {
		fmt.Printf("  cuenta: %s\n", cfg.Cuenta)
	}
	fmt.Printf("  se apaga cuando el credito libre baje de %s\n", dinero(cfg.LibreMinimo))
	fmt.Printf("  intervalo: %d s, espera: %d s, espera maxima: %d s, hook-timeout: %d s\n",
		cfg.IntervaloSegundos, cfg.EsperaSegundos, cfg.EsperaMaximaSegundos, cfg.HookTimeoutSegundos)
	if cfg.Hook != "" {
		fmt.Printf("  hook: %s\n", cfg.Hook)
	}
	fmt.Printf("Para lanzarla: modal-cuentas-go apps guardia start --config %s\n", ruta)
}

// creditoLibre devuelve el credito libre actual de una cuenta
// (presupuesto mensual menos gasto del ciclo, en vivo de la API).
func creditoLibre(toml string, perfil cuentas.Perfil) (float64, error) {
	_, presupuesto, _, err := perfiles(toml)
	if err != nil {
		return 0, err
	}
	ctx := context.Background()
	c, err := cliente(ctx, perfil)
	if err != nil {
		return 0, err
	}
	defer c.Cerrar()
	resumen, err := c.ResumenCredito(ctx)
	if err != nil {
		return 0, err
	}
	return presupuesto - resumen.Gastado, nil
}

// resolverAppGuardia localiza la app de la configuracion en sus cuentas.
// Si la app esta en varias cuentas y no se indico cual, devuelve error.
func resolverAppGuardia(cfg guardia.Config, toml, cuentaOverride string) (cuentas.Perfil, modalapi.App, []string, error) {
	lista, _, _, err := perfiles(toml)
	if err != nil {
		return cuentas.Perfil{}, modalapi.App{}, nil, err
	}
	cuenta := cuentaOverride
	if cuenta == "" {
		cuenta = cfg.Cuenta
	}
	if cuenta != "" {
		p, err := cuentas.Buscar(lista, cuenta)
		if err != nil {
			return cuentas.Perfil{}, modalapi.App{}, nil, err
		}
		lista = []cuentas.Perfil{p}
	}
	ctx := context.Background()
	type coincidencia struct {
		perfil cuentas.Perfil
		app    modalapi.App
		urls   []string
	}
	var encontradas []coincidencia
	for _, p := range lista {
		c, err := cliente(ctx, p)
		if err != nil {
			continue
		}
		app, err := c.BuscarApp(ctx, cfg.App)
		if err != nil {
			c.Cerrar()
			continue
		}
		urls := c.URLsWeb(ctx, app)
		c.Cerrar()
		encontradas = append(encontradas, coincidencia{perfil: p, app: app, urls: urls})
	}
	if len(encontradas) == 0 {
		return cuentas.Perfil{}, modalapi.App{}, nil, fmt.Errorf("no se encontro ninguna app llamada %q", cfg.App)
	}
	if len(encontradas) > 1 {
		var nombres []string
		for _, e := range encontradas {
			nombres = append(nombres, e.perfil.Nombre)
		}
		return cuentas.Perfil{}, modalapi.App{}, nil, fmt.Errorf("la app %q esta en varias cuentas (%s); indica --cuenta", cfg.App, strings.Join(nombres, ", "))
	}
	return encontradas[0].perfil, encontradas[0].app, encontradas[0].urls, nil
}

func guardiaStart(args []string) {
	fs := flag.NewFlagSet("apps guardia start", flag.ExitOnError)
	config := fs.String("config", "", "ruta del JSON de configuracion de la guardia (obligatorio)")
	configCuentas := fs.String("config-cuentas", "", "ruta del archivo .modal.toml a leer")
	cuenta := fs.String("cuenta", "", "cuenta duena de la app (anula la de la configuracion)")
	primerPlano := fs.Bool("primer-plano", false, "correr la guardia en primer plano en vez de en fondo (para depurar)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps guardia start --config RUTA [--config-cuentas RUTA] [--cuenta NOMBRE] [--primer-plano] [--json]")
		fmt.Fprintln(os.Stderr, "Lanza la guardia en fondo y guarda su estado junto a la configuracion. Con --primer-plano corre en esta ventana.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if *config == "" {
		fs.Usage()
		os.Exit(2)
	}
	cfg, err := guardia.CargarConfig(*config)
	if err != nil {
		salirError(err)
	}
	perfil, app, _, err := resolverAppGuardia(cfg, *configCuentas, *cuenta)
	if err != nil {
		salirError(err)
	}
	// Prechequeos: no vigilar una app ya detenida ni apagar una app que
	// ya esta por debajo del umbral al arrancar.
	if app.Estado == "stopped" || app.Estado == "disabled" {
		fmt.Printf("La app %q (cuenta %s) ya esta detenida; no hay nada que vigilar.\n", app.Nombre, perfil.Nombre)
		return
	}
	libre, err := creditoLibre(*configCuentas, perfil)
	if err != nil {
		salirError(fmt.Errorf("no se pudo consultar el credito de %s: %w", perfil.Nombre, err))
	}
	if libre <= cfg.LibreMinimo {
		fmt.Printf("El credito libre de %s es %s, ya por debajo del umbral %s; no se apaga nada.\n", perfil.Nombre, dinero(libre), dinero(cfg.LibreMinimo))
		return
	}
	if *primerPlano {
		argsVigilia := []string{"--config", *config}
		if *configCuentas != "" {
			argsVigilia = append(argsVigilia, "--config-cuentas", *configCuentas)
		}
		if *enJSON {
			argsVigilia = append(argsVigilia, "--json")
		}
		os.Exit(ejecutarVigilia(argsVigilia))
	}
	exe, err := os.Executable()
	if err != nil {
		salirError(err)
	}
	argsHijo := []string{"apps", "guardia", "vigilar", "--config", *config}
	if *configCuentas != "" {
		argsHijo = append(argsHijo, "--config-cuentas", *configCuentas)
	}
	if *enJSON {
		argsHijo = append(argsHijo, "--json")
	}
	rutaEstado, rutaLog := guardia.RutasEstado(*config)
	proceso, err := guardia.LanzarFondo(exe, argsHijo, rutaLog)
	if err != nil {
		salirError(err)
	}
	estado := guardia.Estado{
		PID: proceso.Pid, App: cfg.App, AppID: app.ID, Cuenta: perfil.Nombre,
		LibreMinimo: cfg.LibreMinimo, Iniciado: time.Now(), Activa: true,
	}
	if err := guardia.EscribirEstado(rutaEstado, estado); err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(guardiaEstadoJSON{Estado: estado, Config: *config, Corriendo: true})
		return
	}
	fmt.Printf("Guardia lanzada (pid %d).\n", proceso.Pid)
	fmt.Printf("  app: %s (cuenta %s), se apaga cuando el libre baje de %s (ahora %s)\n",
		app.Nombre, perfil.Nombre, dinero(cfg.LibreMinimo), dinero(libre))
	fmt.Printf("  config: %s\n  estado: %s\n  log: %s\n", *config, rutaEstado, rutaLog)
	fmt.Printf("Para ver el estado: modal-cuentas-go apps guardia estado --config %s\n", *config)
	fmt.Printf("Para detenerla: modal-cuentas-go apps guardia detener --config %s\n", *config)
}

func guardiaEstado(args []string) {
	fs := flag.NewFlagSet("apps guardia estado", flag.ExitOnError)
	config := fs.String("config", "", "ruta del JSON de configuracion de la guardia (obligatorio)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps guardia estado --config RUTA [--json]")
		fmt.Fprintln(os.Stderr, "Dice si la guardia esta corriendo, que app vigila, el ultimo credito libre leido y si ya disparo.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if *config == "" {
		fs.Usage()
		os.Exit(2)
	}
	rutaEstado, _ := guardia.RutasEstado(*config)
	estado, err := guardia.LeerEstado(rutaEstado)
	if err != nil {
		salirError(fmt.Errorf("no hay estado de guardia en %s (¿se lanzo con `apps guardia start`?)", rutaEstado))
	}
	corriendo := estado.Activa && guardia.ProcesoVivo(estado.PID)
	if *enJSON {
		imprimirJSON(guardiaEstadoJSON{Estado: estado, Config: *config, Corriendo: corriendo})
		return
	}
	fmt.Printf("Guardia de %q (cuenta %s):\n", estado.App, estado.Cuenta)
	if corriendo {
		fmt.Printf("  corriendo: si (pid %d)\n", estado.PID)
	} else if estado.Activa {
		fmt.Printf("  corriendo: no (pid %d ya no existe, pero el estado sigue activo)\n", estado.PID)
	} else {
		fmt.Printf("  corriendo: no\n")
	}
	fmt.Printf("  umbral: %s libre\n", dinero(estado.LibreMinimo))
	if estado.UltimoChequeo.IsZero() {
		fmt.Printf("  ultimo credito libre: sin chequeo aun\n")
	} else {
		fmt.Printf("  ultimo credito libre: %s (chequeo %s)\n", dinero(estado.UltimoCreditoLibre), estado.UltimoChequeo.Format("2006-01-02 15:04:05"))
	}
	if estado.Disparado {
		fmt.Printf("  disparo: si")
		if estado.DetenidoEn != nil {
			fmt.Printf(" (app detenida %s)", estado.DetenidoEn.Format("2006-01-02 15:04:05"))
		}
		fmt.Println()
	} else {
		fmt.Printf("  disparo: no\n")
	}
	if estado.Error != "" {
		fmt.Printf("  error: %s\n", estado.Error)
	}
}

func guardiaDetener(args []string) {
	fs := flag.NewFlagSet("apps guardia detener", flag.ExitOnError)
	config := fs.String("config", "", "ruta del JSON de configuracion de la guardia (obligatorio)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps guardia detener --config RUTA [--json]")
		fmt.Fprintln(os.Stderr, "Para la guardia (no la app).")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if *config == "" {
		fs.Usage()
		os.Exit(2)
	}
	rutaEstado, _ := guardia.RutasEstado(*config)
	estado, err := guardia.LeerEstado(rutaEstado)
	if err != nil {
		salirError(fmt.Errorf("no hay estado de guardia en %s (¿se lanzo con `apps guardia start`?)", rutaEstado))
	}
	if !estado.Activa {
		if *enJSON {
			imprimirJSON(guardiaEstadoJSON{Estado: estado, Config: *config, Corriendo: false})
			return
		}
		fmt.Println("La guardia ya no esta activa.")
		return
	}
	if estado.Disparado {
		if *enJSON {
			imprimirJSON(guardiaEstadoJSON{Estado: estado, Config: *config, Corriendo: false})
			return
		}
		fmt.Println("La guardia ya termino: disparo el apagado de la app.")
		return
	}
	corriendo := guardia.ProcesoVivo(estado.PID)
	if corriendo {
		if err := guardia.MatarProceso(estado.PID); err != nil {
			salirError(fmt.Errorf("no se pudo parar la guardia (pid %d): %w", estado.PID, err))
		}
		for i := 0; i < 25; i++ {
			time.Sleep(200 * time.Millisecond)
			if !guardia.ProcesoVivo(estado.PID) {
				break
			}
		}
	}
	ahora := time.Now()
	estado.Activa = false
	estado.DetenidoEn = &ahora
	if err := guardia.EscribirEstado(rutaEstado, estado); err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(guardiaEstadoJSON{Estado: estado, Config: *config, Corriendo: false})
		return
	}
	if corriendo {
		fmt.Printf("Guardia detenida (pid %d). La app sigue como estaba.\n", estado.PID)
	} else {
		fmt.Println("El proceso de la guardia ya no estaba corriendo; el estado queda marcado como inactivo.")
	}
}

// ejecutarVigilia es el proceso hijo de la guardia: resuelve la app,
// hace los prechequeos y corre el bucle de vigilancia. Devuelve el
// codigo de salida.
func ejecutarVigilia(args []string) int {
	fs := flag.NewFlagSet("apps guardia vigilar", flag.ExitOnError)
	config := fs.String("config", "", "ruta del JSON de configuracion de la guardia")
	configCuentas := fs.String("config-cuentas", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "sucesos en JSON (una linea por suceso)")
	_ = fs.Parse(reordenarFlags(fs, args))
	if *config == "" {
		fmt.Fprintln(os.Stderr, "error: falta --config")
		return 2
	}
	cfg, err := guardia.CargarConfig(*config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	perfil, app, urls, err := resolverAppGuardia(cfg, *configCuentas, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	appURL := ""
	if len(urls) > 0 {
		appURL = urls[0]
	}
	rutaEstado, _ := guardia.RutasEstado(*config)
	estado := guardia.Estado{
		PID: os.Getpid(), App: cfg.App, AppID: app.ID, Cuenta: perfil.Nombre,
		LibreMinimo: cfg.LibreMinimo, Iniciado: time.Now(), Activa: true,
	}
	_ = guardia.EscribirEstado(rutaEstado, estado)
	registrar := func(e guardia.Evento) {
		if *enJSON {
			enc := json.NewEncoder(os.Stdout)
			_ = enc.Encode(e)
		} else {
			fmt.Printf("[%s] %s: %s\n", e.Momento.Format("2006-01-02 15:04:05"), e.Tipo, e.Mensaje)
		}
	}
	actualizarEstado := func(libre float64, ahora time.Time) {
		estado.UltimoCreditoLibre = libre
		estado.UltimoChequeo = ahora
		_ = guardia.EscribirEstado(rutaEstado, estado)
	}
	marcarDisparado := func(detenidoEn time.Time) {
		estado.Disparado = true
		estado.DetenidoEn = &detenidoEn
		_ = guardia.EscribirEstado(rutaEstado, estado)
	}
	deps := guardia.Dependencias{
		Libre: func(ctx context.Context) (float64, error) {
			return creditoLibre(*configCuentas, perfil)
		},
		EstadoApp: func(ctx context.Context) (string, error) {
			c, err := cliente(ctx, perfil)
			if err != nil {
				return "", err
			}
			defer c.Cerrar()
			a, err := c.BuscarApp(ctx, app.ID)
			if err != nil {
				return "", err
			}
			return a.Estado, nil
		},
		Detener: func(ctx context.Context) error {
			c, err := cliente(ctx, perfil)
			if err != nil {
				return err
			}
			defer c.Cerrar()
			_, err = c.DetenerApp(ctx, app.ID)
			return err
		},
		Dormir:           time.Sleep,
		Registrar:        registrar,
		Ahora:            time.Now,
		ActualizarEstado: actualizarEstado,
		MarcarDisparado:  marcarDisparado,
	}
	if cfg.Hook != "" {
		deps.Hook = func(ctx context.Context, libre float64) error {
			env := guardia.VariablesHook(cfg, app.ID, appURL, perfil.Nombre, libre)
			return guardia.EjecutarHook(ctx, cfg.Hook, env, time.Duration(cfg.HookTimeoutSegundos)*time.Second)
		}
	}
	err = guardia.Vigilar(context.Background(), cfg, deps)
	estado.Activa = false
	switch {
	case err == nil:
		_ = guardia.EscribirEstado(rutaEstado, estado)
		registrar(guardia.Evento{Momento: time.Now(), Tipo: "fin", Mensaje: "la guardia apago la app y termino"})
		return 0
	case errors.Is(err, guardia.ErrAppDetenida), errors.Is(err, guardia.ErrUmbralYaAlcanzado):
		estado.Error = err.Error()
		_ = guardia.EscribirEstado(rutaEstado, estado)
		registrar(guardia.Evento{Momento: time.Now(), Tipo: "fin", Mensaje: err.Error()})
		return 0
	default:
		estado.Error = err.Error()
		_ = guardia.EscribirEstado(rutaEstado, estado)
		registrar(guardia.Evento{Momento: time.Now(), Tipo: "error", Mensaje: err.Error()})
		return 1
	}
}
