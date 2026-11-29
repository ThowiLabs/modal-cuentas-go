// Paquete guardia: vigilancia de una app de Modal que la apaga cuando el
// credito libre de su cuenta baja de un umbral.
//
// La guardia no es un servicio ni sobrevive a reinicios: es un proceso
// que se lanza con `apps guardia start` y muere si la maquina se apaga.
// Quien la instale puede envolverla en su propio .service, systemd o
// Task Scheduler segun el sistema; eso queda fuera de este paquete.
//
// Flujo: cada intervalo se consulta el credito libre de la cuenta duena
// de la app (la misma fuente que `credito`). Cuando libre <= libre_minimo:
// se ejecuta el hook si hay uno, se espera la gracia para que la app
// guarde, se comprueba si la app ya se detuvo sola y, si sigue prendida
// y ya paso la espera maxima desde la senal, se detiene en seco por la
// API de Modal. La guardia nunca vuelve a prender la app.
package guardia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Config es el JSON de configuracion de una guardia, creado por
// `apps guardia crear` y leido por `apps guardia start`.
type Config struct {
	App                  string  `json:"app"`
	Cuenta               string  `json:"cuenta,omitempty"`
	LibreMinimo          float64 `json:"libre_minimo"`
	IntervaloSegundos    int     `json:"intervalo_segundos"`
	Hook                 string  `json:"hook,omitempty"`
	EsperaSegundos       int     `json:"espera_segundos"`
	EsperaMaximaSegundos int     `json:"espera_maxima_segundos"`
	HookTimeoutSegundos  int     `json:"hook_timeout_segundos"`
	AbortarSiHookFalla   bool    `json:"abortar_si_hook_falla"`
}

// ValoresPorDefecto devuelve la configuracion con los valores por
// defecto: chequeo cada 60 s, 30 s de gracia, 60 s de espera maxima
// desde la senal y 120 s de tiempo maximo para el hook.
func ValoresPorDefecto() Config {
	return Config{
		IntervaloSegundos:    60,
		EsperaSegundos:       30,
		EsperaMaximaSegundos: 60,
		HookTimeoutSegundos:  120,
	}
}

// Validar comprueba que la configuracion tenga sentido.
func (c Config) Validar() error {
	if strings.TrimSpace(c.App) == "" {
		return errors.New("falta la app a vigilar (--app)")
	}
	if c.LibreMinimo <= 0 {
		return errors.New("el umbral de credito libre (--libre-minimo) tiene que ser mayor que cero")
	}
	if c.IntervaloSegundos < 5 {
		return errors.New("el intervalo (--intervalo) tiene que ser de al menos 5 segundos")
	}
	if c.EsperaSegundos < 0 {
		return errors.New("la espera de gracia (--espera) no puede ser negativa")
	}
	if c.EsperaMaximaSegundos < c.EsperaSegundos {
		return errors.New("la espera maxima (--espera-maxima) no puede ser menor que la espera de gracia (--espera)")
	}
	if c.HookTimeoutSegundos <= 0 {
		return errors.New("el tiempo maximo del hook (--hook-timeout) tiene que ser mayor que cero")
	}
	return nil
}

// Estado es el archivo de estado de una guardia, junto a su config.
type Estado struct {
	PID                int        `json:"pid"`
	App                string     `json:"app"`
	AppID              string     `json:"app_id"`
	Cuenta             string     `json:"cuenta"`
	LibreMinimo        float64    `json:"libre_minimo"`
	Iniciado           time.Time  `json:"iniciado"`
	UltimoCreditoLibre float64    `json:"ultimo_credito_libre"`
	UltimoChequeo      time.Time  `json:"ultimo_chequeo"`
	Disparado          bool       `json:"disparado"`
	DetenidoEn         *time.Time `json:"detenido_en,omitempty"`
	Activa             bool       `json:"activa"`
	Error              string     `json:"error,omitempty"`
}

// RutasEstado devuelve las rutas del archivo de estado y del log de una
// guardia, junto a su archivo de configuracion.
func RutasEstado(rutaConfig string) (estado, log string) {
	ext := filepath.Ext(rutaConfig)
	base := strings.TrimSuffix(rutaConfig, ext)
	return base + ".estado.json", base + ".log"
}

// LeerEstado lee el archivo de estado de una guardia.
func LeerEstado(ruta string) (Estado, error) {
	var e Estado
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return e, err
	}
	if err := json.Unmarshal(datos, &e); err != nil {
		return e, fmt.Errorf("el archivo de estado %s no es JSON valido: %w", ruta, err)
	}
	return e, nil
}

// EscribirEstado guarda el archivo de estado de una guardia (permiso 0600).
func EscribirEstado(ruta string, e Estado) error {
	datos, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ruta, append(datos, '\n'), 0600)
}

// GuardarConfig escribe un archivo de configuracion de guardia (permiso 0600).
func GuardarConfig(ruta string, c Config) error {
	if err := c.Validar(); err != nil {
		return err
	}
	datos, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ruta, append(datos, '\n'), 0600)
}

// CargarConfig lee un archivo de configuracion de guardia.
func CargarConfig(ruta string) (Config, error) {
	var c Config
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(datos, &c); err != nil {
		return c, fmt.Errorf("el archivo de configuracion %s no es JSON valido: %w", ruta, err)
	}
	if err := c.Validar(); err != nil {
		return c, err
	}
	return c, nil
}

// ErrAppDetenida indica que la app ya estaba detenida al arrancar la
// guardia: no hay nada que vigilar y se sale sin apagar nada.
var ErrAppDetenida = errors.New("la app ya esta detenida; no hay nada que vigilar")

// ErrUmbralYaAlcanzado indica que el credito libre ya estaba por debajo
// del umbral al arrancar la guardia: se sale sin apagar nada, porque la
// app puede haberse prendido a proposito para sacar cosas con ese credito.
var ErrUmbralYaAlcanzado = errors.New("el credito libre ya esta por debajo del umbral; no se apaga nada")

// DebeApagar dice si el credito libre cruzo el umbral.
func DebeApagar(libre, umbral float64) bool {
	return libre <= umbral
}

// VariablesHook construye las variables de entorno con las que se
// ejecuta el hook antes del apagado.
func VariablesHook(cfg Config, appID, appURL, cuenta string, libre float64) []string {
	return []string{
		"MODAL_CUENTAS_APP_ID=" + appID,
		"MODAL_CUENTAS_APP_URL=" + appURL,
		"MODAL_CUENTAS_CUENTA=" + cuenta,
		"MODAL_CUENTAS_CREDITO_LIBRE=" + strconv.FormatFloat(libre, 'f', 2, 64),
		"MODAL_CUENTAS_UMBRAL=" + strconv.FormatFloat(cfg.LibreMinimo, 'f', 2, 64),
	}
}

// EjecutarHook ejecuta el hook con un tiempo maximo. Por extension:
// .bat/.cmd con cmd /c, .ps1 con powershell, .sh con sh, y cualquier
// otro ejecutable directamente. Devuelve error si expira o si sale
// con codigo distinto de cero.
func EjecutarHook(ctx context.Context, ruta string, env []string, timeout time.Duration) error {
	ctx, cancelar := context.WithTimeout(ctx, timeout)
	defer cancelar()
	var cmd *exec.Cmd
	switch strings.ToLower(filepath.Ext(ruta)) {
	case ".bat", ".cmd":
		cmd = exec.CommandContext(ctx, "cmd", "/c", ruta)
	case ".ps1":
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", ruta)
	case ".sh":
		cmd = exec.CommandContext(ctx, "sh", ruta)
	default:
		cmd = exec.CommandContext(ctx, ruta)
	}
	cmd.Env = append(os.Environ(), env...)
	salida, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("el hook expiro tras %s", timeout)
	}
	if err != nil {
		texto := strings.TrimSpace(string(salida))
		if len(texto) > 500 {
			texto = texto[:500] + "..."
		}
		return fmt.Errorf("el hook fallo (%v): %s", err, texto)
	}
	return nil
}

// Evento es un suceso del bucle de la guardia, para el registro.
type Evento struct {
	Momento time.Time `json:"momento"`
	Tipo    string    `json:"tipo"`
	Mensaje string    `json:"mensaje"`
	Libre   float64   `json:"libre,omitempty"`
}

// Dependencias son las funciones que el bucle necesita, inyectables
// para poder probarlo con fakes sin tocar la API real.
type Dependencias struct {
	// Libre devuelve el credito libre actual de la cuenta.
	Libre func(ctx context.Context) (float64, error)
	// EstadoApp devuelve el estado actual de la app
	// ("deployed", "stopped", "disabled", ...).
	EstadoApp func(ctx context.Context) (string, error)
	// Detener apaga la app en seco por la API de Modal.
	Detener func(ctx context.Context) error
	// Hook ejecuta el hook antes del apagado; nil si no hay hook.
	Hook func(ctx context.Context, libre float64) error
	// Dormir espera el tiempo indicado (time.Sleep en produccion).
	Dormir func(time.Duration)
	// Registrar anota un suceso (log).
	Registrar func(Evento)
	// Ahora devuelve la hora actual.
	Ahora func() time.Time
	// ActualizarEstado guarda el ultimo credito libre leido.
	ActualizarEstado func(libre float64, ahora time.Time)
	// MarcarDisparado anota que el apagado se ejecuto.
	MarcarDisparado func(detenidoEn time.Time)
}

// Vigilar ejecuta el bucle de la guardia hasta que se dispara el
// apagado o el contexto se cancela. Devuelve nil cuando el apagado se
// ejecuto, ErrAppDetenida o ErrUmbralYaAlcanzado cuando hay que salir
// sin apagar nada, o un error cuando algo fallo.
func Vigilar(ctx context.Context, cfg Config, deps Dependencias) error {
	// Prechequeo: si la app ya esta detenida, no hay nada que vigilar.
	estado, err := deps.EstadoApp(ctx)
	if err != nil {
		return fmt.Errorf("no se pudo consultar el estado de la app: %w", err)
	}
	if estado == "stopped" || estado == "disabled" {
		return ErrAppDetenida
	}

	intervalo := time.Duration(cfg.IntervaloSegundos) * time.Second
	primera := true
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		libre, err := consultarConReintentos(ctx, cfg, deps)
		if err != nil {
			deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "error", Mensaje: "no se pudo consultar el credito (" + err.Error() + "); se sigue vigilando sin apagar"})
			deps.Dormir(intervalo)
			continue
		}
		deps.ActualizarEstado(libre, deps.Ahora())
		deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "chequeo", Mensaje: fmt.Sprintf("credito libre $%.2f (umbral $%.2f)", libre, cfg.LibreMinimo), Libre: libre})
		if libre > cfg.LibreMinimo {
			primera = false
			deps.Dormir(intervalo)
			continue
		}
		if primera {
			// La primera lectura ya esta por debajo del umbral: la app
			// puede haberse prendido a proposito para sacar cosas con
			// ese credito. No se apaga nada.
			return ErrUmbralYaAlcanzado
		}
		disparado, err := secuenciaApagado(ctx, cfg, deps, libre)
		if err != nil {
			return err
		}
		if disparado {
			return nil
		}
		// El apagado se aborto (hook con --abortar-si-hook-falla):
		// se sigue vigilando y se reintentara en el siguiente intervalo.
		primera = false
		deps.Dormir(intervalo)
	}
}

// consultarConReintentos consulta el credito libre hasta 3 veces, con
// 10 s entre intentos. Si falla las 3, devuelve el ultimo error.
func consultarConReintentos(ctx context.Context, cfg Config, deps Dependencias) (float64, error) {
	var err error
	for intento := 0; intento < 3; intento++ {
		var libre float64
		libre, err = deps.Libre(ctx)
		if err == nil {
			return libre, nil
		}
		if intento < 2 {
			deps.Dormir(10 * time.Second)
		}
	}
	return 0, err
}

// secuenciaApagado ejecuta el apagado: hook, espera de gracia, sondeo
// por si la app se detiene sola y parada en seco si sigue prendida.
// Devuelve true si el apagado se ejecuto (la app quedo detenida).
func secuenciaApagado(ctx context.Context, cfg Config, deps Dependencias, libre float64) (bool, error) {
	inicioSenal := deps.Ahora()
	if deps.Hook != nil {
		deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "hook", Mensaje: "ejecutando el hook antes del apagado"})
		if err := deps.Hook(ctx, libre); err != nil {
			deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "hook_fallo", Mensaje: err.Error()})
			if cfg.AbortarSiHookFalla {
				deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "apagado_abortado", Mensaje: "el hook fallo y --abortar-si-hook-falla esta activo; se reintentara en el siguiente intervalo"})
				return false, nil
			}
			deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "hook_ignorado", Mensaje: "el hook fallo; se sigue con el apagado de todos modos"})
		}
	}
	deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "espera", Mensaje: fmt.Sprintf("esperando %d s de gracia para que la app guarde", cfg.EsperaSegundos)})
	deps.Dormir(time.Duration(cfg.EsperaSegundos) * time.Second)
	esperaMaxima := time.Duration(cfg.EsperaMaximaSegundos) * time.Second
	for {
		estado, err := deps.EstadoApp(ctx)
		if err == nil && (estado == "stopped" || estado == "disabled") {
			deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "parada", Mensaje: "la app se detuvo sola durante la espera"})
			deps.MarcarDisparado(deps.Ahora())
			return true, nil
		}
		if deps.Ahora().Sub(inicioSenal) >= esperaMaxima {
			break
		}
		deps.Dormir(5 * time.Second)
	}
	deps.Registrar(Evento{Momento: deps.Ahora(), Tipo: "parada", Mensaje: "la app sigue prendida tras la espera maxima; se detiene en seco por la API de Modal"})
	if err := deps.Detener(ctx); err != nil {
		return false, fmt.Errorf("no se pudo detener la app: %w", err)
	}
	deps.MarcarDisparado(deps.Ahora())
	return true, nil
}

// ProcesoVivo dice si un proceso con ese pid sigue corriendo.
func ProcesoVivo(pid int) bool {
	if pid <= 0 {
		return false
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/NH")
		salida, err := cmd.Output()
		if err != nil {
			return false
		}
		for _, linea := range strings.Split(string(salida), "\n") {
			campos := strings.Fields(linea)
			if len(campos) >= 2 && campos[1] == strconv.Itoa(pid) {
				return true
			}
		}
		return false
	}
	cmd := exec.Command("kill", "-0", strconv.Itoa(pid))
	return cmd.Run() == nil
}

// MatarProceso termina un proceso por su pid.
func MatarProceso(pid int) error {
	if runtime.GOOS == "windows" {
		return exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/F").Run()
	}
	return exec.Command("kill", strconv.Itoa(pid)).Run()
}
