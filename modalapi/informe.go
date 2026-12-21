package modalapi

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
)

// Revision es un chequeo del doctor: nombre, estado (ok, aviso o
// error) y detalle legible.
type Revision struct {
	Nombre  string `json:"nombre"`
	Estado  string `json:"estado"`
	Detalle string `json:"detalle"`
}

// RevisionesCuentas son los chequeos del doctor que no dependen de
// archivos: tokens vivos, credito por cuenta, contenedores
// corriendo y conectividad con la API. presupuesto es el credito
// mensual por cuenta que se muestra en el detalle (0 = el de por
// defecto). El CLI anade encima archivo, permisos y version.
func RevisionesCuentas(ctx context.Context, perfiles []cuentas.Perfil, limites cuentas.Limites, presupuesto float64) []Revision {
	if presupuesto <= 0 {
		presupuesto = cuentas.PresupuestoMensualPorDefecto
	}
	var revisiones []Revision
	agregar := func(nombre, estado, detalle string) {
		revisiones = append(revisiones, Revision{Nombre: nombre, Estado: estado, Detalle: detalle})
	}

	if len(perfiles) > 0 {
		// Tokens vivos.
		var fallos []string
		for _, r := range VerificarCuentas(ctx, perfiles) {
			if r.Error != nil {
				fallos = append(fallos, fmt.Sprintf("%s: %v", r.Cuenta, r.Error))
			}
		}
		if len(fallos) == 0 {
			agregar("Tokens", "ok", fmt.Sprintf("%d cuentas con token vivo", len(perfiles)))
		} else {
			agregar("Tokens", "error", fmt.Sprintf("%d de %d tokens fallan: %s", len(fallos), len(perfiles), strings.Join(fallos, "; ")))
		}

		// Credito por cuenta.
		var sinUsable, fallosCredito []string
		var gastadoTotal, usableTotal float64
		for _, c := range CreditoDeCuentas(ctx, perfiles, limites) {
			if c.Error != nil {
				fallosCredito = append(fallosCredito, fmt.Sprintf("%s: %v", c.Cuenta, c.Error))
				continue
			}
			gastadoTotal += c.Resumen.Gastado
			usableTotal += c.Usable
			if c.Usable == 0 {
				sinUsable = append(sinUsable, c.Cuenta)
			}
		}
		detalle := fmt.Sprintf("%d cuentas, gastado $%.2f, usable $%.2f (presupuesto $%.2f por cuenta)",
			len(perfiles), gastadoTotal, usableTotal, presupuesto)
		switch {
		case len(fallosCredito) > 0:
			agregar("Crédito", "error", detalle+"; sin consultar: "+strings.Join(fallosCredito, "; "))
		case len(sinUsable) > 0:
			agregar("Crédito", "aviso", detalle+"; sin crédito usable: "+strings.Join(sinUsable, ", "))
		default:
			agregar("Crédito", "ok", detalle)
		}

		// Contenedores corriendo.
		corriendo, fallosApps := TareasCorriendo(ctx, perfiles)
		switch {
		case len(fallosApps) > 0:
			var fallos []string
			for _, f := range fallosApps {
				fallos = append(fallos, fmt.Sprintf("%s: %v", f.Cuenta, f.Error))
			}
			agregar("Contenedores", "error", "no se pudieron listar las apps: "+strings.Join(fallos, "; "))
		case len(corriendo) > 0:
			nTareas := 0
			var detalle []string
			for _, t := range corriendo {
				nTareas += int(t.Tareas)
				detalle = append(detalle, fmt.Sprintf("%s/%s (%d tareas)", t.Cuenta, t.App, t.Tareas))
			}
			sort.Strings(detalle)
			agregar("Contenedores", "aviso", fmt.Sprintf("%d tareas corriendo en %d apps: %s", nTareas, len(corriendo), strings.Join(detalle, ", ")))
		default:
			agregar("Contenedores", "ok", "ninguna tarea corriendo")
		}
	}

	// Conectividad.
	conn, err := net.DialTimeout("tcp", "api.modal.com:443", 5*time.Second)
	if err != nil {
		agregar("Conectividad", "error", fmt.Sprintf("no se pudo conectar a api.modal.com:443: %v", err))
	} else {
		conn.Close()
		agregar("Conectividad", "ok", "api.modal.com:443 responde")
	}
	return revisiones
}

// InformeCuenta es el informe completo de una cuenta: credito, apps
// y (si se piden) sus URLs web. Es lo que exporta `reporte`.
type InformeCuenta struct {
	Cuenta  string
	Credito CreditoCuenta
	Apps    []App
	URLs    map[string][]string // por id de app, solo con conURL
	Error   error               // error al listar apps
}

// Informe junta credito y apps de varias cuentas en paralelo.
func Informe(ctx context.Context, perfiles []cuentas.Perfil, limites cuentas.Limites, conURL bool) []InformeCuenta {
	creditos := CreditoDeCuentas(ctx, perfiles, limites)
	porCuenta := map[string]*InformeCuenta{}
	salida := make([]InformeCuenta, 0, len(perfiles))
	for _, c := range creditos {
		salida = append(salida, InformeCuenta{Cuenta: c.Cuenta, Credito: c, URLs: map[string][]string{}})
	}
	for i := range salida {
		porCuenta[salida[i].Cuenta] = &salida[i]
	}
	for _, r := range ListarAppsDeCuentas(ctx, perfiles) {
		item := porCuenta[r.Cuenta]
		if item == nil {
			continue
		}
		item.Apps = r.Apps
		item.Error = r.Error
	}
	if conURL {
		for _, perfil := range perfiles {
			item := porCuenta[perfil.Nombre]
			if item == nil || item.Error != nil {
				continue
			}
			cliente, err := Nuevo(ctx, perfil)
			if err != nil {
				continue
			}
			for _, app := range item.Apps {
				if app.Activa() {
					item.URLs[app.ID] = cliente.URLsWeb(ctx, app)
				}
			}
			cliente.Cerrar()
		}
	}
	sort.Slice(salida, func(i, j int) bool { return salida[i].Cuenta < salida[j].Cuenta })
	return salida
}
