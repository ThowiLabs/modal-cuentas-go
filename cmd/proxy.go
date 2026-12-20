package cmd

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

// Proxy ejecuta el subcomando proxy: crear, listar y eliminar Proxy
// Tokens, la credencial para endpoints web con Proxy Auth (lo que el
// dashboard crea en Settings -> Proxy Tokens).
func Proxy(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proxy <crear|listar|eliminar>")
		os.Exit(2)
	}
	switch args[0] {
	case "crear":
		proxyCrear(args[1:])
	case "listar":
		proxyListar(args[1:])
	case "eliminar":
		proxyEliminar(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: proxy %s\n", args[0])
		os.Exit(2)
	}
}

type tokenProxyJSON struct {
	Cuenta    string `json:"cuenta"`
	Nombre    string `json:"nombre,omitempty"`
	ID        string `json:"id"`
	Creado    string `json:"creado,omitempty"`
	Secreto   string `json:"secreto,omitempty"`
	Ejecutado *bool  `json:"ejecutado,omitempty"`
}

func tokenProxyAJSON(cuenta string, t modalapi.TokenProxy) tokenProxyJSON {
	item := tokenProxyJSON{Cuenta: cuenta, Nombre: t.Nombre, ID: t.ID}
	if !t.Creado.IsZero() {
		item.Creado = t.Creado.Format("2006-01-02")
	}
	return item
}

func proxyCrear(args []string) {
	fs := flag.NewFlagSet("proxy crear", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "crear solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "crear solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proxy crear [nombre] [--cuenta NOMBRE] [--json]")
		fmt.Fprintln(os.Stderr, "Crea un Proxy Token sin alcance para endpoints con Proxy Auth. El secreto se muestra una sola vez: guardalo al momento.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	nombre := ""
	if fs.NArg() > 0 {
		nombre = fs.Arg(0)
	}
	perfil := cuentaUnica(*config, *cuenta, *autoFlag)
	ctx := context.Background()
	cliente, err := cliente(ctx, perfil)
	if err != nil {
		salirError(err)
	}
	defer cliente.Cerrar()
	token, secreto, err := cliente.CrearTokenProxy(ctx, nombre)
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		item := tokenProxyAJSON(perfil.Nombre, token)
		item.Secreto = secreto
		imprimirJSON(item)
		return
	}
	fmt.Printf("Token proxy creado en la cuenta %s.\n", perfil.Nombre)
	if token.Nombre != "" {
		fmt.Printf("  Nombre: %s\n", token.Nombre)
	}
	fmt.Printf("  Modal-Key:    %s\n", token.ID)
	fmt.Printf("  Modal-Secret: %s\n", secreto)
	fmt.Println("Guardalo ahora: el secreto no se puede volver a ver.")
}

func proxyListar(args []string) {
	fs := flag.NewFlagSet("proxy listar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "listar solo esta cuenta")
	autoFlag := fs.Bool("auto", false, "listar solo la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proxy listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Tokens proxy de cada cuenta. El secreto no se puede recuperar: solo se ve al crear el token.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista := cuentasListado(*config, *cuenta, *autoFlag)
	resultados := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) ([]modalapi.TokenProxy, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return nil, err
		}
		defer cliente.Cerrar()
		return cliente.ListarTokensProxy(ctx)
	})

	if *enJSON {
		salida := []tokenProxyJSON{}
		for _, r := range resultados {
			if r.Error != nil {
				fmt.Fprintf(os.Stderr, "%-28s error: %v\n", r.Perfil.Nombre, r.Error)
				continue
			}
			for _, t := range r.Valor {
				salida = append(salida, tokenProxyAJSON(r.Perfil.Nombre, t))
			}
		}
		imprimirJSON(salida)
		return
	}
	fmt.Printf("%-28s %-32s %-24s %s\n", "CUENTA", "NOMBRE", "ID", "CREADO")
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		if len(r.Valor) == 0 {
			fmt.Printf("%-28s (sin tokens proxy)\n", r.Perfil.Nombre)
			continue
		}
		for _, t := range r.Valor {
			nombre := t.Nombre
			if nombre == "" {
				nombre = "-"
			}
			creado := "-"
			if !t.Creado.IsZero() {
				creado = t.Creado.Format("2006-01-02")
			}
			fmt.Printf("%-28s %-32s %-24s %s\n", r.Perfil.Nombre, nombre, t.ID, creado)
		}
	}
}

func proxyEliminar(args []string) {
	fs := flag.NewFlagSet("proxy eliminar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "eliminar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "eliminar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	si := fs.Bool("si", false, "confirmar la eliminacion")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proxy eliminar <id|nombre> [--cuenta NOMBRE] [--si] [--json]")
		fmt.Fprintln(os.Stderr, "Sin --si solo muestra el token que se eliminaria, sin tocar nada. Al eliminarlo, lo que lo use deja de autenticarse.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	perfil := cuentaUnica(*config, *cuenta, *autoFlag)
	ctx := context.Background()
	cliente, err := cliente(ctx, perfil)
	if err != nil {
		salirError(err)
	}
	defer cliente.Cerrar()
	token, err := cliente.BuscarTokenProxy(ctx, fs.Arg(0))
	if err != nil {
		salirError(err)
	}
	if !*si {
		if *enJSON {
			item := tokenProxyAJSON(perfil.Nombre, token)
			no := false
			item.Ejecutado = &no
			imprimirJSON(item)
			return
		}
		fmt.Printf("Cuenta %s: token proxy %q (%s).\n", perfil.Nombre, token.Nombre, token.ID)
		fmt.Println("No se elimino nada. Anade --si para eliminar de verdad.")
		return
	}
	if _, err := cliente.EliminarTokenProxy(ctx, token.ID); err != nil {
		salirError(err)
	}
	if *enJSON {
		item := tokenProxyAJSON(perfil.Nombre, token)
		siEjecutado := true
		item.Ejecutado = &siEjecutado
		imprimirJSON(item)
		return
	}
	fmt.Printf("Token proxy %q (%s) eliminado (cuenta %s).\n", token.Nombre, token.ID, perfil.Nombre)
}
