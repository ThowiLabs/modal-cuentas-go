package cmd

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

// Secretos ejecuta el subcomando secretos: crear (importando un .env
// o con pares CLAVE=VALOR), listar, actualizar y eliminar Modal
// Secrets, como `modal secret` del CLI de Python.
func Secretos(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go secretos <crear|listar|actualizar|eliminar>")
		os.Exit(2)
	}
	switch args[0] {
	case "crear":
		secretosCrear(args[1:])
	case "listar":
		secretosListar(args[1:])
	case "actualizar":
		secretosActualizar(args[1:])
	case "eliminar":
		secretosEliminar(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: secretos %s\n", args[0])
		os.Exit(2)
	}
}

// cuentaUnica resuelve el archivo de cuentas y elige UNA cuenta con
// el resolvedor compartido (--cuenta > --auto > modo auto > activa >
// unica > selector). costo 0: estas operaciones no gastan credito.
func cuentaUnica(config, cuenta string, auto bool) cuentas.Perfil {
	lista, _, ruta, err := perfiles(config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	perfil, err := resolverCuentaUnica(lista, ruta, limites, opcionesCuenta{cuenta: cuenta, auto: auto}, 0)
	if err != nil {
		salirError(err)
	}
	return perfil
}

// cuentasListado resuelve las cuentas de un listado: todas, salvo que
// --cuenta o --auto estrechen a una (listar no gasta).
func cuentasListado(config, cuenta string, auto bool) []cuentas.Perfil {
	lista, _, ruta, err := perfiles(config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: cuenta, auto: auto}, 0)
	if err != nil {
		salirError(err)
	}
	return lista
}

// valoresSecreto junta los valores de un .env (--desde-env) con los
// pares CLAVE=VALOR posicionales; los pares ganan sobre el archivo.
func valoresSecreto(desdeEnv string, pares []string) map[string]string {
	valores := map[string]string{}
	if desdeEnv != "" {
		delArchivo, _, err := modalapi.LeerDotenv(desdeEnv)
		if err != nil {
			salirError(err)
		}
		for clave, valor := range delArchivo {
			valores[clave] = valor
		}
	}
	for _, par := range pares {
		clave, valor, ok := strings.Cut(par, "=")
		if !ok || strings.TrimSpace(clave) == "" {
			salirError(fmt.Errorf("par no valido %q: se espera CLAVE=VALOR", par))
		}
		valores[strings.TrimSpace(clave)] = valor
	}
	return valores
}

// clavesDe devuelve las claves de un mapa, ordenadas.
func clavesDe(valores map[string]string) []string {
	claves := make([]string, 0, len(valores))
	for clave := range valores {
		claves = append(claves, clave)
	}
	sort.Strings(claves)
	return claves
}

type secretoJSON struct {
	Cuenta    string   `json:"cuenta"`
	Secreto   string   `json:"secreto"`
	ID        string   `json:"id"`
	Claves    []string `json:"claves"`
	Creado    string   `json:"creado,omitempty"`
	Ejecutado *bool    `json:"ejecutado,omitempty"`
}

func secretoAJSON(cuenta string, s modalapi.Secreto) secretoJSON {
	item := secretoJSON{Cuenta: cuenta, Secreto: s.Nombre, ID: s.ID, Claves: s.Claves}
	if item.Claves == nil {
		item.Claves = []string{}
	}
	if !s.Creado.IsZero() {
		item.Creado = s.Creado.Format("2006-01-02")
	}
	return item
}

func secretosCrear(args []string) {
	fs := flag.NewFlagSet("secretos crear", flag.ExitOnError)
	desdeEnv := fs.String("desde-env", "", "importar los valores de este archivo .env")
	sobrescribir := fs.Bool("sobrescribir", false, "reemplazar los valores si el secreto ya existe")
	cuenta := fs.String("cuenta", "", "crear solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "crear solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go secretos crear <nombre> [--desde-env RUTA] [--cuenta NOMBRE] [--sobrescribir] [--json] [CLAVE=VALOR...]")
		fmt.Fprintln(os.Stderr, "Crea un Modal Secret importando un .env y/o pares CLAVE=VALOR (los pares ganan). Sin --sobrescribir falla si ya existe. Los valores nunca se imprimen.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	nombre := fs.Arg(0)
	valores := valoresSecreto(*desdeEnv, fs.Args()[1:])
	if len(valores) == 0 {
		salirError(fmt.Errorf("nada que guardar: pasa --desde-env RUTA o pares CLAVE=VALOR"))
	}
	perfil := cuentaUnica(*config, *cuenta, *autoFlag)
	ctx := context.Background()
	cliente, err := cliente(ctx, perfil)
	if err != nil {
		salirError(err)
	}
	defer cliente.Cerrar()
	secreto, err := cliente.CrearSecreto(ctx, nombre, valores, *sobrescribir)
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(secretoAJSON(perfil.Nombre, secreto))
		return
	}
	fmt.Printf("Secreto %q creado en la cuenta %s (%s) con %d claves: %s.\n",
		secreto.Nombre, perfil.Nombre, secreto.ID, len(secreto.Claves), strings.Join(secreto.Claves, ", "))
}

func secretosListar(args []string) {
	fs := flag.NewFlagSet("secretos listar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "listar solo esta cuenta")
	autoFlag := fs.Bool("auto", false, "listar solo la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go secretos listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Secretos de cada cuenta: nombre, id y nombres de claves. Los valores nunca salen de Modal.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista := cuentasListado(*config, *cuenta, *autoFlag)
	resultados := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) ([]modalapi.Secreto, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return nil, err
		}
		defer cliente.Cerrar()
		return cliente.ListarSecretos(ctx)
	})

	if *enJSON {
		salida := []secretoJSON{}
		for _, r := range resultados {
			if r.Error != nil {
				fmt.Fprintf(os.Stderr, "%-28s error: %v\n", r.Perfil.Nombre, r.Error)
				continue
			}
			for _, s := range r.Valor {
				salida = append(salida, secretoAJSON(r.Perfil.Nombre, s))
			}
		}
		imprimirJSON(salida)
		return
	}
	fmt.Printf("%-28s %-32s %-24s %-12s %s\n", "CUENTA", "SECRETO", "ID", "CREADO", "CLAVES")
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		if len(r.Valor) == 0 {
			fmt.Printf("%-28s (sin secretos)\n", r.Perfil.Nombre)
			continue
		}
		for _, s := range r.Valor {
			creado := "-"
			if !s.Creado.IsZero() {
				creado = s.Creado.Format("2006-01-02")
			}
			fmt.Printf("%-28s %-32s %-24s %-12s %s\n", r.Perfil.Nombre, s.Nombre, s.ID, creado, strings.Join(s.Claves, ", "))
		}
	}
}

// listaRepetible es un flag que se puede repetir: --borrar A --borrar B.
type listaRepetible []string

func (l *listaRepetible) String() string { return strings.Join(*l, ",") }
func (l *listaRepetible) Set(v string) error {
	*l = append(*l, v)
	return nil
}

func secretosActualizar(args []string) {
	fs := flag.NewFlagSet("secretos actualizar", flag.ExitOnError)
	desdeEnv := fs.String("desde-env", "", "importar los valores de este archivo .env")
	var borrar listaRepetible
	fs.Var(&borrar, "borrar", "borrar esta clave del secreto (repetible)")
	cuenta := fs.String("cuenta", "", "actualizar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "actualizar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go secretos actualizar <nombre> [--desde-env RUTA] [--borrar CLAVE] [--cuenta NOMBRE] [--json] [CLAVE=VALOR...]")
		fmt.Fprintln(os.Stderr, "Pone o cambia claves de un secreto existente y borra las indicadas con --borrar. Las demas claves quedan como estan.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	nombre := fs.Arg(0)
	valores := valoresSecreto(*desdeEnv, fs.Args()[1:])
	if len(valores) == 0 && len(borrar) == 0 {
		salirError(fmt.Errorf("nada que actualizar: pasa --desde-env, pares CLAVE=VALOR o --borrar CLAVE"))
	}
	perfil := cuentaUnica(*config, *cuenta, *autoFlag)
	ctx := context.Background()
	cliente, err := cliente(ctx, perfil)
	if err != nil {
		salirError(err)
	}
	defer cliente.Cerrar()
	secreto, err := cliente.ActualizarSecreto(ctx, nombre, valores, borrar)
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(secretoAJSON(perfil.Nombre, secreto))
		return
	}
	fmt.Printf("Secreto %q actualizado en la cuenta %s. Claves ahora: %s.\n",
		secreto.Nombre, perfil.Nombre, strings.Join(secreto.Claves, ", "))
}

func secretosEliminar(args []string) {
	fs := flag.NewFlagSet("secretos eliminar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "eliminar solo en esta cuenta")
	autoFlag := fs.Bool("auto", false, "eliminar solo en la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	si := fs.Bool("si", false, "confirmar la eliminacion")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go secretos eliminar <nombre> [--cuenta NOMBRE] [--si] [--json]")
		fmt.Fprintln(os.Stderr, "Sin --si solo muestra el secreto que se eliminaria, sin tocar nada.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	nombre := fs.Arg(0)
	perfil := cuentaUnica(*config, *cuenta, *autoFlag)
	ctx := context.Background()
	cliente, err := cliente(ctx, perfil)
	if err != nil {
		salirError(err)
	}
	defer cliente.Cerrar()
	secreto, err := cliente.BuscarSecreto(ctx, nombre)
	if err != nil {
		salirError(err)
	}
	if !*si {
		if *enJSON {
			item := secretoAJSON(perfil.Nombre, secreto)
			no := false
			item.Ejecutado = &no
			imprimirJSON(item)
			return
		}
		fmt.Printf("Cuenta %s: secreto %q (%s) con claves %s.\n", perfil.Nombre, secreto.Nombre, secreto.ID, strings.Join(secreto.Claves, ", "))
		fmt.Println("No se elimino nada. Anade --si para eliminar de verdad.")
		return
	}
	if _, err := cliente.EliminarSecreto(ctx, secreto.ID); err != nil {
		salirError(err)
	}
	if *enJSON {
		item := secretoAJSON(perfil.Nombre, secreto)
		siEjecutado := true
		item.Ejecutado = &siEjecutado
		imprimirJSON(item)
		return
	}
	fmt.Printf("Secreto %q eliminado (cuenta %s).\n", secreto.Nombre, perfil.Nombre)
}
