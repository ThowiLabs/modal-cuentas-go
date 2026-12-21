package cmd

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/internal/navegador"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

// appJSON es la forma en JSON de una app (apps listar y apps buscar).
type appJSON struct {
	Cuenta      string   `json:"cuenta"`
	App         string   `json:"app"`
	ID          string   `json:"id"`
	Estado      string   `json:"estado"`
	Activa      bool     `json:"activa"`
	Tareas      int32    `json:"tareas"`
	Descripcion string   `json:"descripcion,omitempty"`
	Creado      string   `json:"creado,omitempty"`
	Detenido    string   `json:"detenido,omitempty"`
	URLs        []string `json:"urls,omitempty"`
	Funciones   []string `json:"funciones,omitempty"`
	Servidores  []string `json:"servidores,omitempty"`
}

// appAJSON convierte una app de la libreria a su forma JSON.
func appAJSON(cuenta string, app modalapi.App, urls []string) appJSON {
	item := appJSON{
		Cuenta: cuenta, App: app.Nombre, ID: app.ID,
		Estado: app.Estado, Activa: app.Activa(), Tareas: app.Tareas,
		Descripcion: app.Descripcion, URLs: urls,
		Funciones: app.Funciones, Servidores: app.Servidores,
	}
	if !app.Creado.IsZero() {
		item.Creado = app.Creado.Format(time.RFC3339)
	}
	if app.Detenido != nil {
		item.Detenido = app.Detenido.Format(time.RFC3339)
	}
	return item
}

// filtroApps son los filtros de apps listar/buscar. Se combinan con
// Y: una app pasa si cumple todos los que se pidieron.
type filtroApps struct {
	activas   bool
	conTareas bool
	estado    string
}

func (f filtroApps) pasa(app modalapi.App) bool {
	if f.activas && !app.Activa() {
		return false
	}
	if f.conTareas && app.Tareas == 0 {
		return false
	}
	if f.estado != "" && app.Estado != f.estado {
		return false
	}
	return true
}

// registrarFiltrosApps anade --activas, --con-tareas y --estado a un
// FlagSet y devuelve el filtro que se rellena al parsear.
func registrarFiltrosApps(fs *flag.FlagSet) *filtroApps {
	f := &filtroApps{}
	fs.BoolVar(&f.activas, "activas", false, "solo apps activas (deployed o detached)")
	fs.BoolVar(&f.conTareas, "con-tareas", false, "solo apps con contenedores corriendo ahora (tareas > 0)")
	fs.StringVar(&f.estado, "estado", "", "solo apps en este estado (deployed, stopped, detached, ...)")
	return f
}

// resumenAppsJSON es un item de `apps listar --resumen --json`.
type resumenAppsJSON struct {
	Cuenta    string `json:"cuenta"`
	Total     int    `json:"total"`
	Activas   int    `json:"activas"`
	ConTareas int    `json:"con_tareas"`
	Detenidas int    `json:"detenidas"`
}

// appAccionJSON es un item de `apps detener --json` y de
// `apps iniciar --json`.
type appAccionJSON struct {
	appJSON
	Ejecutado bool   `json:"ejecutado"`
	URL       string `json:"url,omitempty"`
}

// appsDetenidasJSON es la salida de `apps detener --json`.
type appsDetenidasJSON struct {
	Detenidas     []appAccionJSON `json:"detenidas"`
	NoEncontradas []string        `json:"no_encontradas,omitempty"`
}

// appsIniciadasJSON es la salida de `apps iniciar --json`.
type appsIniciadasJSON struct {
	Iniciadas     []appAccionJSON `json:"iniciadas"`
	NoEncontradas []string        `json:"no_encontradas,omitempty"`
}

// registroJSON es un registro de `apps registros --json`.
type registroJSON struct {
	Fecha   string `json:"fecha"`
	Fuente  string `json:"fuente"`
	Mensaje string `json:"mensaje"`
}

// registrosSalidaJSON es la salida de `apps registros --json`.
type registrosSalidaJSON struct {
	Cuenta    string         `json:"cuenta"`
	App       string         `json:"app"`
	Funcion   string         `json:"funcion"`
	Registros []registroJSON `json:"registros"`
}

// appURLJSON es un item de `apps url --json`.
type appURLJSON struct {
	Cuenta  string   `json:"cuenta"`
	App     string   `json:"app"`
	ID      string   `json:"id"`
	URL     string   `json:"url"`
	URLs    []string `json:"urls"`
	Copiada bool     `json:"copiada"`
	Abierta bool     `json:"abierta"`
}

// Apps ejecuta el subcomando apps: listar, buscar, detener, iniciar,
// metricas, registros, url, abrir y guardia.
func Apps(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps <listar|buscar|detener|eliminar|iniciar|metricas|registros|url|abrir|guardia>")
		os.Exit(2)
	}
	switch args[0] {
	case "listar":
		appsListar(args[1:])
	case "buscar":
		appsBuscar(args[1:])
	case "detener":
		appsDetener(args[1:])
	case "eliminar":
		appsEliminar(args[1:])
	case "iniciar":
		appsIniciar(args[1:])
	case "metricas":
		appsMetricas(args[1:])
	case "registros":
		appsRegistros(args[1:])
	case "url":
		appsURL(args[1:])
	case "abrir":
		appsAbrir(args[1:])
	case "guardia":
		AppsGuardia(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: apps %s\n", args[0])
		os.Exit(2)
	}
}

// appsDeCuenta agrupa las apps de una cuenta y sus URLs web.
type appsDeCuenta struct {
	apps []modalapi.App
	urls map[string][]string
}

// listarAppsTodas consulta las apps de cada perfil, en paralelo, y
// resuelve las URLs web si se pide.
func listarAppsTodas(lista []cuentas.Perfil, conURL bool) []resultado[appsDeCuenta] {
	return enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) (appsDeCuenta, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return appsDeCuenta{}, err
		}
		defer cliente.Cerrar()
		apps, err := cliente.ListarApps(ctx)
		if err != nil {
			return appsDeCuenta{}, err
		}
		res := appsDeCuenta{apps: apps, urls: map[string][]string{}}
		if conURL {
			for _, app := range apps {
				if app.Estado == "deployed" || app.Estado == "detached" {
					res.urls[app.ID] = cliente.URLsWeb(ctx, app)
				}
			}
		}
		return res, nil
	})
}

// appsListar muestra todas las apps de todas las cuentas (o de una
// cuenta), con su estado y su URL web cuando la tiene. Con
// --activas, --con-tareas o --estado filtra; con --resumen solo da
// los conteos por cuenta.
func appsListar(args []string) {
	fs := flag.NewFlagSet("apps listar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "listar solo esta cuenta")
	autoFlag := fs.Bool("auto", false, "listar solo la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	conURL := fs.Bool("con-url", false, "resolver tambien la URL web de cada app (mas llamadas a la API)")
	filtro := registrarFiltrosApps(fs)
	resumen := fs.Bool("resumen", false, "solo conteos por cuenta: total, activas, con tareas y detenidas")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps listar [--cuenta NOMBRE] [--activas] [--con-tareas] [--estado ESTADO] [--resumen] [--con-url] [--json]")
		fmt.Fprintln(os.Stderr, "Todas las apps de todas las cuentas con su estado. Activa = deployed o detached; con tareas = contenedores corriendo ahora.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	filtro.estado = strings.ToLower(strings.TrimSpace(filtro.estado))

	lista := cuentasListado(*config, *cuenta, *autoFlag)
	resultados := listarAppsTodas(lista, *conURL)

	if *resumen {
		salida := []resumenAppsJSON{}
		for _, r := range resultados {
			if r.Error != nil {
				fmt.Fprintf(os.Stderr, "%-28s error: %v\n", r.Perfil.Nombre, r.Error)
				continue
			}
			item := resumenAppsJSON{Cuenta: r.Perfil.Nombre, Total: len(r.Valor.apps)}
			for _, app := range r.Valor.apps {
				if app.Activa() {
					item.Activas++
				}
				if app.Tareas > 0 {
					item.ConTareas++
				}
				if app.Estado == "stopped" {
					item.Detenidas++
				}
			}
			salida = append(salida, item)
		}
		if *enJSON {
			imprimirJSON(salida)
			return
		}
		fmt.Printf("%-28s %6s %8s %11s %10s\n", "CUENTA", "TOTAL", "ACTIVAS", "CON TAREAS", "DETENIDAS")
		for _, item := range salida {
			fmt.Printf("%-28s %6d %8d %11d %10d\n", item.Cuenta, item.Total, item.Activas, item.ConTareas, item.Detenidas)
		}
		return
	}

	if *enJSON {
		salida := []appJSON{}
		for _, r := range resultados {
			if r.Error != nil {
				fmt.Fprintf(os.Stderr, "%-28s error: %v\n", r.Perfil.Nombre, r.Error)
				continue
			}
			for _, app := range r.Valor.apps {
				if !filtro.pasa(app) {
					continue
				}
				salida = append(salida, appAJSON(r.Perfil.Nombre, app, r.Valor.urls[app.ID]))
			}
		}
		imprimirJSON(salida)
		return
	}

	fmt.Printf("%-28s %-32s %-24s %-11s %6s  %s\n", "CUENTA", "APP", "ID", "ESTADO", "TAREAS", "URL")
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		for _, app := range r.Valor.apps {
			if !filtro.pasa(app) {
				continue
			}
			url := strings.Join(r.Valor.urls[app.ID], " ")
			fmt.Printf("%-28s %-32s %-24s %-11s %6d  %s\n",
				r.Perfil.Nombre, app.Nombre, app.ID, app.Estado, app.Tareas, url)
		}
	}
}

// appsBuscar busca apps por nombre (o parte del nombre o del id) en todas
// las cuentas, sin saber en que cuenta esta cada una.
func appsBuscar(args []string) {
	fs := flag.NewFlagSet("apps buscar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "buscar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	conURL := fs.Bool("con-url", false, "resolver tambien la URL web de cada coincidencia")
	filtro := registrarFiltrosApps(fs)
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps buscar <texto> [--cuenta NOMBRE] [--activas] [--con-tareas] [--estado ESTADO] [--con-url] [--json]")
		fmt.Fprintln(os.Stderr, "Busca por nombre o id (coincidencia parcial, sin distinguir mayusculas) en todas las cuentas.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	filtro.estado = strings.ToLower(strings.TrimSpace(filtro.estado))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	texto := strings.ToLower(fs.Arg(0))

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}
	resultados := listarAppsTodas(lista, *conURL)
	encontradas := []appJSON{}
	for _, r := range resultados {
		if r.Error != nil {
			if *enJSON {
				fmt.Fprintf(os.Stderr, "%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			} else {
				fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			}
			continue
		}
		for _, app := range r.Valor.apps {
			if !strings.Contains(strings.ToLower(app.Nombre), texto) && !strings.Contains(strings.ToLower(app.ID), texto) {
				continue
			}
			if !filtro.pasa(app) {
				continue
			}
			encontradas = append(encontradas, appAJSON(r.Perfil.Nombre, app, r.Valor.urls[app.ID]))
		}
	}
	if *enJSON {
		imprimirJSON(encontradas)
		return
	}
	for _, e := range encontradas {
		url := strings.Join(e.URLs, " ")
		fmt.Printf("%-28s %-32s %-24s %-11s %6d  %s\n",
			e.Cuenta, e.App, e.ID, e.Estado, e.Tareas, url)
	}
	if len(encontradas) == 0 {
		fmt.Printf("No hay ninguna app que contenga %q.\n", fs.Arg(0))
	}
}

// objetivoApp es una app localizada para detener o iniciar.
type objetivoApp struct {
	perfil cuentas.Perfil
	app    modalapi.App
}

// localizarApps busca cada objetivo (id o nombre) en los perfiles dados.
// Devuelve los encontrados y los no encontrados.
func localizarApps(lista []cuentas.Perfil, objetivos []string) (encontrados []objetivoApp, noEncontrados []string) {
	ctx := context.Background()
	for _, objetivo := range objetivos {
		encontrado := false
		for _, p := range lista {
			cliente, err := cliente(ctx, p)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", p.Nombre, err)
				continue
			}
			app, err := cliente.BuscarApp(ctx, objetivo)
			cliente.Cerrar()
			if err != nil {
				continue
			}
			encontrados = append(encontrados, objetivoApp{perfil: p, app: app})
			encontrado = true
			break
		}
		if !encontrado {
			noEncontrados = append(noEncontrados, objetivo)
		}
	}
	return encontrados, noEncontrados
}

// appsEliminadasJSON es la salida de `apps eliminar --json`.
type appsEliminadasJSON struct {
	Eliminadas    []appAccionJSON `json:"eliminadas"`
	NoEncontradas []string        `json:"no_encontradas,omitempty"`
}

// appsEliminar elimina una o varias apps por id (o nombre). En Modal
// no hay borrado por API: es detenerlas de forma permanente, igual
// que delete_app en Python (alias de stop_app). Sin --si solo muestra
// lo que haria; con --si las elimina de verdad.
func appsEliminar(args []string) {
	appsDetenerOEliminar(args, true)
}

// appsDetener detiene una o varias apps por id (o nombre). Sin --si solo
// muestra lo que haria; con --si las detiene de verdad, tras listarlas
// todas juntas para confirmar una sola vez.
func appsDetener(args []string) {
	appsDetenerOEliminar(args, false)
}

// appsDetenerOEliminar es el cuerpo comun de apps detener y apps
// eliminar: solo cambia el verbo y, al eliminar, la accion es
// permanente (EliminarApp en vez de DetenerApp).
func appsDetenerOEliminar(args []string, eliminar bool) {
	verbo := "detener"
	verboPasado := "detenida"
	verboFuturo := "detendrían"
	verboHecho := "detuvo"
	confirmacion := "la detención"
	if eliminar {
		verbo = "eliminar"
		verboPasado = "eliminada"
		verboFuturo = "eliminarían"
		verboHecho = "eliminó"
		confirmacion = "la eliminación"
	}
	fs := flag.NewFlagSet("apps "+verbo, flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "buscar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	todas := fs.Bool("todas", false, "todas las apps (respeta --cuenta); sin nombres")
	si := fs.Bool("si", false, "confirmar "+confirmacion)
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "uso: modal-cuentas-go apps %s <id|nombre>... [--cuenta NOMBRE] [--si] [--json]\n", verbo)
		fmt.Fprintf(os.Stderr, "     modal-cuentas-go apps %s --todas [--cuenta NOMBRE] [--si] [--json]\n", verbo)
		fmt.Fprintf(os.Stderr, "Sin --si solo muestra las apps que se %s, sin tocar nada.\n", verboFuturo)
		if eliminar {
			fmt.Fprintln(os.Stderr, "Eliminar detiene la app de forma permanente: el CLI no tiene `app delete` y el borrado total es en el dashboard de Modal.")
		}
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() < 1 && !*todas {
		fs.Usage()
		os.Exit(2)
	}
	if *todas && fs.NArg() > 0 {
		salirError(fmt.Errorf("usa --todas o nombres, no los dos"))
	}

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}

	var encontrados []objetivoApp
	var noEncontrados []string
	if *todas {
		for _, r := range listarAppsTodas(lista, false) {
			if r.Error != nil {
				fmt.Fprintf(os.Stderr, "%-28s error: %v\n", r.Perfil.Nombre, r.Error)
				continue
			}
			for _, app := range r.Valor.apps {
				encontrados = append(encontrados, objetivoApp{perfil: r.Perfil, app: app})
			}
		}
	} else {
		encontrados, noEncontrados = localizarApps(lista, fs.Args())
	}
	accion := func(ctx context.Context, o objetivoApp) error {
		cliente, err := cliente(ctx, o.perfil)
		if err != nil {
			return err
		}
		defer cliente.Cerrar()
		if eliminar {
			_, err = cliente.EliminarApp(ctx, o.app.ID)
		} else {
			_, err = cliente.DetenerApp(ctx, o.app.ID)
		}
		return err
	}
	if *enJSON {
		items := []appAccionJSON{}
		for _, o := range encontrados {
			items = append(items, appAccionJSON{
				appJSON: appJSON{Cuenta: o.perfil.Nombre, App: o.app.Nombre, ID: o.app.ID, Estado: o.app.Estado, Tareas: o.app.Tareas, Funciones: o.app.Funciones},
			})
		}
		if len(encontrados) == 0 {
			if eliminar {
				imprimirJSON(appsEliminadasJSON{Eliminadas: items, NoEncontradas: noEncontrados})
			} else {
				imprimirJSON(appsDetenidasJSON{Detenidas: items, NoEncontradas: noEncontrados})
			}
			salirError(fmt.Errorf("no se encontro ninguna de las apps indicadas"))
		}
		if !*si {
			if eliminar {
				imprimirJSON(appsEliminadasJSON{Eliminadas: items, NoEncontradas: noEncontrados})
			} else {
				imprimirJSON(appsDetenidasJSON{Detenidas: items, NoEncontradas: noEncontrados})
			}
			return
		}
		ctx := context.Background()
		for i, o := range encontrados {
			if err := accion(ctx, o); err != nil {
				salirError(err)
			}
			items[i].Ejecutado = true
		}
		if eliminar {
			imprimirJSON(appsEliminadasJSON{Eliminadas: items, NoEncontradas: noEncontrados})
		} else {
			imprimirJSON(appsDetenidasJSON{Detenidas: items, NoEncontradas: noEncontrados})
		}
		return
	}
	for _, o := range encontrados {
		fmt.Printf("Cuenta %s: app %q (%s), estado %s, %d tareas en ejecucion.\n",
			o.perfil.Nombre, o.app.Nombre, o.app.ID, o.app.Estado, o.app.Tareas)
	}
	for _, n := range noEncontrados {
		fmt.Fprintf(os.Stderr, "no hay ninguna app con id o nombre %q\n", n)
	}
	if len(encontrados) == 0 {
		salirError(fmt.Errorf("no se encontro ninguna de las apps indicadas"))
	}
	if !*si {
		fmt.Printf("No se %s nada. Anade --si para %s de verdad.\n", verboHecho, verbo)
		return
	}
	ctx := context.Background()
	for _, o := range encontrados {
		if err := accion(ctx, o); err != nil {
			salirError(err)
		}
		fmt.Printf("App %q %s (cuenta %s).\n", o.app.Nombre, verboPasado, o.perfil.Nombre)
	}
}

// appsIniciar vuelve a desplegar la version detenida de una o varias apps
// (rollover). Sin --si solo muestra lo que haria; con --si lo ejecuta.
func appsIniciar(args []string) {
	fs := flag.NewFlagSet("apps iniciar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "buscar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	si := fs.Bool("si", false, "confirmar el inicio")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps iniciar <id|nombre>... [--cuenta NOMBRE] [--si] [--json]")
		fmt.Fprintln(os.Stderr, "Sin --si solo muestra las apps que se iniciarian, sin tocar nada.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}

	encontrados, noEncontrados := localizarApps(lista, fs.Args())
	if *enJSON {
		salida := appsIniciadasJSON{Iniciadas: []appAccionJSON{}, NoEncontradas: noEncontrados}
		for _, o := range encontrados {
			salida.Iniciadas = append(salida.Iniciadas, appAccionJSON{
				appJSON: appJSON{Cuenta: o.perfil.Nombre, App: o.app.Nombre, ID: o.app.ID, Estado: o.app.Estado, Tareas: o.app.Tareas, Funciones: o.app.Funciones},
			})
		}
		if len(encontrados) == 0 {
			imprimirJSON(salida)
			salirError(fmt.Errorf("no se encontro ninguna de las apps indicadas"))
		}
		if !*si {
			imprimirJSON(salida)
			return
		}
		ctx := context.Background()
		for i, o := range encontrados {
			cliente, err := cliente(ctx, o.perfil)
			if err != nil {
				salirError(err)
			}
			_, url, err := cliente.IniciarApp(ctx, o.app.ID)
			cliente.Cerrar()
			if err != nil {
				salirError(err)
			}
			salida.Iniciadas[i].Ejecutado = true
			salida.Iniciadas[i].URL = url
		}
		imprimirJSON(salida)
		return
	}
	for _, o := range encontrados {
		fmt.Printf("Cuenta %s: app %q (%s), estado %s.\n",
			o.perfil.Nombre, o.app.Nombre, o.app.ID, o.app.Estado)
	}
	for _, n := range noEncontrados {
		fmt.Fprintf(os.Stderr, "no hay ninguna app con id o nombre %q\n", n)
	}
	if len(encontrados) == 0 {
		salirError(fmt.Errorf("no se encontro ninguna de las apps indicadas"))
	}
	if !*si {
		fmt.Println("No se inicio nada. Anade --si para iniciarlas de verdad.")
		return
	}
	ctx := context.Background()
	for _, o := range encontrados {
		cliente, err := cliente(ctx, o.perfil)
		if err != nil {
			salirError(err)
		}
		_, url, err := cliente.IniciarApp(ctx, o.app.ID)
		cliente.Cerrar()
		if err != nil {
			salirError(err)
		}
		fmt.Printf("App %q iniciada (cuenta %s). URL: %s\n", o.app.Nombre, o.perfil.Nombre, url)
	}
}

// appsMetricas muestra las metricas de una app en una ventana de tiempo
// (por defecto, la ultima hora) con el SDK oficial (App.Stats).
func appsMetricas(args []string) {
	fs := flag.NewFlagSet("apps metricas", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "buscar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	horas := fs.Float64("horas", 1, "ventana de tiempo en horas hacia atras")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps metricas <id|nombre> [--cuenta NOMBRE] [--horas N] [--json]")
		fmt.Fprintln(os.Stderr, "Metricas de la app en la ventana indicada (llamadas, contenedores, peticiones).")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	objetivo := fs.Arg(0)

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}
	encontrados, _ := localizarApps(lista, []string{objetivo})
	if len(encontrados) == 0 {
		salirError(fmt.Errorf("no hay ninguna app con id o nombre %q", objetivo))
	}
	o := encontrados[0]
	desde := time.Now().Add(-time.Duration(*horas * float64(time.Hour)))
	ctx := context.Background()
	cliente, err := cliente(ctx, o.perfil)
	if err != nil {
		salirError(err)
	}
	defer cliente.Cerrar()
	app, stats, err := cliente.EstadisticasApp(ctx, o.app.ID, desde)
	if err != nil {
		salirError(err)
	}

	if *enJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(stats); err != nil {
			salirError(err)
		}
		return
	}
	fmt.Printf("Metricas de %q (cuenta %s), %s a %s:\n", app.Nombre, o.perfil.Nombre,
		stats.Since.Format("2006-01-02 15:04"), stats.Until.Format("2006-01-02 15:04"))
	fmt.Printf("  Funciones: %d llamadas (%d correctas, %d fallidas), %d contenedores (%d con error)\n",
		stats.Functions.Total.Calls.Total, stats.Functions.Total.Calls.Succeeded,
		stats.Functions.Total.Calls.Failed, stats.Functions.Total.Containers.Total,
		stats.Functions.Total.Containers.Errors)
	nombres := make([]string, 0, len(stats.Functions.ByName))
	for n := range stats.Functions.ByName {
		nombres = append(nombres, n)
	}
	sort.Strings(nombres)
	for _, n := range nombres {
		f := stats.Functions.ByName[n]
		fmt.Printf("    %-28s %d llamadas (%d correctas, %d fallidas), %d contenedores\n",
			n, f.Counts.Calls.Total, f.Counts.Calls.Succeeded, f.Counts.Calls.Failed, f.Counts.Containers.Total)
	}
	fmt.Printf("  Servidores: %d peticiones, %d contenedores\n",
		stats.Servers.Total.Requests.Total, stats.Servers.Total.Containers.Total)
	fmt.Printf("  Sandboxes: %d contenedores\n", stats.Sandboxes.Total)
	if stats.DeploymentCount != nil {
		fmt.Printf("  Despliegues en la ventana: %d\n", *stats.DeploymentCount)
	}
	fmt.Printf("  Estado actual: %s\n", app.Estado)
}

// appsRegistros muestra los registros de una funcion de la app.
func appsRegistros(args []string) {
	fs := flag.NewFlagSet("apps registros", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "buscar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	funcion := fs.String("funcion", "", "funcion de la que leer los registros (por defecto: la primera de la app)")
	limite := fs.Int("limite", 50, "maximo de lineas a mostrar")
	horas := fs.Float64("horas", 1, "horas hacia atras desde las que leer registros")
	seguir := fs.Bool("seguir", false, "seguir los registros en vivo (sondea cada 2 s; Ctrl+C para salir)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps registros <id|nombre> [--cuenta NOMBRE] [--funcion NOMBRE] [--limite N] [--horas N] [--seguir] [--json]")
		fmt.Fprintln(os.Stderr, "Registros de la funcion. Los registros de contenedores ya terminados pueden no estar disponibles.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	if *seguir && *enJSON {
		fs.Usage()
		fmt.Fprintln(os.Stderr, "error: usa --json o --seguir, no los dos")
		os.Exit(2)
	}
	objetivo := fs.Arg(0)

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}
	encontrados, _ := localizarApps(lista, []string{objetivo})
	if len(encontrados) == 0 {
		salirError(fmt.Errorf("no hay ninguna app con id o nombre %q", objetivo))
	}
	o := encontrados[0]
	desde := time.Now().Add(-time.Duration(*horas * float64(time.Hour)))
	ctx := context.Background()
	cliente, err := cliente(ctx, o.perfil)
	if err != nil {
		salirError(err)
	}
	defer cliente.Cerrar()
	if *seguir {
		seguirRegistros(ctx, cliente, o, *funcion, desde, *limite)
		return
	}
	app, nombreFuncion, registros, err := cliente.RegistrosApp(ctx, o.app.ID, *funcion, desde, *limite)
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		salida := registrosSalidaJSON{Cuenta: o.perfil.Nombre, App: app.Nombre, Funcion: nombreFuncion, Registros: []registroJSON{}}
		for _, r := range registros {
			salida.Registros = append(salida.Registros, registroJSON{Fecha: r.Fecha.Format(time.RFC3339), Fuente: r.Fuente, Mensaje: strings.TrimRight(r.Mensaje, "\n")})
		}
		imprimirJSON(salida)
		return
	}
	fmt.Printf("Registros de %q, funcion %q (cuenta %s), ultimas %d lineas:\n", app.Nombre, nombreFuncion, o.perfil.Nombre, len(registros))
	for _, r := range registros {
		fmt.Printf("%s %-7s %s\n", r.Fecha.Format("2006-01-02 15:04:05"), r.Fuente, strings.TrimRight(r.Mensaje, "\n"))
	}
	if len(registros) == 0 {
		fmt.Println("(sin registros en la ventana indicada)")
	}
}

// seguirRegistros sondea los registros cada 2 s e imprime solo los
// nuevos. Ctrl+C sale con código 0.
func seguirRegistros(ctx context.Context, cliente *modalapi.Cliente, o objetivoApp, funcion string, desde time.Time, limite int) {
	vistos := map[string]bool{}
	imprimir := func(registros []modalapi.Registro) {
		for _, r := range registros {
			clave := r.Fecha.Format(time.RFC3339Nano) + "|" + r.Fuente + "|" + r.Mensaje
			if vistos[clave] {
				continue
			}
			vistos[clave] = true
			fmt.Printf("%s %-7s %s\n", r.Fecha.Format("2006-01-02 15:04:05"), r.Fuente, strings.TrimRight(r.Mensaje, "\n"))
		}
	}
	app, nombreFuncion, registros, err := cliente.RegistrosApp(ctx, o.app.ID, funcion, desde, limite)
	if err != nil {
		salirError(err)
	}
	fmt.Printf("Siguiendo registros de %q, funcion %q (cuenta %s). Ctrl+C para salir.\n", app.Nombre, nombreFuncion, o.perfil.Nombre)
	imprimir(registros)

	salir := make(chan os.Signal, 1)
	signal.Notify(salir, os.Interrupt, syscall.SIGTERM)
	temporizador := time.NewTicker(2 * time.Second)
	defer temporizador.Stop()
	for {
		select {
		case <-salir:
			fmt.Println("\nFin del seguimiento.")
			return
		case <-temporizador.C:
			_, _, registros, err := cliente.RegistrosApp(ctx, o.app.ID, nombreFuncion, desde, limite)
			if err != nil {
				fmt.Fprintf(os.Stderr, "aviso: no se pudieron leer los registros: %v\n", err)
				continue
			}
			imprimir(registros)
		}
	}
}

// appsURL muestra la URL web de una app, y con --copiar la deja en el
// portapapeles (Windows: clip) o con --abrir la abre en el navegador.
func appsURL(args []string) {
	fs := flag.NewFlagSet("apps url", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "buscar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	copiar := fs.Bool("copiar", false, "copiar la URL al portapapeles")
	abrir := fs.Bool("abrir", false, "abrir la URL en el navegador")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps url <id|nombre> [--cuenta NOMBRE] [--copiar] [--abrir] [--json]")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	objetivo := fs.Arg(0)

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}
	resultados := listarAppsTodas(lista, true)
	salidas := []appURLJSON{}
	for _, r := range resultados {
		if r.Error != nil {
			continue
		}
		for _, app := range r.Valor.apps {
			if app.ID != objetivo && app.Nombre != objetivo {
				continue
			}
			urls := r.Valor.urls[app.ID]
			if len(urls) == 0 {
				salirError(fmt.Errorf("la app %q (cuenta %s) no tiene URL web", app.Nombre, r.Perfil.Nombre))
			}
			url := urls[0]
			s := appURLJSON{Cuenta: r.Perfil.Nombre, App: app.Nombre, ID: app.ID, URL: url, URLs: urls}
			if *copiar {
				cmd := exec.Command("clip")
				cmd.Stdin = strings.NewReader(url)
				if err := cmd.Run(); err != nil {
					salirError(fmt.Errorf("no se pudo copiar al portapapeles: %w", err))
				}
				s.Copiada = true
			}
			if *abrir {
				cmd := exec.Command("cmd", "/c", "start", "", url)
				if err := cmd.Run(); err != nil {
					salirError(fmt.Errorf("no se pudo abrir el navegador: %w", err))
				}
				s.Abierta = true
			}
			if *enJSON {
				salidas = append(salidas, s)
				continue
			}
			fmt.Printf("%s (cuenta %s, app %q)\n", url, r.Perfil.Nombre, app.Nombre)
			if len(urls) > 1 {
				for _, u := range urls[1:] {
					fmt.Println(u)
				}
			}
			if s.Copiada {
				fmt.Println("URL copiada al portapapeles.")
			}
			if s.Abierta {
				fmt.Println("URL abierta en el navegador.")
			}
			return
		}
	}
	if *enJSON {
		imprimirJSON(salidas)
	}
	salirError(fmt.Errorf("no hay ninguna app con id o nombre %q", objetivo))
}

// appsAbrir abre la URL web de una app en el navegador (atajo de
// `apps url --abrir`). Si no tiene URL web, error claro.
func appsAbrir(args []string) {
	fs := flag.NewFlagSet("apps abrir", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "buscar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps abrir <id|nombre> [--cuenta NOMBRE] [--auto] [--json]")
		fmt.Fprintln(os.Stderr, "Abre la URL web de la app en el navegador.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	objetivo := fs.Arg(0)

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}
	resultados := listarAppsTodas(lista, true)
	for _, r := range resultados {
		if r.Error != nil {
			continue
		}
		for _, app := range r.Valor.apps {
			if app.ID != objetivo && app.Nombre != objetivo {
				continue
			}
			urls := r.Valor.urls[app.ID]
			if len(urls) == 0 {
				salirError(fmt.Errorf("la app %q (cuenta %s) no tiene URL web", app.Nombre, r.Perfil.Nombre))
			}
			url := urls[0]
			if !navegador.Abrir(url) {
				salirError(fmt.Errorf("no se pudo abrir el navegador para %s", url))
			}
			if *enJSON {
				imprimirJSON(appURLJSON{Cuenta: r.Perfil.Nombre, App: app.Nombre, ID: app.ID, URL: url, URLs: urls, Abierta: true})
				return
			}
			fmt.Printf("URL abierta en el navegador: %s (cuenta %s, app %q)\n", url, r.Perfil.Nombre, app.Nombre)
			return
		}
	}
	salirError(fmt.Errorf("no hay ninguna app con id o nombre %q", objetivo))
}
