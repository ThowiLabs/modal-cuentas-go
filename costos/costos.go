// Paquete costos: tarifas totales por GPU y calculos de credito usable.
//
// Las tarifas son el costo TOTAL por hora (GPU + CPU + RAM), no solo la
// GPU, porque es lo que se descuenta del credito. La tabla incluida se
// verifico contra la pagina oficial de Modal (modal.com/pricing) el
// 2026-11-27; ver internal/costos/precios.go para la actualizacion en
// vivo y el cache.
//
// La API de Modal NO expone precios en tiempo real: el billing da gasto,
// no tarifas. Por eso las tarifas se toman de la pagina oficial y se
// guardan actualizables en el CLI; el credito, en cambio, si es en vivo
// de la API y nunca se cachea.
package costos

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// TopeUsablePorCuenta es el maximo de credito usable por cuenta: Modal
// deja usar como mucho $29 de los $30 del plan Starter (el resto queda
// como margen). Es el mismo tope que usa modal-cuentas (Python) y el
// limite por defecto de cada cuenta (ver internal/cuentas/limites.go).
const TopeUsablePorCuenta = 29.0

// Costo de CPU y RAM por hora, verificados en modal.com/pricing
// 2026-11-27: CPU $0.0000131 por core fisico y segundo ($0.04716/h),
// RAM $0.00000222 por GiB y segundo ($0.007992/h).
const (
	CPUCorePorHora = 0.04716
	RAMGiBPorHora  = 0.007992
)

// AcompanamientoEstandar es el CPU y la RAM con los que se calcula el
// costo total de una GPU: 4 cores fisicos y 16 GiB, lo tipico de un
// contenedor con GPU. Su costo es 4*0.04716 + 16*0.007992 = $0.3165/h,
// redondeado a $0.32/h en las tarifas totales.
const (
	CPUEstandar = 4
	RAMEstandar = 16
)

// CostoAcompanamientoPorHora es el costo por hora del acompanamiento
// estandar (4 CPU + 16 GiB).
func CostoAcompanamientoPorHora() float64 {
	return float64(CPUEstandar)*CPUCorePorHora + float64(RAMEstandar)*RAMGiBPorHora
}

// redondear2 redondea a dos decimales.
func redondear2(v float64) float64 {
	return math.Round(v*100) / 100
}

// TarifasGPU son los precios solo de GPU por hora, en dolares,
// verificados en modal.com/pricing el 2026-11-27 (tarifas por segundo
// publicadas x 3600).
var TarifasGPU = map[string]float64{
	"T4":           0.59,
	"L4":           0.80,
	"A10":          1.10,
	"L40S":         1.95,
	"A100-40GB":    2.10,
	"A100-80GB":    2.50,
	"H100":         3.95,
	"H200":         4.54,
	"B200":         6.25,
	"B300":         7.10,
	"RTX-PRO-6000": 3.03,
}

// OrdenGPUs es el orden en el que se muestran las GPUs: de mas barata
// a mas cara (por tarifa total).
var OrdenGPUs = []string{
	"T4", "L4", "A10", "L40S", "A100-40GB", "A100-80GB",
	"H100", "H200", "B200", "B300", "RTX-PRO-6000",
}

// Tarifas son las tarifas totales por hora de GPU, en dolares: precio
// solo-GPU + acompanamiento estandar (4 CPU + 16 GiB, ~$0.32/h).
var Tarifas = func() map[string]float64 {
	acompanamiento := CostoAcompanamientoPorHora()
	tarifas := make(map[string]float64, len(TarifasGPU))
	for gpu, soloGPU := range TarifasGPU {
		tarifas[gpu] = redondear2(soloGPU + acompanamiento)
	}
	return tarifas
}()

// GPUs conocidas, de nombre mas largo a mas corto para que "L40S" no se
// confunda con "L4" al buscar por subcadena.
var GPUs = []string{
	"RTX-PRO-6000", "A100-80GB", "A100-40GB", "L40S", "A100",
	"H100", "H200", "B200", "B300", "L4", "A10", "T4",
}

// NormalizarGPU convierte un nombre de GPU a su forma canonica
// ("a100-80gb" -> "A100-80GB", "A100" -> "A100-40GB", que es la
// variante por defecto de Modal; "H100 SXM5" de la pagina de precios
// -> "H100"). Devuelve "" si no la reconoce.
func NormalizarGPU(nombre string) string {
	limpio := strings.ToUpper(strings.TrimSpace(nombre))
	limpio = strings.ReplaceAll(limpio, "NVIDIA", "")
	limpio = strings.ReplaceAll(limpio, " ", "")
	limpio = strings.ReplaceAll(limpio, ",", "")
	// La pagina de precios anade sufijos ("H100 SXM5", "H200 SXM").
	for _, gpu := range []string{"H100", "H200", "B200", "B300"} {
		if strings.HasPrefix(limpio, gpu) {
			return gpu
		}
	}
	switch limpio {
	case "T4", "L4", "A10", "L40S":
		return limpio
	case "A100", "A10040GB", "A100-40", "A100-40GB":
		return "A100-40GB"
	case "A10080GB", "A100-80", "A100-80GB":
		return "A100-80GB"
	case "RTXPRO6000", "RTX-PRO-6000":
		return "RTX-PRO-6000"
	}
	return ""
}

// CostoPorHora devuelve la tarifa total por hora de una GPU, o false si
// no hay una tarifa verificada para ella.
func CostoPorHora(gpu string) (float64, bool) {
	canonica := NormalizarGPU(gpu)
	if canonica == "" {
		return 0, false
	}
	tarifa, ok := Tarifas[canonica]
	return tarifa, ok
}

// CostoSoloGPUPorHora devuelve el precio solo de GPU por hora, o false
// si no hay una tarifa verificada para ella.
func CostoSoloGPUPorHora(gpu string) (float64, bool) {
	canonica := NormalizarGPU(gpu)
	if canonica == "" {
		return 0, false
	}
	tarifa, ok := TarifasGPU[canonica]
	return tarifa, ok
}

// UsableConLimite devuelve el credito usable de una cuenta con su
// limite de gasto propio: lo que queda del limite menos lo gastado, y
// nunca negativo. Si el gasto ya supero el limite, el usable es $0.
func UsableConLimite(gastado, limite float64) float64 {
	if usable := limite - gastado; usable > 0 {
		return usable
	}
	return 0
}

// Usable devuelve el credito usable de una cuenta con el limite por
// defecto ($29): lo que queda del limite menos lo gastado, y nunca
// negativo.
func Usable(gastado float64) float64 {
	return UsableConLimite(gastado, TopeUsablePorCuenta)
}

// Horas devuelve cuantas horas de una GPU cubre un importe, o 0 si la
// tarifa no es positiva.
func Horas(importe, tarifa float64) float64 {
	if tarifa <= 0 {
		return 0
	}
	return importe / tarifa
}

// Proyeccion es la estimacion de horas restantes por GPU para un importe.
type Proyeccion struct {
	GPU   string
	Horas float64
}

// Proyecciones devuelve las horas restantes por cada GPU con tarifa
// conocida, para un importe dado.
func Proyecciones(importe float64) []Proyeccion {
	var salida []Proyeccion
	for _, gpu := range OrdenGPUs {
		salida = append(salida, Proyeccion{GPU: gpu, Horas: Horas(importe, Tarifas[gpu])})
	}
	return salida
}

var reGPU = regexp.MustCompile(`(?i)gpu\s*=\s*["']?([A-Za-z0-9-]+)`)

// DetectarGPU busca la GPU en el contenido de un archivo .py de Modal.
// Reconoce gpu="T4", gpu=modal.gpu.T4() y variantes parecidas. Devuelve
// "" si no hay ninguna GPU reconocible.
func DetectarGPU(contenido string) string {
	if m := reGPU.FindStringSubmatch(contenido); m != nil {
		if canonica := NormalizarGPU(m[1]); canonica != "" {
			// "A100" sin mas detalle es la variante de 40 GB, salvo
			// que el archivo mencione 80 GB junto a ella.
			if canonica == "A100-40GB" && strings.Contains(contenido, "80") {
				return "A100-80GB"
			}
			return canonica
		}
	}
	// Sin asignacion gpu= explicita: buscar modal.gpu.<GPU>(.
	for _, gpu := range GPUs {
		if strings.Contains(contenido, "gpu."+gpu) || strings.Contains(contenido, "gpu."+strings.ToLower(gpu)) {
			if canonica := NormalizarGPU(gpu); canonica != "" {
				return canonica
			}
		}
	}
	return ""
}

// Estimar calcula el costo estimado de correr una GPU un numero de horas.
// Devuelve error si la GPU no tiene tarifa verificada.
func Estimar(gpu string, horas float64) (float64, error) {
	tarifa, ok := CostoPorHora(gpu)
	if !ok {
		return 0, fmt.Errorf("la GPU %q no tiene una tarifa total verificada (conocidas: %s)", gpu, strings.Join(OrdenGPUs, ", "))
	}
	if horas <= 0 {
		return 0, fmt.Errorf("las horas tienen que ser mayores que cero")
	}
	return tarifa * horas, nil
}

// FormatoTamano formatea bytes en B, KiB, MiB, GiB o TiB.
func FormatoTamano(bytes uint64) string {
	const unidad = 1024
	if bytes < unidad {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unidad), 0
	for n := bytes / unidad; n >= unidad; n /= unidad {
		div *= unidad
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGT"[exp])
}
