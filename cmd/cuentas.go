package cmd

import (
	"flag"
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
)

// Cuentas ejecuta el subcomando cuentas: listar y agregar.
func Cuentas(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas <listar|agregar>")
		os.Exit(2)
	}
	switch args[0] {
	case "listar":
		cuentasListar(args[1:])
	case "agregar":
		cuentasAgregar(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: cuentas %s\n", args[0])
		os.Exit(2)
	}
}

func cuentasListar(args []string) {
	fs := flag.NewFlagSet("cuentas listar", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer (por defecto: MODAL_CONFIG_PATH, cuentas.toml junto al ejecutable o ~/.modal.toml)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas listar [--config RUTA]")
		fmt.Fprintln(os.Stderr, "Lista las cuentas del archivo de cuentas. Solo muestra nombres; nunca tokens.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	fmt.Printf("Cuentas (%d) en %s:\n", len(lista), ruta)
	fmt.Printf("%-28s %s\n", "CUENTA", "ACTIVA")
	for _, p := range lista {
		activa := ""
		if p.Activo {
			activa = "si"
		}
		fmt.Printf("%-28s %s\n", p.Nombre, activa)
	}
}

func cuentasAgregar(args []string) {
	fs := flag.NewFlagSet("cuentas agregar", flag.ExitOnError)
	tokenID := fs.String("token-id", "", "token id de Modal (obligatorio)")
	tokenSecret := fs.String("token-secret", "", "token secret de Modal (obligatorio)")
	activo := fs.Bool("activo", false, "marcar la cuenta como activa")
	forzar := fs.Bool("forzar", false, "sobrescribir la cuenta si ya existe")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--activo] [--forzar]")
		fmt.Fprintln(os.Stderr, "Guarda la cuenta en cuentas.toml junto al ejecutable (permiso 0600), como hace modal con ~/.modal.toml.")
		fmt.Fprintln(os.Stderr, "El token solo se guarda en ese archivo local; nunca se escribe en el repositorio ni en los registros.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 || *tokenID == "" || *tokenSecret == "" {
		fs.Usage()
		os.Exit(2)
	}
	ruta, err := cuentas.Agregar(fs.Arg(0), *tokenID, *tokenSecret, *activo, *forzar)
	if err != nil {
		salirError(err)
	}
	fmt.Printf("Cuenta %q guardada en %s\n", fs.Arg(0), ruta)
}
