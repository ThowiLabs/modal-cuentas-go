package cmd

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
)

// parseMonto convierte un texto a importe en dolares. Sale con error si
// no es un numero valido mayor que cero.
func parseMonto(texto string) float64 {
	monto, err := strconv.ParseFloat(texto, 64)
	if err != nil || monto <= 0 {
		fmt.Fprintf(os.Stderr, "error: el monto %q no es un importe valido mayor que cero\n", texto)
		os.Exit(2)
	}
	return monto
}

// cuentaListaJSON es un item de `cuentas listar --json`.
type cuentaListaJSON struct {
	Cuenta string  `json:"cuenta"`
	Limite float64 `json:"limite"`
	Origen string  `json:"origen"`
	Activa bool    `json:"activa"`
}

// cuentaGuardadaJSON es la salida de `cuentas agregar --json`.
type cuentaGuardadaJSON struct {
	Cuenta  string `json:"cuenta"`
	Archivo string `json:"archivo"`
}

// cuentaActivaJSON es la salida de `cuentas activa --json`.
type cuentaActivaJSON struct {
	Cuenta  string `json:"cuenta"`
	Activa  bool   `json:"activa"`
	Archivo string `json:"archivo"`
}

// cuentaSinUsoJSON es un item de `cuentas sin-uso --json`.
type cuentaSinUsoJSON struct {
	Cuenta  string  `json:"cuenta"`
	Gastado float64 `json:"gastado"`
	Libre   float64 `json:"libre"`
	Estado  string  `json:"estado"`
	Error   string  `json:"error,omitempty"`
}

// limiteJSON es un item del listado de `cuentas limite --json`.
type limiteJSON struct {
	Cuenta string  `json:"cuenta"`
	Limite float64 `json:"limite"`
	Origen string  `json:"origen"`
}

// limitesListaJSON es la salida de `cuentas limite --json` sin argumentos.
type limitesListaJSON struct {
	PorDefecto float64      `json:"por_defecto"`
	Limites    []limiteJSON `json:"limites"`
}

// limiteFijadoJSON es la salida de `cuentas limite <cuenta> <monto>
// --json` y de `cuentas limite --todas <monto> --json`.
type limiteFijadoJSON struct {
	Cuenta  string  `json:"cuenta,omitempty"`
	Todas   bool    `json:"todas,omitempty"`
	Limite  float64 `json:"limite"`
	Cuentas int     `json:"cuentas,omitempty"`
	Archivo string  `json:"archivo"`
}

// Cuentas ejecuta el subcomando cuentas: listar, agregar, activa y sin-uso.
func Cuentas(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas <listar|agregar|activa|sin-uso|limite>")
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
	case "limite":
		cuentasLimite(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: cuentas %s\n", args[0])
		os.Exit(2)
	}
}

func cuentasListar(args []string) {
	fs := flag.NewFlagSet("cuentas listar", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer (por defecto: MODAL_CONFIG_PATH, cuentas.toml junto al ejecutable o ~/.modal.toml)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas listar [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Lista las cuentas del archivo de cuentas. Solo muestra nombres; nunca tokens.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	if *enJSON {
		salida := make([]cuentaListaJSON, 0, len(lista))
		for _, p := range lista {
			salida = append(salida, cuentaListaJSON{Cuenta: p.Nombre, Limite: limites.Para(p.Nombre), Origen: limites.Origen(p.Nombre), Activa: p.Activo})
		}
		imprimirJSON(salida)
		return
	}
	fmt.Printf("Cuentas (%d) en %s:\n", len(lista), ruta)
	fmt.Printf("%-28s %10s %s\n", "CUENTA", "LIMITE", "ACTIVA")
	for _, p := range lista {
		activa := ""
		if p.Activo {
			activa = "si"
		}
		fmt.Printf("%-28s %10s %s\n", p.Nombre, dinero(limites.Para(p.Nombre)), activa)
	}
}

func cuentasAgregar(args []string) {
	fs := flag.NewFlagSet("cuentas agregar", flag.ExitOnError)
	tokenID := fs.String("token-id", "", "token id de Modal (obligatorio)")
	tokenSecret := fs.String("token-secret", "", "token secret de Modal (obligatorio)")
	activo := fs.Bool("activo", false, "marcar la cuenta como activa")
	forzar := fs.Bool("forzar", false, "sobrescribir la cuenta si ya existe")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--activo] [--forzar] [--json]")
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
	if *enJSON {
		imprimirJSON(cuentaGuardadaJSON{Cuenta: fs.Arg(0), Archivo: ruta})
		return
	}
	fmt.Printf("Cuenta %q guardada en %s\n", fs.Arg(0), ruta)
}

// cuentasActiva cambia la cuenta activa en el archivo de cuentas
// resuelto (--config, MODAL_CONFIG_PATH, cuentas.toml junto al ejecutable
// o ~/.modal.toml). Solo toca el campo active; los tokens quedan igual.
func cuentasActiva(args []string) {
	fs := flag.NewFlagSet("cuentas activa", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a modificar")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas activa <nombre> [--config RUTA] [--json]")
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
	if *enJSON {
		imprimirJSON(cuentaActivaJSON{Cuenta: nombre, Activa: true, Archivo: ruta})
		return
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
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas sin-uso [--config RUTA] [--presupuesto USD] [--json]")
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
	encontradas := []cuentaSinUsoJSON{}
	for _, r := range resultados {
		if r.Error != nil {
			encontradas = append(encontradas, cuentaSinUsoJSON{Cuenta: r.Perfil.Nombre, Error: r.Error.Error()})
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
		encontradas = append(encontradas, cuentaSinUsoJSON{Cuenta: r.Perfil.Nombre, Gastado: r.Valor.Gastado, Libre: libre, Estado: estado})
	}
	sinUso := 0
	for _, e := range encontradas {
		if e.Estado != "" {
			sinUso++
		}
	}
	if *enJSON {
		imprimirJSON(encontradas)
		return
	}
	fmt.Printf("%-28s %10s %10s  %s\n", "CUENTA", "GASTADO", "LIBRE", "ESTADO")
	for _, e := range encontradas {
		if e.Error != "" {
			fmt.Printf("%-28s error: %v\n", e.Cuenta, e.Error)
			continue
		}
		if e.Estado == "" {
			continue
		}
		fmt.Printf("%-28s %10s %10s  %s\n", e.Cuenta, dinero(e.Gastado), dinero(e.Libre), e.Estado)
	}
	if sinUso == 0 {
		fmt.Println("Ninguna cuenta esta sin uso ni con el credito intacto.")
	}
}

// cuentasLimite gestiona el limite de gasto por cuenta, guardado en la
// tabla [limites] del archivo de cuentas:
//
//	cuentas limite <cuenta> <monto>   limite propio para una cuenta
//	cuentas limite --todas <monto>    el mismo limite para todas
//	                                (los limites propios pasan a
//	                                valer ese monto)
//	cuentas limite                    lista los limites actuales
//	                                con su origen (global o
//	                                especifico)
//
// El limite es un tope de gasto: lo usable de una cuenta es
// max(0, limite - gastado). El limite por defecto es $29. Sin
// argumentos solo lista; nunca toca los tokens.
func cuentasLimite(args []string) {
	fs := flag.NewFlagSet("cuentas limite", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a modificar")
	todas := fs.Bool("todas", false, "poner el mismo limite para todas las cuentas (los limites propios pasan a valer ese monto)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas limite <cuenta> <monto> [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go cuentas limite --todas <monto> [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go cuentas limite [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Limite de gasto por cuenta (tope: usable = limite - gastado, nunca negativo). Por defecto $29.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}

	// Sin argumentos: listar los limites actuales.
	if fs.NArg() == 0 && !*todas {
		limites, err := cuentas.LeerLimites(ruta)
		if err != nil {
			salirError(err)
		}
		if *enJSON {
			salida := limitesListaJSON{PorDefecto: limites.PorDefecto, Limites: []limiteJSON{}}
			for _, p := range lista {
				salida.Limites = append(salida.Limites, limiteJSON{Cuenta: p.Nombre, Limite: limites.Para(p.Nombre), Origen: limites.Origen(p.Nombre)})
			}
			imprimirJSON(salida)
			return
		}
		fmt.Printf("Limites de gasto en %s (por defecto %s):\n", ruta, dinero(limites.PorDefecto))
		fmt.Printf("%-28s %10s %s\n", "CUENTA", "LIMITE", "ORIGEN")
		for _, p := range lista {
			fmt.Printf("%-28s %10s %s\n", p.Nombre, dinero(limites.Para(p.Nombre)), limites.Origen(p.Nombre))
		}
		return
	}

	var monto float64
	if *todas {
		if fs.NArg() != 1 {
			fs.Usage()
			os.Exit(2)
		}
		monto = parseMonto(fs.Arg(0))
		if err := cuentas.EstablecerLimiteTodas(ruta, monto); err != nil {
			salirError(err)
		}
		if *enJSON {
			imprimirJSON(limiteFijadoJSON{Todas: true, Limite: monto, Cuentas: len(lista), Archivo: ruta})
			return
		}
		fmt.Printf("Limite de %s para todas las cuentas (%d) en %s.\n", dinero(monto), len(lista), ruta)
		return
	}

	if fs.NArg() != 2 {
		fs.Usage()
		os.Exit(2)
	}
	nombre := fs.Arg(0)
	if _, err := cuentas.Buscar(lista, nombre); err != nil {
		salirError(err)
	}
	monto = parseMonto(fs.Arg(1))
	if err := cuentas.EstablecerLimite(ruta, nombre, monto); err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(limiteFijadoJSON{Cuenta: nombre, Limite: monto, Archivo: ruta})
		return
	}
	fmt.Printf("Limite de %s para la cuenta %q en %s.\n", dinero(monto), nombre, ruta)
}
