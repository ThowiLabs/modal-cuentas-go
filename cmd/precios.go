// Paquete cmd: comandos precios y horas.
//
// `precios` muestra la lista de precios por GPU (solo-GPU y total con
// CPU + RAM). `horas <gpu>` dice cuantas horas alcanza esa GPU con el
// credito en vivo de la API y el limite de cada cuenta.
//
// Honestidad sobre la fuente: la API de Modal NO expone precios en
// tiempo real (el billing da gasto, no tarifas). La lista de precios se
// toma de la pagina oficial de Modal (modal.com/pricing) y se guarda
// actualizable en el CLI (`precios --actualizar`, cache de 24 h en
// precios.json junto al ejecutable); el credito si es en vivo de la
// API y nunca se cachea.
package cmd

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/internal/costos"
	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
)

// Precios ejecuta el subcomando precios: lista de precios por GPU.
func Precios(args []string) {
	fs := flag.NewFlagSet("precios", flag.ExitOnError)
	actualizar := fs.Bool("actualizar", false, "traer las tarifas en vivo de modal.com/pricing y guardarlas en precios.json junto al ejecutable (cache 24 h)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go precios [--actualizar] [--json]")
		fmt.Fprintln(os.Stderr, "Lista de precios por GPU (solo-GPU y total con 4 CPU + 16 GiB).")
		fmt.Fprintln(os.Stderr, "Fuente: modal.com/pricing. La API de Modal no expone precios en tiempo real.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	var tabla costos.Tabla
	if *actualizar {
		actualizada, err := costos.ActualizarPrecios()
		if err != nil {
			salirError(err)
		}
		tabla = actualizada
		fmt.Printf("Precios actualizados en vivo de %s (%s).\n", costos.URLPrecios, tabla.Fecha.Format("2006-01-02 15:04 UTC"))
	} else {
		tabla = costos.ResolverTabla()
	}

	if *enJSON {
		type precioJSON struct {
			GPU     string  `json:"gpu"`
			SoloGPU float64 `json:"gpu_por_hora"`
			Total   float64 `json:"total_por_hora"`
			PorSeg  float64 `json:"gpu_por_segundo"`
		}
		salida := struct {
			Fuente  string       `json:"fuente"`
			Fecha   string       `json:"fecha"`
			EnVivo  bool         `json:"en_vivo"`
			Precios []precioJSON `json:"precios"`
			CPU     float64      `json:"cpu_por_hora_core"`
			RAM     float64      `json:"ram_por_hora_gib"`
		}{
			Fuente: tabla.Fuente,
			Fecha:  tabla.Fecha.Format("2006-01-02 15:04:05Z"),
			EnVivo: tabla.EnVivo,
			CPU:    costos.CPUCorePorHora,
			RAM:    costos.RAMGiBPorHora,
		}
		for _, gpu := range costos.OrdenGPUs {
			soloGPU, ok1 := tabla.SoloGPUPorHora(gpu)
			total, ok2 := tabla.TotalPorHora(gpu)
			if !ok1 || !ok2 {
				continue
			}
			salida.Precios = append(salida.Precios, precioJSON{
				GPU: gpu, SoloGPU: soloGPU, Total: total, PorSeg: tabla.PorSegundo[gpu],
			})
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(salida); err != nil {
			salirError(err)
		}
		return
	}

	origen := "tabla incluida en el CLI"
	if tabla.EnVivo {
		origen = "traida en vivo de modal.com/pricing (cache)"
	}
	fmt.Printf("Precios por GPU (%s, %s, verificada %s):\n", tabla.Fuente, origen, tabla.Fecha.Format("2006-01-02"))
	fmt.Printf("La API de Modal no expone precios en tiempo real; el credito si es en vivo.\n")
	fmt.Printf("%-14s %10s %10s %10s\n", "GPU", "SOLO GPU/H", "CPU+RAM/H", "TOTAL/H")
	for _, gpu := range costos.OrdenGPUs {
		soloGPU, ok1 := tabla.SoloGPUPorHora(gpu)
		total, ok2 := tabla.TotalPorHora(gpu)
		if !ok1 || !ok2 {
			continue
		}
		fmt.Printf("%-14s %10s %10s %10s\n", gpu, dinero(soloGPU), dinero(costos.CostoAcompanamientoPorHora()), dinero(total))
	}
	fmt.Printf("CPU $%.3f/core fisico-hora, RAM $%.3f/GiB-hora; totales con %d CPU + %d GiB (%s/h).\n",
		costos.CPUCorePorHora, costos.RAMGiBPorHora, costos.CPUEstandar, costos.RAMEstandar, dinero(costos.CostoAcompanamientoPorHora()))
	fmt.Printf("Con otros recursos el total cambia. Regiones: 1.15-1.75x; no preemptible: 3x.\n")
	fmt.Printf("Para actualizar las tarifas en vivo: modal-cuentas-go precios --actualizar\n")
}

// Horas ejecuta el subcomando horas: cuantas horas de una GPU cubre el
// credito usable de cada cuenta (en vivo de la API) o de una cuenta.
func Horas(args []string) {
	fs := flag.NewFlagSet("horas", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "calcular solo para esta cuenta")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go horas <gpu> [--cuenta NOMBRE] [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Cuantas horas de esa GPU alcanza el credito usable (en vivo de la API, con el limite de cada cuenta).")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	gpu := fs.Arg(0)
	tabla := costos.ResolverTabla()
	tarifa, ok := tabla.TotalPorHora(gpu)
	if !ok {
		fmt.Fprintf(os.Stderr, "error: la GPU %q no tiene una tarifa verificada (conocidas: ", gpu)
		for i, g := range costos.OrdenGPUs {
			if i > 0 {
				fmt.Fprint(os.Stderr, ", ")
			}
			fmt.Fprint(os.Stderr, g)
		}
		fmt.Fprintln(os.Stderr, ")")
		os.Exit(1)
	}
	canonica := costos.NormalizarGPU(gpu)

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarPerfiles(lista, *cuenta)
	if err != nil {
		salirError(err)
	}
	resultados := resumenes(lista)

	type fila struct {
		cuenta  string
		gastado float64
		limite  float64
		usable  float64
		horas   float64
	}
	var filas []fila
	var totalUsable float64
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		limite := limites.Para(r.Perfil.Nombre)
		usable := costos.UsableConLimite(r.Valor.Gastado, limite)
		filas = append(filas, fila{
			cuenta:  r.Perfil.Nombre,
			gastado: r.Valor.Gastado,
			limite:  limite,
			usable:  usable,
			horas:   costos.Horas(usable, tarifa),
		})
		totalUsable += usable
	}

	if *enJSON {
		type horasJSON struct {
			Cuenta  string  `json:"cuenta"`
			Gastado float64 `json:"gastado"`
			Limite  float64 `json:"limite"`
			Usable  float64 `json:"usable"`
			Horas   float64 `json:"horas"`
		}
		salida := struct {
			GPU     string      `json:"gpu"`
			Tarifa  float64     `json:"tarifa_total_por_hora"`
			Fuente  string      `json:"fuente_precios"`
			Fecha   string      `json:"fecha_precios"`
			Cuentas []horasJSON `json:"cuentas"`
			Total   float64     `json:"horas_totales"`
		}{
			GPU: canonica, Tarifa: tarifa,
			Fuente: tabla.Fuente, Fecha: tabla.Fecha.Format("2006-01-02 15:04:05Z"),
			Total: costos.Horas(totalUsable, tarifa),
		}
		for _, f := range filas {
			salida.Cuentas = append(salida.Cuentas, horasJSON{
				Cuenta: f.cuenta, Gastado: f.gastado, Limite: f.limite, Usable: f.usable, Horas: f.horas,
			})
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(salida); err != nil {
			salirError(err)
		}
		return
	}

	fmt.Printf("Horas de %s (%s/h total, precios %s del %s; credito en vivo de la API):\n",
		canonica, dinero(tarifa), tabla.Fuente, tabla.Fecha.Format("2006-01-02"))
	fmt.Printf("%-28s %10s %10s %10s %10s\n", "CUENTA", "GASTADO", "LIMITE", "USABLE", "HORAS")
	for _, f := range filas {
		fmt.Printf("%-28s %10s %10s %10s %10.1f\n", f.cuenta, dinero(f.gastado), dinero(f.limite), dinero(f.usable), f.horas)
	}
	fmt.Printf("%-28s %10s %10s %10s %10.1f\n", "TOTAL", "", "", dinero(totalUsable), costos.Horas(totalUsable, tarifa))
}
