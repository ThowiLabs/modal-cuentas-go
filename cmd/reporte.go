package cmd

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/internal/costos"
	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/internal/modalapi"
)

// reporteJSON es la salida de `reporte --formato json`. Nunca incluye
// tokens ni secretos.
type reporteJSON struct {
	Generado time.Time `json:"generado"`
	Cuentas  []struct {
		Cuenta      string  `json:"cuenta"`
		Activa      bool    `json:"activa"`
		Gastado     float64 `json:"gastado"`
		Libre       float64 `json:"libre"`
		Limite      float64 `json:"limite"`
		Usable      float64 `json:"usable"`
		Presupuesto float64 `json:"presupuesto"`
		Error       string  `json:"error,omitempty"`
	} `json:"cuentas"`
	Totales struct {
		Gastado float64 `json:"gastado"`
		Libre   float64 `json:"libre"`
		Limite  float64 `json:"limite"`
		Usable  float64 `json:"usable"`
	} `json:"totales"`
	Proyecciones []struct {
		GPU   string  `json:"gpu"`
		Horas float64 `json:"horas"`
	} `json:"proyecciones_horas"`
	Apps []struct {
		Cuenta string `json:"cuenta"`
		App    string `json:"app"`
		ID     string `json:"id"`
		Estado string `json:"estado"`
		Tareas int32  `json:"tareas"`
		URL    string `json:"url,omitempty"`
	} `json:"apps"`
	Volumenes []struct {
		Cuenta string `json:"cuenta"`
		Nombre string `json:"nombre"`
		ID     string `json:"id"`
		Creado string `json:"creado"`
	} `json:"volumenes"`
}

// Reporte exporta un informe de todas las cuentas a JSON o CSV: credito
// por cuenta, totales con el limite de cada cuenta, proyeccion de horas
// por GPU, apps y volumenes. Por defecto lo escribe en la salida estandar;
// con --salida lo guarda en un archivo.
func Reporte(args []string) {
	fs := flag.NewFlagSet("reporte", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	formato := fs.String("formato", "json", "formato del informe: json o csv")
	salida := fs.String("salida", "", "archivo donde guardar el informe (por defecto: salida estandar)")
	conURL := fs.Bool("con-url", false, "resolver tambien las URLs web de las apps (mas llamadas a la API)")
	presupuestoFlag := fs.Float64("presupuesto", 0, "presupuesto mensual por cuenta en dolares")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go reporte [--config RUTA] [--formato json|csv] [--salida RUTA] [--con-url] [--presupuesto USD]")
		fmt.Fprintln(os.Stderr, "Exporta el informe de credito, apps y volumenes de todas las cuentas. Nunca incluye tokens.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if *formato != "json" && *formato != "csv" {
		fs.Usage()
		os.Exit(2)
	}

	lista, presupuestoArchivo, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	presupuesto := presupuestoArchivo
	if *presupuestoFlag > 0 {
		presupuesto = *presupuestoFlag
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}

	resumen := resumenes(lista)
	apps := listarAppsTodas(lista, *conURL)
	vols := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) ([]modalapi.Volumen, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return nil, err
		}
		defer cliente.Cerrar()
		return cliente.ListarVolumenes(ctx)
	})

	// Armar el informe en memoria (estructura comun para JSON y CSV).
	rep := reporteJSON{Generado: time.Now()}
	for _, r := range resumen {
		item := struct {
			Cuenta      string  `json:"cuenta"`
			Activa      bool    `json:"activa"`
			Gastado     float64 `json:"gastado"`
			Libre       float64 `json:"libre"`
			Limite      float64 `json:"limite"`
			Usable      float64 `json:"usable"`
			Presupuesto float64 `json:"presupuesto"`
			Error       string  `json:"error,omitempty"`
		}{Cuenta: r.Perfil.Nombre, Activa: r.Perfil.Activo, Presupuesto: presupuesto}
		if r.Error != nil {
			item.Error = r.Error.Error()
		} else {
			item.Gastado = r.Valor.Gastado
			item.Libre = presupuesto - r.Valor.Gastado
			item.Limite = limites.Para(r.Perfil.Nombre)
			item.Usable = costos.UsableConLimite(r.Valor.Gastado, item.Limite)
			rep.Totales.Gastado += item.Gastado
			rep.Totales.Libre += item.Libre
			rep.Totales.Limite += item.Limite
			rep.Totales.Usable += item.Usable
		}
		rep.Cuentas = append(rep.Cuentas, item)
	}
	for _, p := range costos.Proyecciones(rep.Totales.Usable) {
		rep.Proyecciones = append(rep.Proyecciones, struct {
			GPU   string  `json:"gpu"`
			Horas float64 `json:"horas"`
		}{GPU: p.GPU, Horas: p.Horas})
	}
	for _, r := range apps {
		if r.Error != nil {
			continue
		}
		for _, app := range r.Valor.apps {
			rep.Apps = append(rep.Apps, struct {
				Cuenta string `json:"cuenta"`
				App    string `json:"app"`
				ID     string `json:"id"`
				Estado string `json:"estado"`
				Tareas int32  `json:"tareas"`
				URL    string `json:"url,omitempty"`
			}{Cuenta: r.Perfil.Nombre, App: app.Nombre, ID: app.ID, Estado: app.Estado, Tareas: app.Tareas, URL: primeroURL(r.Valor.urls[app.ID])})
		}
	}
	sort.Slice(rep.Apps, func(i, j int) bool {
		if rep.Apps[i].Cuenta != rep.Apps[j].Cuenta {
			return rep.Apps[i].Cuenta < rep.Apps[j].Cuenta
		}
		return rep.Apps[i].App < rep.Apps[j].App
	})
	for _, r := range vols {
		if r.Error != nil {
			continue
		}
		for _, v := range r.Valor {
			rep.Volumenes = append(rep.Volumenes, struct {
				Cuenta string `json:"cuenta"`
				Nombre string `json:"nombre"`
				ID     string `json:"id"`
				Creado string `json:"creado"`
			}{Cuenta: r.Perfil.Nombre, Nombre: v.Nombre, ID: v.ID, Creado: v.Creado.Format("2006-01-02")})
		}
	}
	if rep.Cuentas == nil {
		rep.Cuentas = []struct {
			Cuenta      string  `json:"cuenta"`
			Activa      bool    `json:"activa"`
			Gastado     float64 `json:"gastado"`
			Libre       float64 `json:"libre"`
			Limite      float64 `json:"limite"`
			Usable      float64 `json:"usable"`
			Presupuesto float64 `json:"presupuesto"`
			Error       string  `json:"error,omitempty"`
		}{}
	}
	if rep.Apps == nil {
		rep.Apps = []struct {
			Cuenta string `json:"cuenta"`
			App    string `json:"app"`
			ID     string `json:"id"`
			Estado string `json:"estado"`
			Tareas int32  `json:"tareas"`
			URL    string `json:"url,omitempty"`
		}{}
	}
	if rep.Volumenes == nil {
		rep.Volumenes = []struct {
			Cuenta string `json:"cuenta"`
			Nombre string `json:"nombre"`
			ID     string `json:"id"`
			Creado string `json:"creado"`
		}{}
	}

	var destino *os.File = os.Stdout
	if *salida != "" {
		f, err := os.Create(*salida)
		if err != nil {
			salirError(err)
		}
		defer f.Close()
		destino = f
	}

	if *formato == "json" {
		enc := json.NewEncoder(destino)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			salirError(err)
		}
	} else {
		if err := escribirCSV(destino, rep); err != nil {
			salirError(err)
		}
	}
	if *salida != "" {
		fmt.Printf("Informe guardado en %s (%s, %d cuentas, %d apps, %d volumenes).\n",
			*salida, *formato, len(rep.Cuentas), len(rep.Apps), len(rep.Volumenes))
	}
}

func primeroURL(urls []string) string {
	if len(urls) == 0 {
		return ""
	}
	return urls[0]
}

// escribirCSV escribe el informe como CSV con una fila por cuenta, por
// app y por volumen, mas las filas de totales y proyecciones.
func escribirCSV(destino *os.File, rep reporteJSON) error {
	w := csv.NewWriter(destino)
	defer w.Flush()
	filas := [][]string{
		{"tipo", "cuenta", "nombre", "id", "estado", "gastado", "libre", "limite", "usable", "tareas", "url"},
	}
	for _, c := range rep.Cuentas {
		filas = append(filas, []string{"cuenta", c.Cuenta, "", "", "", fmt.Sprintf("%.2f", c.Gastado), fmt.Sprintf("%.2f", c.Libre), fmt.Sprintf("%.2f", c.Limite), fmt.Sprintf("%.2f", c.Usable), "", c.Error})
	}
	filas = append(filas, []string{"total", "", "", "", "", fmt.Sprintf("%.2f", rep.Totales.Gastado), fmt.Sprintf("%.2f", rep.Totales.Libre), fmt.Sprintf("%.2f", rep.Totales.Limite), fmt.Sprintf("%.2f", rep.Totales.Usable), "", ""})
	for _, p := range rep.Proyecciones {
		filas = append(filas, []string{"proyeccion_horas", p.GPU, "", "", "", "", "", fmt.Sprintf("%.1f", p.Horas), "", ""})
	}
	for _, a := range rep.Apps {
		filas = append(filas, []string{"app", a.Cuenta, a.App, a.ID, a.Estado, "", "", "", fmt.Sprintf("%d", a.Tareas), a.URL})
	}
	for _, v := range rep.Volumenes {
		filas = append(filas, []string{"volumen", v.Cuenta, v.Nombre, v.ID, "", "", "", "", "", ""})
	}
	for _, f := range filas {
		if err := w.Write(f); err != nil {
			return err
		}
	}
	return nil
}
