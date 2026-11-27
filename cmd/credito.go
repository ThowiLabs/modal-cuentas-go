package cmd

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/internal/modalapi"
)

// creditoJSON es la salida de `credito --json`.
type creditoJSON struct {
	Cuenta            string             `json:"cuenta"`
	Gastado           float64            `json:"gastado"`
	Libre             float64            `json:"libre"`
	Presupuesto       float64            `json:"presupuesto"`
	CobroReal         float64            `json:"cobro_real"`
	CreditosAplicados float64            `json:"creditos_aplicados"`
	Desglose          map[string]float64 `json:"desglose,omitempty"`
	Ajustes           map[string]float64 `json:"ajustes,omitempty"`
	Error             string             `json:"error,omitempty"`
}

// Credito ejecuta el subcomando credito: gasto y credito restante por cuenta.
//
// Modal no expone un "credito restante" en su API. Como hace modal-cuentas
// (Python), el restante es presupuesto mensual - gasto del ciclo en curso.
// El presupuesto por defecto es $30 (plan Starter) y se puede cambiar con
// --presupuesto o con la tabla [presupuesto] del archivo de cuentas.
func Credito(args []string) {
	fs := flag.NewFlagSet("credito", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "consultar solo esta cuenta")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	presupuestoFlag := fs.Float64("presupuesto", 0, "presupuesto mensual por cuenta en dolares (por defecto: 30 o el de [presupuesto] del archivo de cuentas)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go credito [--cuenta NOMBRE] [--config RUTA] [--presupuesto USD] [--json]")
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
	lista, err = filtrarPerfiles(lista, *cuenta)
	if err != nil {
		salirError(err)
	}

	resultados := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) (*modalapi.Resumen, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return nil, err
		}
		defer cliente.Cerrar()
		return cliente.ResumenCredito(ctx)
	})

	if *enJSON {
		salida := make([]creditoJSON, 0, len(resultados))
		for _, r := range resultados {
			item := creditoJSON{Cuenta: r.Perfil.Nombre, Presupuesto: presupuesto}
			if r.Error != nil {
				item.Error = r.Error.Error()
			} else {
				item.Gastado = r.Valor.Gastado
				item.Libre = presupuesto - r.Valor.Gastado
				item.CobroReal = r.Valor.CobroReal
				item.CreditosAplicados = r.Valor.CreditosAplicados
				item.Desglose = r.Valor.Desglose
				item.Ajustes = r.Valor.Ajustes
			}
			salida = append(salida, item)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(salida); err != nil {
			salirError(err)
		}
		return
	}

	fmt.Printf("Credito (presupuesto %s por cuenta, archivo %s):\n", dinero(presupuesto), ruta)
	fmt.Printf("%-28s %10s %10s %10s %12s\n", "CUENTA", "GASTADO", "LIBRE", "COBRO REAL", "CREDITO PLAN")
	var totalGastado, totalLibre float64
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		libre := presupuesto - r.Valor.Gastado
		totalGastado += r.Valor.Gastado
		totalLibre += libre
		fmt.Printf("%-28s %10s %10s %10s %12s\n",
			r.Perfil.Nombre, dinero(r.Valor.Gastado), dinero(libre),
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
	fmt.Printf("%-28s %10s %10s\n", "TOTAL", dinero(totalGastado), dinero(totalLibre))
}
