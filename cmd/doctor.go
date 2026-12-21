// Doctor: revisa todo en una corrida (archivo de cuentas, permisos,
// tokens vivos, crédito por cuenta, contenedores corriendo,
// conectividad y versión). Solo avisa: no arregla nada.
package cmd

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

// revisionDoctor es una revisión del doctor.
type revisionDoctor struct {
	Nombre  string `json:"nombre"`
	Estado  string `json:"estado"` // ok, aviso, error
	Detalle string `json:"detalle"`
}

// doctorJSON es la salida de `doctor --json`.
type doctorJSON struct {
	Version    string           `json:"version"`
	Archivo    string           `json:"archivo,omitempty"`
	Revisiones []revisionDoctor `json:"revisiones"`
	Errores    int              `json:"errores"`
	Avisos     int              `json:"avisos"`
}

// revisarPermisos comprueba que el archivo de cuentas tenga permisos
// 0600. En Windows no aplica. Solo avisa, no arregla nada.
func revisarPermisos(ruta string) revisionDoctor {
	if runtime.GOOS == "windows" {
		return revisionDoctor{Nombre: "Permisos", Estado: "ok", Detalle: "en Windows los permisos Unix no aplican"}
	}
	info, err := os.Stat(ruta)
	if err != nil {
		return revisionDoctor{Nombre: "Permisos", Estado: "error", Detalle: fmt.Sprintf("no se pudo leer %s: %v", ruta, err)}
	}
	if info.Mode().Perm() == 0600 {
		return revisionDoctor{Nombre: "Permisos", Estado: "ok", Detalle: fmt.Sprintf("%s tiene permisos 0600", ruta)}
	}
	return revisionDoctor{Nombre: "Permisos", Estado: "aviso", Detalle: fmt.Sprintf("%s tiene permisos %04o, deberían ser 0600: chmod 600 %s", ruta, info.Mode().Perm(), ruta)}
}

// Doctor ejecuta el comando doctor.
func Doctor(args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a revisar")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go doctor [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Revisa el archivo de cuentas, sus permisos, los tokens, el crédito, los contenedores corriendo y la conectividad. Solo avisa, no arregla nada.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	var revisiones []revisionDoctor
	agregar := func(nombre, estado, detalle string) {
		revisiones = append(revisiones, revisionDoctor{Nombre: nombre, Estado: estado, Detalle: detalle})
	}

	// 1. Archivo de cuentas.
	ruta, descripcion, err := cuentas.ResolverToml(*config)
	var lista []cuentas.Perfil
	var presupuesto float64
	var limites cuentas.Limites
	if err != nil {
		agregar("Archivo de cuentas", "error", err.Error())
	} else {
		lista, presupuesto, err = cuentas.Cargar(ruta)
		if err != nil {
			agregar("Archivo de cuentas", "error", err.Error())
		} else if len(lista) == 0 {
			agregar("Archivo de cuentas", "error", fmt.Sprintf("%s no contiene ningún perfil con token_id y token_secret", ruta))
		} else {
			agregar("Archivo de cuentas", "ok", fmt.Sprintf("%s (%s, %d cuentas)", ruta, descripcion, len(lista)))
			limites, _ = cuentas.LeerLimites(ruta)
		}
	}

	// 2. Permisos del archivo (solo si se resolvió).
	if ruta != "" {
		rev := revisarPermisos(ruta)
		agregar(rev.Nombre, rev.Estado, rev.Detalle)
	}

	// 3-6. Tokens, crédito, contenedores y conectividad (libreria).
	for _, rev := range modalapi.RevisionesCuentas(context.Background(), lista, limites, presupuesto) {
		agregar(rev.Nombre, rev.Estado, rev.Detalle)
	}

	// 7. Versión.
	agregar("Versión", "ok", fmt.Sprintf("modal-cuentas-go %s", Version))

	errores, avisos := 0, 0
	for _, r := range revisiones {
		if r.Estado == "error" {
			errores++
		} else if r.Estado == "aviso" {
			avisos++
		}
	}
	if *enJSON {
		imprimirJSON(doctorJSON{Version: Version, Archivo: ruta, Revisiones: revisiones, Errores: errores, Avisos: avisos})
		if errores > 0 {
			os.Exit(1)
		}
		return
	}
	fmt.Printf("Doctor (archivo %s):\n", ruta)
	for _, r := range revisiones {
		estado := strings.ToUpper(r.Estado)
		fmt.Printf("  [%-5s] %s: %s\n", estado, r.Nombre, r.Detalle)
	}
	fmt.Printf("Errores: %d, avisos: %d\n", errores, avisos)
	if errores > 0 {
		os.Exit(1)
	}
}
