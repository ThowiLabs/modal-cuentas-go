package cmd

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/costos"
	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/estado"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

// creditoJSON es la salida de `credito --json`.
type creditoJSON struct {
	Cuenta            string             `json:"cuenta"`
	Gastado           float64            `json:"gastado"`
	Libre             float64            `json:"libre"`
	Limite            float64            `json:"limite"`
	Usable            float64            `json:"usable"`
	Presupuesto       float64            `json:"presupuesto"`
	CobroReal         float64            `json:"cobro_real"`
	CreditosAplicados float64            `json:"creditos_aplicados"`
	Desglose          map[string]float64 `json:"desglose,omitempty"`
	Ajustes           map[string]float64 `json:"ajustes,omitempty"`
	Error             string             `json:"error,omitempty"`
}

// totalesJSON es el total de `credito --json --total`.
type totalesJSON struct {
	Gastado float64 `json:"gastado"`
	Libre   float64 `json:"libre"`
	Usable  float64 `json:"usable"`
}

// proyeccionJSON es una proyeccion de horas por GPU de
// `credito --json --total`.
type proyeccionJSON struct {
	GPU           string  `json:"gpu"`
	Horas         float64 `json:"horas"`
	TarifaPorHora float64 `json:"tarifa_por_hora"`
}

// creditoTotalJSON es la salida de `credito --json --total`: las cuentas,
// los totales y la proyeccion de horas por GPU con el usable total.
type creditoTotalJSON struct {
	Cuentas           []creditoJSON    `json:"cuentas"`
	Totales           totalesJSON      `json:"totales"`
	ProyeccionesHoras []proyeccionJSON `json:"proyecciones_horas"`
}

// guardarJSON es la salida de `credito guardar --json`.
type guardarJSON struct {
	Guardadas int    `json:"guardadas"`
	Archivo   string `json:"archivo"`
}

// Credito ejecuta el subcomando credito: gasto y credito restante por
// cuenta, con totales, proyecciones por GPU y alarmas. Subcomandos:
//
//	credito historial [--dias N] [--local] [--json]
//	credito guardar
//
// Modal no expone un "credito restante" en su API. Como hace modal-cuentas
// (Python), el restante es presupuesto mensual - gasto del ciclo en curso.
// El presupuesto por defecto es $30 (plan Starter) y se puede cambiar con
// --presupuesto o con la tabla [presupuesto] del archivo de cuentas. El
// usable de cada cuenta es lo que queda de SU limite de gasto
// (tabla [limites] del archivo de cuentas, por defecto $29):
// usable = max(0, limite - gastado).
func Credito(args []string) {
	if len(args) > 0 {
		switch args[0] {
		case "historial":
			creditoHistorial(args[1:])
			return
		case "guardar":
			creditoGuardar(args[1:])
			return
		}
	}
	fs := flag.NewFlagSet("credito", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "consultar solo esta cuenta")
	autoFlag := fs.Bool("auto", false, "consultar solo la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	presupuestoFlag := fs.Float64("presupuesto", 0, "presupuesto mensual por cuenta en dolares (por defecto: 30 o el de [presupuesto] del archivo de cuentas)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	total := fs.Bool("total", false, "mostrar tambien el total con el usable (con el limite de cada cuenta) y la proyeccion de horas por GPU")
	alarmaCuenta := fs.Float64("alarma-cuenta", 0, "avisar si alguna cuenta baja de este libre en dolares (0: usar [alarmas] del archivo de cuentas)")
	alarmaTotal := fs.Float64("alarma-total", 0, "avisar si el libre total baja de este importe en dolares (0: usar [alarmas] del archivo de cuentas)")
	guardar := fs.Bool("guardar", false, "guardar una instantanea del gasto en gasto-historial.json junto al ejecutable")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go credito [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--json] [--total] [--alarma-cuenta USD] [--alarma-total USD] [--guardar]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go credito historial [--dias N] [--local] [--json]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go credito guardar")
		fmt.Fprintln(os.Stderr, "Muestra el gasto de este mes y el credito restante por cuenta, y el total.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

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
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}

	resultados := resumenes(lista)

	if *enJSON {
		salida := make([]creditoJSON, 0, len(resultados))
		for _, r := range resultados {
			item := creditoJSON{Cuenta: r.Perfil.Nombre, Presupuesto: presupuesto}
			if r.Error != nil {
				item.Error = r.Error.Error()
			} else {
				item.Gastado = r.Valor.Gastado
				item.Libre = presupuesto - r.Valor.Gastado
				item.Limite = limites.Para(r.Perfil.Nombre)
				item.Usable = costos.UsableConLimite(r.Valor.Gastado, item.Limite)
				item.CobroReal = r.Valor.CobroReal
				item.CreditosAplicados = r.Valor.CreditosAplicados
				item.Desglose = r.Valor.Desglose
				item.Ajustes = r.Valor.Ajustes
			}
			salida = append(salida, item)
		}
		if *total {
			g, l, u := totales(resultados, presupuesto, limites)
			proyecciones := []proyeccionJSON{}
			for _, p := range costos.Proyecciones(u) {
				proyecciones = append(proyecciones, proyeccionJSON{GPU: p.GPU, Horas: p.Horas, TarifaPorHora: costos.Tarifas[p.GPU]})
			}
			imprimirJSON(creditoTotalJSON{Cuentas: salida, Totales: totalesJSON{Gastado: g, Libre: l, Usable: u}, ProyeccionesHoras: proyecciones})
		} else {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(salida); err != nil {
				salirError(err)
			}
		}
		if *guardar {
			guardarInstantaneasJSON(resultados, presupuesto)
		}
		return
	}

	fmt.Printf("Credito (presupuesto %s por cuenta, archivo %s):\n", dinero(presupuesto), ruta)
	fmt.Printf("%-28s %10s %10s %10s %10s %10s %12s\n", "CUENTA", "GASTADO", "LIBRE", "LIMITE", "USABLE", "COBRO REAL", "CREDITO PLAN")
	var totalGastado, totalLibre, totalLimite, totalUsable float64
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		libre := presupuesto - r.Valor.Gastado
		limite := limites.Para(r.Perfil.Nombre)
		usable := costos.UsableConLimite(r.Valor.Gastado, limite)
		totalGastado += r.Valor.Gastado
		totalLibre += libre
		totalLimite += limite
		totalUsable += usable
		fmt.Printf("%-28s %10s %10s %10s %10s %10s %12s\n",
			r.Perfil.Nombre, dinero(r.Valor.Gastado), dinero(libre), dinero(limite), dinero(usable),
			dinero(r.Valor.CobroReal), dinero(r.Valor.CreditosAplicados))
		if len(r.Valor.Desglose) > 0 {
			claves := make([]string, 0, len(r.Valor.Desglose))
			for k := range r.Valor.Desglose {
				claves = append(claves, k)
			}
			sort.Strings(claves)
			for _, k := range claves {
				fmt.Printf("%-28s   %-24s %s\n", "", k+":", dinero(r.Valor.Desglose[k]))
			}
		}
	}
	fmt.Printf("%-28s %10s %10s %10s %10s\n", "TOTAL", dinero(totalGastado), dinero(totalLibre), dinero(totalLimite), dinero(totalUsable))
	if *total {
		imprimirProyecciones(totalUsable)
	}
	revisarLimites(resultados, limites)

	// Alarmas: los flags mandan; si son 0, se usa [alarmas] del archivo.
	limCuenta, limTotal := *alarmaCuenta, *alarmaTotal
	if limCuenta == 0 || limTotal == 0 {
		if alarmas, err := cuentas.LeerAlarmas(ruta); err == nil {
			if limCuenta == 0 {
				limCuenta = alarmas.MinimaCuenta
			}
			if limTotal == 0 {
				limTotal = alarmas.MinimaTotal
			}
		}
	}
	revisarAlarmas(resultados, presupuesto, limCuenta, limTotal, limites)

	if *guardar {
		guardarInstantaneasTexto(resultados, presupuesto)
	}
}

// resumenes consulta el resumen de credito de cada perfil, en paralelo.
func resumenes(lista []cuentas.Perfil) []resultado[*modalapi.Resumen] {
	return enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) (*modalapi.Resumen, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return nil, err
		}
		defer cliente.Cerrar()
		return cliente.ResumenCredito(ctx)
	})
}

// totales suma gastado, libre y usable (con el limite de cada cuenta)
// de unos resultados de credito.
func totales(resultados []resultado[*modalapi.Resumen], presupuesto float64, limites cuentas.Limites) (gastado, libre, usable float64) {
	for _, r := range resultados {
		if r.Error != nil {
			continue
		}
		l := presupuesto - r.Valor.Gastado
		gastado += r.Valor.Gastado
		libre += l
		usable += costos.UsableConLimite(r.Valor.Gastado, limites.Para(r.Perfil.Nombre))
	}
	return gastado, libre, usable
}

// revisarLimites avisa cuando una cuenta esta cerca de su limite de
// gasto (usable <= max($2, 10% del limite)) o ya lo supero (usable $0).
func revisarLimites(resultados []resultado[*modalapi.Resumen], limites cuentas.Limites) {
	for _, r := range resultados {
		if r.Error != nil {
			continue
		}
		limite := limites.Para(r.Perfil.Nombre)
		usable := costos.UsableConLimite(r.Valor.Gastado, limite)
		switch {
		case usable == 0:
			fmt.Printf("AVISO: la cuenta %s esta sobre su limite de %s (gastado %s, usable $0.00).\n",
				r.Perfil.Nombre, dinero(limite), dinero(r.Valor.Gastado))
		case usable <= max(2.0, limite*0.10):
			fmt.Printf("AVISO: la cuenta %s esta cerca de su limite de %s (usable %s).\n",
				r.Perfil.Nombre, dinero(limite), dinero(usable))
		}
	}
}

// imprimirProyecciones muestra cuantas horas de cada GPU cubre un
// importe, con las tarifas totales verificadas.
func imprimirProyecciones(importe float64) {
	fmt.Printf("Con %s usable:\n", dinero(importe))
	for _, p := range costos.Proyecciones(importe) {
		fmt.Printf("  %-12s %8.1f h (%s/h)\n", p.GPU, p.Horas, dinero(costos.Tarifas[p.GPU]))
	}
}

// revisarAlarmas avisa (sin salir con error) cuando una cuenta o el total
// bajan del limite. Un limite 0 significa "sin alarma".
func revisarAlarmas(resultados []resultado[*modalapi.Resumen], presupuesto, limCuenta, limTotal float64, limites cuentas.Limites) {
	_, totalLibre, _ := totales(resultados, presupuesto, limites)
	if limCuenta > 0 {
		for _, r := range resultados {
			if r.Error != nil {
				continue
			}
			if libre := presupuesto - r.Valor.Gastado; libre < limCuenta {
				fmt.Printf("ALARMA: la cuenta %s tiene %s libre, por debajo del limite %s.\n", r.Perfil.Nombre, dinero(libre), dinero(limCuenta))
			}
		}
	}
	if limTotal > 0 && totalLibre < limTotal {
		fmt.Printf("ALARMA: el libre total es %s, por debajo del limite %s.\n", dinero(totalLibre), dinero(limTotal))
	}
}

// guardarInstantaneas guarda una instantanea por cuenta en el historial
// local junto al ejecutable. Devuelve la ruta del archivo y cuantas
// instantaneas guardo (0 si todas las cuentas dieron error).
func guardarInstantaneas(resultados []resultado[*modalapi.Resumen], presupuesto float64) (string, int, error) {
	ahora := time.Now()
	var nuevas []estado.Instantanea
	for _, r := range resultados {
		if r.Error != nil {
			continue
		}
		nuevas = append(nuevas, estado.Instantanea{
			Fecha:       ahora,
			Cuenta:      r.Perfil.Nombre,
			Gastado:     r.Valor.Gastado,
			Libre:       presupuesto - r.Valor.Gastado,
			Presupuesto: presupuesto,
		})
	}
	if len(nuevas) == 0 {
		return "", 0, nil
	}
	ruta, err := estado.GuardarGasto(nuevas)
	if err != nil {
		return "", 0, err
	}
	return ruta, len(nuevas), nil
}

// guardarInstantaneasTexto guarda las instantaneas e imprime donde
// quedaron (salida de texto).
func guardarInstantaneasTexto(resultados []resultado[*modalapi.Resumen], presupuesto float64) {
	ruta, n, err := guardarInstantaneas(resultados, presupuesto)
	if err != nil {
		salirError(err)
	}
	if n == 0 {
		fmt.Fprintln(os.Stderr, "no se guardo ninguna instantanea: todas las cuentas dieron error")
		return
	}
	fmt.Printf("Instantanea guardada (%d cuentas) en %s\n", n, ruta)
}

// guardarInstantaneasJSON guarda las instantaneas y avisa por stderr
// (para no ensuciar la salida JSON de stdout).
func guardarInstantaneasJSON(resultados []resultado[*modalapi.Resumen], presupuesto float64) {
	ruta, n, err := guardarInstantaneas(resultados, presupuesto)
	if err != nil {
		salirError(err)
	}
	if n == 0 {
		fmt.Fprintln(os.Stderr, "no se guardo ninguna instantanea: todas las cuentas dieron error")
		return
	}
	fmt.Fprintf(os.Stderr, "Instantanea guardada (%d cuentas) en %s\n", n, ruta)
}

// creditoGuardar consulta el gasto y lo guarda en el historial local.
func creditoGuardar(args []string) {
	fs := flag.NewFlagSet("credito guardar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "guardar solo esta cuenta")
	autoFlag := fs.Bool("auto", false, "guardar solo la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	presupuestoFlag := fs.Float64("presupuesto", 0, "presupuesto mensual por cuenta en dolares")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go credito guardar [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--json]")
		fmt.Fprintln(os.Stderr, "Guarda una instantanea del gasto en gasto-historial.json junto al ejecutable.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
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
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}
	ruta, n, err := guardarInstantaneas(resumenes(lista), presupuesto)
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(guardarJSON{Guardadas: n, Archivo: ruta})
		return
	}
	if n == 0 {
		fmt.Fprintln(os.Stderr, "no se guardo ninguna instantanea: todas las cuentas dieron error")
		return
	}
	fmt.Printf("Instantanea guardada (%d cuentas) en %s\n", n, ruta)
}

// creditoHistorial muestra el gasto por dia. Por defecto usa el informe
// de la API (WorkspaceBillingReport, resolucion por dia) desde el dia 1
// del mes o desde hace --dias dias. Con --local lee el historial
// guardado junto al ejecutable.
func creditoHistorial(args []string) {
	fs := flag.NewFlagSet("credito historial", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "historial solo de esta cuenta")
	autoFlag := fs.Bool("auto", false, "historial solo de la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	dias := fs.Int("dias", 0, "dias hacia atras (0: desde el dia 1 del mes en curso)")
	local := fs.Bool("local", false, "leer el historial guardado junto al ejecutable en vez de la API")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go credito historial [--cuenta NOMBRE] [--auto] [--config RUTA] [--dias N] [--local] [--json]")
		fmt.Fprintln(os.Stderr, "Gasto por dia. La API solo cubre el ciclo en curso; el historial local cubre lo guardado con `credito guardar`.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	if *local {
		historialLocal(*enJSON)
		return
	}

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	lista, err = filtrarCuentas(lista, ruta, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, 0)
	if err != nil {
		salirError(err)
	}
	ahora := time.Now().UTC()
	var inicio time.Time
	if *dias > 0 {
		inicio = time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -*dias)
	} else {
		inicio = time.Date(ahora.Year(), ahora.Month(), 1, 0, 0, 0, 0, time.UTC)
	}

	type gastoCuenta struct {
		dias  []modalapi.GastoDia
		total float64
	}
	resultados := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) (gastoCuenta, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return gastoCuenta{}, err
		}
		defer cliente.Cerrar()
		dias, err := cliente.InformeGasto(ctx, inicio, ahora)
		if err != nil {
			return gastoCuenta{}, err
		}
		res := gastoCuenta{dias: dias}
		for _, d := range dias {
			res.total += d.Costo
		}
		return res, nil
	})

	porDia := map[string]float64{}
	var fechas []string
	for _, r := range resultados {
		if r.Error != nil {
			if *enJSON {
				fmt.Fprintf(os.Stderr, "%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			} else {
				fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			}
			continue
		}
		for _, d := range r.Valor.dias {
			fecha := d.Fecha.Format("2006-01-02")
			if _, ok := porDia[fecha]; !ok {
				fechas = append(fechas, fecha)
			}
			porDia[fecha] += d.Costo
		}
	}
	sort.Strings(fechas)

	if *enJSON {
		type diaJSON struct {
			Fecha string  `json:"fecha"`
			Costo float64 `json:"costo"`
		}
		salida := make([]diaJSON, 0, len(fechas))
		for _, f := range fechas {
			salida = append(salida, diaJSON{Fecha: f, Costo: porDia[f]})
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(salida); err != nil {
			salirError(err)
		}
		return
	}
	fmt.Printf("Gasto por dia (%s a %s):\n", inicio.Format("2006-01-02"), ahora.Format("2006-01-02"))
	fmt.Printf("%-12s %10s\n", "FECHA", "COSTO")
	var total float64
	for _, f := range fechas {
		fmt.Printf("%-12s %10s\n", f, dinero(porDia[f]))
		total += porDia[f]
	}
	fmt.Printf("%-12s %10s\n", "TOTAL", dinero(total))
	for _, r := range resultados {
		if r.Error == nil {
			fmt.Printf("  %-26s total %s\n", r.Perfil.Nombre, dinero(r.Valor.total))
		}
	}
}

// historialLocal muestra el historial guardado junto al ejecutable.
func historialLocal(enJSON bool) {
	historial, err := estado.LeerGasto()
	if err != nil {
		salirError(err)
	}
	if len(historial) == 0 {
		fmt.Println("No hay historial local todavia. Usa `credito guardar` para guardar una instantanea.")
		return
	}
	if enJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(historial); err != nil {
			salirError(err)
		}
		return
	}
	sort.Slice(historial, func(i, j int) bool { return historial[i].Fecha.Before(historial[j].Fecha) })
	fmt.Printf("%-20s %-28s %10s %10s\n", "FECHA", "CUENTA", "GASTADO", "LIBRE")
	for _, h := range historial {
		fmt.Printf("%-20s %-28s %10s %10s\n", h.Fecha.Format("2006-01-02 15:04"), h.Cuenta, dinero(h.Gastado), dinero(h.Libre))
	}
}
