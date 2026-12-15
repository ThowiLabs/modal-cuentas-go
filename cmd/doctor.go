// Doctor: revisa todo en una corrida (archivo de cuentas, permisos,
// tokens vivos, crédito por cuenta, contenedores corriendo,
// conectividad y versión). Solo avisa: no arregla nada.
package cmd

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/costos"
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

	// 3-5. Revisiones por cuenta (solo si hay perfiles).
	if len(lista) > 0 {
		// 3. Tokens vivos (InfoToken).
		resultadosToken := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) (*modalapi.InfoToken, error) {
			cliente, err := cliente(ctx, p)
			if err != nil {
				return nil, err
			}
			defer cliente.Cerrar()
			return cliente.InfoToken(ctx)
		})
		var fallos []string
		for _, r := range resultadosToken {
			if r.Error != nil {
				fallos = append(fallos, fmt.Sprintf("%s: %v", r.Perfil.Nombre, r.Error))
			}
		}
		if len(fallos) == 0 {
			agregar("Tokens", "ok", fmt.Sprintf("%d cuentas con token vivo", len(lista)))
		} else {
			agregar("Tokens", "error", fmt.Sprintf("%d de %d tokens fallan: %s", len(fallos), len(lista), strings.Join(fallos, "; ")))
		}

		// 4. Crédito por cuenta.
		resultadosCredito := resumenes(lista)
		var sinUsable []string
		var fallosCredito []string
		var gastadoTotal, usableTotal float64
		for _, r := range resultadosCredito {
			if r.Error != nil {
				fallosCredito = append(fallosCredito, fmt.Sprintf("%s: %v", r.Perfil.Nombre, r.Error))
				continue
			}
			usable := costos.UsableConLimite(r.Valor.Gastado, limites.Para(r.Perfil.Nombre))
			gastadoTotal += r.Valor.Gastado
			usableTotal += usable
			if usable == 0 {
				sinUsable = append(sinUsable, r.Perfil.Nombre)
			}
		}
		detalleCredito := fmt.Sprintf("%d cuentas, gastado %s, usable %s (presupuesto %s por cuenta)", len(lista), dinero(gastadoTotal), dinero(usableTotal), dinero(presupuesto))
		switch {
		case len(fallosCredito) > 0:
			agregar("Crédito", "error", detalleCredito+"; sin consultar: "+strings.Join(fallosCredito, "; "))
		case len(sinUsable) > 0:
			agregar("Crédito", "aviso", detalleCredito+"; sin crédito usable: "+strings.Join(sinUsable, ", "))
		default:
			agregar("Crédito", "ok", detalleCredito)
		}

		// 5. Contenedores corriendo (apps con Tareas > 0).
		resultadosApps := listarAppsTodas(lista, false)
		var corriendo []string
		var fallosApps []string
		nTareas := 0
		for _, r := range resultadosApps {
			if r.Error != nil {
				fallosApps = append(fallosApps, fmt.Sprintf("%s: %v", r.Perfil.Nombre, r.Error))
				continue
			}
			for _, app := range r.Valor.apps {
				if app.Tareas > 0 {
					nTareas += int(app.Tareas)
					corriendo = append(corriendo, fmt.Sprintf("%s/%s (%d tareas)", r.Perfil.Nombre, app.Nombre, app.Tareas))
				}
			}
		}
		switch {
		case len(fallosApps) > 0:
			agregar("Contenedores", "error", "no se pudieron listar las apps: "+strings.Join(fallosApps, "; "))
		case len(corriendo) > 0:
			sort.Strings(corriendo)
			agregar("Contenedores", "aviso", fmt.Sprintf("%d tareas corriendo en %d apps: %s", nTareas, len(corriendo), strings.Join(corriendo, ", ")))
		default:
			agregar("Contenedores", "ok", "ninguna tarea corriendo")
		}
	}

	// 6. Conectividad.
	conn, err := net.DialTimeout("tcp", "api.modal.com:443", 5*time.Second)
	if err != nil {
		agregar("Conectividad", "error", fmt.Sprintf("no se pudo conectar a api.modal.com:443: %v", err))
	} else {
		conn.Close()
		agregar("Conectividad", "ok", "api.modal.com:443 responde")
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
