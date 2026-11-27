package cmd

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/internal/modalapi"
)

// Apps ejecuta el subcomando apps: listar, detener e iniciar.
func Apps(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps <listar|detener|iniciar>")
		os.Exit(2)
	}
	switch args[0] {
	case "listar":
		appsListar(args[1:])
	case "detener":
		appsDetener(args[1:])
	case "iniciar":
		appsIniciar(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: apps %s\n", args[0])
		os.Exit(2)
	}
}

// appsListar muestra todas las apps de todas las cuentas (o de una cuenta),
// con su estado y su URL web cuando la tiene.
func appsListar(args []string) {
	fs := flag.NewFlagSet("apps listar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "listar solo esta cuenta")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	conURL := fs.Bool("con-url", false, "resolver tambien la URL web de cada app (mas llamadas a la API)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps listar [--cuenta NOMBRE] [--config RUTA] [--con-url]")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, _, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	lista, err = filtrarPerfiles(lista, *cuenta)
	if err != nil {
		salirError(err)
	}

	type appsDeCuenta struct {
		apps []modalapi.App
		urls map[string][]string
	}
	resultados := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) (appsDeCuenta, error) {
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
		if *conURL {
			for _, app := range apps {
				if app.Estado == "deployed" || app.Estado == "detached" {
					res.urls[app.ID] = cliente.URLsWeb(ctx, app)
				}
			}
		}
		return res, nil
	})

	fmt.Printf("%-28s %-32s %-24s %-11s %6s  %s\n", "CUENTA", "APP", "ID", "ESTADO", "TAREAS", "URL")
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		for _, app := range r.Valor.apps {
			url := strings.Join(r.Valor.urls[app.ID], " ")
			fmt.Printf("%-28s %-32s %-24s %-11s %6d  %s\n",
				r.Perfil.Nombre, app.Nombre, app.ID, app.Estado, app.Tareas, url)
		}
	}
}

// appsDetener detiene una app por id (o nombre). Sin --si solo muestra lo
// que haria; con --si la detiene de verdad.
func appsDetener(args []string) {
	fs := flag.NewFlagSet("apps detener", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	si := fs.Bool("si", false, "confirmar la detencion")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps detener <id|nombre> [--cuenta NOMBRE] [--si]")
		fmt.Fprintln(os.Stderr, "Sin --si solo muestra la app que se detendria, sin tocar nada.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	objetivo := fs.Arg(0)

	lista, _, _, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	lista, err = filtrarPerfiles(lista, *cuenta)
	if err != nil {
		salirError(err)
	}

	ctx := context.Background()
	for _, p := range lista {
		cliente, err := cliente(ctx, p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", p.Nombre, err)
			continue
		}
		app, err := cliente.BuscarApp(ctx, objetivo)
		if err != nil {
			cliente.Cerrar()
			continue
		}
		fmt.Printf("Cuenta %s: app %q (%s), estado %s, %d tareas en ejecucion.\n",
			p.Nombre, app.Nombre, app.ID, app.Estado, app.Tareas)
		if !*si {
			fmt.Println("No se detuvo nada. Anade --si para detenerla de verdad.")
			cliente.Cerrar()
			return
		}
		if _, err := cliente.DetenerApp(ctx, objetivo); err != nil {
			cliente.Cerrar()
			salirError(err)
		}
		fmt.Printf("App %q detenida.\n", app.Nombre)
		cliente.Cerrar()
		return
	}
	salirError(fmt.Errorf("no hay ninguna app con id o nombre %q", objetivo))
}

// appsIniciar vuelve a desplegar la version detenida de una app (rollover).
// Sin --si solo muestra lo que haria; con --si lo ejecuta de verdad.
func appsIniciar(args []string) {
	fs := flag.NewFlagSet("apps iniciar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "buscar solo en esta cuenta")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	si := fs.Bool("si", false, "confirmar el inicio")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go apps iniciar <id|nombre> [--cuenta NOMBRE] [--si]")
		fmt.Fprintln(os.Stderr, "Sin --si solo muestra la app que se iniciaria, sin tocar nada.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	objetivo := fs.Arg(0)

	lista, _, _, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	lista, err = filtrarPerfiles(lista, *cuenta)
	if err != nil {
		salirError(err)
	}

	ctx := context.Background()
	for _, p := range lista {
		cliente, err := cliente(ctx, p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", p.Nombre, err)
			continue
		}
		app, err := cliente.BuscarApp(ctx, objetivo)
		if err != nil {
			cliente.Cerrar()
			continue
		}
		fmt.Printf("Cuenta %s: app %q (%s), estado %s.\n", p.Nombre, app.Nombre, app.ID, app.Estado)
		if !*si {
			fmt.Println("No se inicio nada. Anade --si para iniciarla de verdad.")
			cliente.Cerrar()
			return
		}
		_, url, err := cliente.IniciarApp(ctx, objetivo)
		if err != nil {
			cliente.Cerrar()
			salirError(err)
		}
		fmt.Printf("App %q iniciada. URL: %s\n", app.Nombre, url)
		cliente.Cerrar()
		return
	}
	salirError(fmt.Errorf("no hay ninguna app con id o nombre %q", objetivo))
}
