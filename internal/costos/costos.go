// Paquete costos: tarifas totales por GPU y calculos de credito usable.
//
// Las tarifas son el costo TOTAL por hora (GPU + CPU + RAM), no solo la
// GPU, porque es lo que se descuenta del credito. Verificadas en la Dell
// 2026-11-27: T4 ~$0.91/h, L4 ~$1.12/h, L40S ~$2.27/h. El resto de GPUs
// no tiene una tarifa total verificada y no se inventa: CostoPorHora
// devuelve false para ellas.
package costos

import (
	"fmt"
	"regexp"
	"strings"
)

// TopeUsablePorCuenta es el maximo de credito usable por cuenta: Modal
// deja usar como mucho $29 de los $30 del plan Starter (el resto queda
// como margen). Es el mismo tope que usa modal-cuentas (Python).
const TopeUsablePorCuenta = 29.0

// Tarifas totales por hora de GPU, en dolares.
var Tarifas = map[string]float64{
	"T4":   0.91,
	"L4":   1.12,
	"L40S": 2.27,
}

// GPUs conocidas, de nombre mas largo a mas corto para que "L40S" no se
// confunda con "L4" al buscar por subcadena.
var GPUs = []string{"L40S", "A100", "H100", "L4", "A10", "T4"}

// CostoPorHora devuelve la tarifa total por hora de una GPU, o false si
// no hay una tarifa verificada para ella.
func CostoPorHora(gpu string) (float64, bool) {
	tarifa, ok := Tarifas[strings.ToUpper(gpu)]
	return tarifa, ok
}

// Usable devuelve el credito usable de una cuenta: el libre, con tope
// de $29 por cuenta, y nunca negativo.
func Usable(libre float64) float64 {
	if libre <= 0 {
		return 0
	}
	if libre > TopeUsablePorCuenta {
		return TopeUsablePorCuenta
	}
	return libre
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
	for _, gpu := range []string{"T4", "L4", "L40S"} {
		salida = append(salida, Proyeccion{GPU: gpu, Horas: Horas(importe, Tarifas[gpu])})
	}
	return salida
}

var reGPU = regexp.MustCompile(`(?i)gpu\s*=\s*["']?([A-Za-z0-9]+)`)

// DetectarGPU busca la GPU en el contenido de un archivo .py de Modal.
// Reconoce gpu="T4", gpu=modal.gpu.T4() y variantes parecidas. Devuelve
// "" si no hay ninguna GPU reconocible.
func DetectarGPU(contenido string) string {
	if m := reGPU.FindStringSubmatch(contenido); m != nil {
		for _, gpu := range GPUs {
			if strings.EqualFold(m[1], gpu) {
				return gpu
			}
		}
	}
	// Sin asignacion gpu= explicita: buscar modal.gpu.<GPU>(.
	for _, gpu := range GPUs {
		if strings.Contains(contenido, "gpu."+gpu) || strings.Contains(contenido, "gpu."+strings.ToLower(gpu)) {
			return gpu
		}
	}
	return ""
}

// Estimar calcula el costo estimado de correr una GPU un numero de horas.
// Devuelve error si la GPU no tiene tarifa verificada.
func Estimar(gpu string, horas float64) (float64, error) {
	tarifa, ok := CostoPorHora(gpu)
	if !ok {
		return 0, fmt.Errorf("la GPU %q no tiene una tarifa total verificada (conocidas: T4, L4, L40S)", gpu)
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
