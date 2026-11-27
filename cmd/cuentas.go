package cmd

import (
	"flag"
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
)

// Cuentas ejecuta el subcomando cuentas: listar, agregar, activa y sin-uso.
func Cuentas(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas <listar|agregar|activa|sin-uso>")
		os.Exit(2)
	}
	switch args[0] {
	case "listar":
		cuentasListar(args[1:])
	case "agregar":
		cuentasAgregar(args[1:])
	case "activa":
		cuentasActiva(args[1:])
	case "sin-uso":
		cuentasSinUso(args[1:])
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

// cuentasActiva cambia la cuenta activa en el archivo de cuentas
// resuelto (--config, MODAL_CONFIG_PATH, cuentas.toml junto al ejecutable
// o ~/.modal.toml). Solo toca el campo active; los tokens quedan igual.
func cuentasActiva(args []string) {
	fs := flag.NewFlagSet("cuentas activa", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a modificar")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas activa <nombre> [--config RUTA]")
		fmt.Fprintln(os.Stderr, "Marca una cuenta como activa y quita la marca a las demas, en el archivo de cuentas resuelto.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	nombre := fs.Arg(0)
	_, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	if err := cuentas.EstablecerActiva(ruta, nombre); err != nil {
		salirError(err)
	}
	fmt.Printf("Cuenta activa: %q (en %s)\n", nombre, ruta)
}

// cuentasSinUso lista las cuentas sin gasto este mes (sin uso) o con el
// credito intacto (libre igual al presupuesto). Solo lectura contra la
// API real.
func cuentasSinUso(args []string) {
	fs := flag.NewFlagSet("cuentas sin-uso", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	presupuestoFlag := fs.Float64("presupuesto", 0, "presupuesto mensual por cuenta en dolares (por defecto: 30 o el de [presupuesto] del archivo de cuentas)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas sin-uso [--config RUTA] [--presupuesto USD]")
		fmt.Fprintln(os.Stderr, "Cuentas sin gasto este mes o con el credito intacto.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, presupuestoArchivo, _, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	presupuesto := presupuestoArchivo
	if *presupuestoFlag > 0 {
		presupuesto = *presupuestoFlag
	}
	resultados := resumenes(lista)
	fmt.Printf("%-28s %10s %10s  %s\n", "CUENTA", "GASTADO", "LIBRE", "ESTADO")
	encontradas := 0
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		libre := presupuesto - r.Valor.Gastado
		estado := ""
		switch {
		case r.Valor.Gastado == 0:
			estado = "sin uso (gasto cero)"
		case libre >= presupuesto:
			estado = "credito intacto"
		default:
			continue
		}
		encontradas++
		fmt.Printf("%-28s %10s %10s  %s\n", r.Perfil.Nombre, dinero(r.Valor.Gastado), dinero(libre), estado)
	}
	if encontradas == 0 {
		fmt.Println("Ninguna cuenta esta sin uso ni con el credito intacto.")
	}
}
