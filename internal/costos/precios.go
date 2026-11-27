// Precios en vivo: la API de Modal NO expone precios en tiempo real
// (el billing da gasto, no tarifas), asi que las tarifas se toman de la
// pagina oficial de Modal y se guardan actualizables en el CLI.
//
// La pagina oficial publica las tarifas por segundo en el HTML servido
// (junto al nombre de cada GPU), asi que se pueden leer sin JavaScript.
// `precios --actualizar` las trae en vivo y las guarda en precios.json
// junto al ejecutable, con un cache de 24 horas. Sin actualizar, se usa
// la tabla incluida en el binario, con su fuente y fecha visibles.
// El credito, en cambio, siempre es en vivo de la API y nunca se cachea.
package costos

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// URLPrecios es la pagina oficial de precios de Modal.
const URLPrecios = "https://modal.com/pricing"

// FuentePrecios es la fuente de la tabla de precios incluida.
const FuentePrecios = "modal.com/pricing"

// FechaPreciosIncluidos es cuando se verifico por ultima vez la tabla
// de precios incluida en el binario contra la pagina oficial.
var FechaPreciosIncluidos = time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)

// ValidezCachePrecios es cuanto dura el cache de precios traidos en vivo.
const ValidezCachePrecios = 24 * time.Hour

// Tabla es una tabla de precios por GPU con su fuente y su fecha: las
// tarifas por segundo publicadas y los totales por hora calculados
// (GPU + acompanamiento estandar de 4 CPU + 16 GiB).
type Tabla struct {
	Fuente     string
	Fecha      time.Time
	EnVivo     bool // true si viene de la pagina (en vivo o cache fresco)
	PorSegundo map[string]float64
}

// TotalPorHora devuelve la tarifa total por hora de una GPU de la tabla
// (precio solo-GPU + acompanamiento estandar), redondeada a centavos.
func (t Tabla) TotalPorHora(gpu string) (float64, bool) {
	canonica := NormalizarGPU(gpu)
	if canonica == "" {
		return 0, false
	}
	porSegundo, ok := t.PorSegundo[canonica]
	if !ok {
		return 0, false
	}
	// Redondear primero el precio solo-GPU a centavos, como en la
	// tabla incluida, para que el total coincida con ella.
	soloGPU := redondear2(porSegundo * 3600)
	return redondear2(soloGPU + CostoAcompanamientoPorHora()), true
}

// SoloGPUPorHora devuelve el precio solo de GPU por hora de la tabla.
func (t Tabla) SoloGPUPorHora(gpu string) (float64, bool) {
	canonica := NormalizarGPU(gpu)
	if canonica == "" {
		return 0, false
	}
	porSegundo, ok := t.PorSegundo[canonica]
	if !ok {
		return 0, false
	}
	return redondear2(porSegundo * 3600), true
}

// TablaIncluida devuelve la tabla de precios incluida en el binario,
// verificada contra la pagina oficial en FechaPreciosIncluidos.
func TablaIncluida() Tabla {
	porSegundo := make(map[string]float64, len(TarifasGPU))
	for gpu, porHora := range TarifasGPU {
		porSegundo[gpu] = porHora / 3600
	}
	return Tabla{
		Fuente:     FuentePrecios,
		Fecha:      FechaPreciosIncluidos,
		EnVivo:     false,
		PorSegundo: porSegundo,
	}
}

// cachePrecios es el formato de precios.json junto al ejecutable.
type cachePrecios struct {
	Fecha      time.Time          `json:"fecha"`
	Fuente     string             `json:"fuente"`
	PorSegundo map[string]float64 `json:"por_segundo"`
}

// rutaCachePrecios devuelve la ruta de precios.json junto al ejecutable.
func rutaCachePrecios() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("no se pudo localizar el ejecutable: %w", err)
	}
	return filepath.Join(filepath.Dir(exe), "precios.json"), nil
}

// ResolverTabla devuelve la tabla de precios a usar: el cache en vivo
// si tiene menos de 24 horas, o la tabla incluida en el binario.
// Nunca falla: si no hay cache, devuelve la tabla incluida.
func ResolverTabla() Tabla {
	ruta, err := rutaCachePrecios()
	if err != nil {
		return TablaIncluida()
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return TablaIncluida()
	}
	var cache cachePrecios
	if err := json.Unmarshal(datos, &cache); err != nil {
		return TablaIncluida()
	}
	if time.Since(cache.Fecha) > ValidezCachePrecios {
		return TablaIncluida()
	}
	if len(cache.PorSegundo) == 0 {
		return TablaIncluida()
	}
	fuente := cache.Fuente
	if fuente == "" {
		fuente = FuentePrecios
	}
	return Tabla{
		Fuente:     fuente,
		Fecha:      cache.Fecha,
		EnVivo:     true,
		PorSegundo: cache.PorSegundo,
	}
}

// reTarifaPagina busca en el HTML de la pagina de precios cada GPU con
// su tarifa por segundo: el nombre aparece como "Nvidia T4" y la tarifa
// en el span sr-only que le sigue ("0.000164").
var reTarifaPagina = regexp.MustCompile(`(?s)Nvidia\s+([^<]+)</span>.*?<span class="sr-only">([0-9]+\.[0-9]+)</span>`)

// ActualizarPrecios trae las tarifas por segundo en vivo de la pagina
// oficial de Modal y las guarda en precios.json junto al ejecutable.
// Exige encontrar al menos las 9 GPUs principales; si la pagina cambia
// de formato o no responde, devuelve error y no toca el cache.
func ActualizarPrecios() (Tabla, error) {
	cliente := &http.Client{Timeout: 30 * time.Second}
	peticion, err := http.NewRequest(http.MethodGet, URLPrecios, nil)
	if err != nil {
		return Tabla{}, err
	}
	peticion.Header.Set("User-Agent", "modal-cuentas-go")
	peticion.Header.Set("Accept", "text/html")
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		return Tabla{}, fmt.Errorf("no se pudo traer %s: %w", URLPrecios, err)
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return Tabla{}, fmt.Errorf("%s devolvio %s", URLPrecios, respuesta.Status)
	}
	html, err := io.ReadAll(io.LimitReader(respuesta.Body, 10<<20))
	if err != nil {
		return Tabla{}, fmt.Errorf("no se pudo leer %s: %w", URLPrecios, err)
	}
	porSegundo := map[string]float64{}
	for _, m := range reTarifaPagina.FindAllStringSubmatch(string(html), -1) {
		nombre := strings.TrimSpace(m[1])
		canonica := NormalizarGPU(nombre)
		if canonica == "" {
			continue
		}
		tarifa, err := strconv.ParseFloat(m[2], 64)
		if err != nil || tarifa <= 0 {
			continue
		}
		porSegundo[canonica] = tarifa
	}
	// Exigir las 9 GPUs principales antes de aceptar la tabla.
	for _, gpu := range []string{"T4", "L4", "A10", "L40S", "A100-40GB", "A100-80GB", "H100", "H200", "B200"} {
		if _, ok := porSegundo[gpu]; !ok {
			return Tabla{}, fmt.Errorf("la pagina %s no trae la tarifa de %s (cambio de formato); no se actualizo nada", URLPrecios, gpu)
		}
	}
	tabla := Tabla{
		Fuente:     FuentePrecios,
		Fecha:      time.Now().UTC(),
		EnVivo:     true,
		PorSegundo: porSegundo,
	}
	ruta, err := rutaCachePrecios()
	if err != nil {
		return Tabla{}, err
	}
	cache := cachePrecios{Fecha: tabla.Fecha, Fuente: tabla.Fuente, PorSegundo: porSegundo}
	datos, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return Tabla{}, fmt.Errorf("no se pudo generar el cache de precios: %w", err)
	}
	if err := os.WriteFile(ruta, datos, 0600); err != nil {
		return Tabla{}, fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return tabla, nil
}
