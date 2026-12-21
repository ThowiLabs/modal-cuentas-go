package modalapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/costos"
	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
)

// Operaciones de varias cuentas en paralelo, para paneles y
// scripts: una entrada por cuenta, ordenadas por nombre, y una
// cuenta que falla no tumba a las demas (su entrada lleva Error).

// CreditoCuenta es el credito de una cuenta con su usable ya
// calculado contra su limite.
type CreditoCuenta struct {
	Cuenta  string
	Resumen *Resumen // nil si Error
	Limite  float64
	Usable  float64
	Error   error
}

// CreditoDeCuentas consulta el credito de varias cuentas en
// paralelo. limites puede ser el cero (Limites{}): cada cuenta usa
// el limite por defecto.
func CreditoDeCuentas(ctx context.Context, perfiles []cuentas.Perfil, limites cuentas.Limites) []CreditoCuenta {
	salida := make([]CreditoCuenta, len(perfiles))
	var wg sync.WaitGroup
	for i, perfil := range perfiles {
		wg.Add(1)
		go func(i int, perfil cuentas.Perfil) {
			defer wg.Done()
			salida[i].Cuenta = perfil.Nombre
			salida[i].Limite = limites.Para(perfil.Nombre)
			cliente, err := Nuevo(ctx, perfil)
			if err != nil {
				salida[i].Error = err
				return
			}
			defer cliente.Cerrar()
			resumen, err := cliente.ResumenCredito(ctx)
			if err != nil {
				salida[i].Error = err
				return
			}
			salida[i].Resumen = resumen
			salida[i].Usable = costos.UsableConLimite(resumen.Gastado, salida[i].Limite)
		}(i, perfil)
	}
	wg.Wait()
	sort.Slice(salida, func(i, j int) bool { return salida[i].Cuenta < salida[j].Cuenta })
	return salida
}

// UsablesDeCuentas devuelve el usable por cuenta (solo las que se
// pudieron consultar), listo para cuentas.ResolverUnica en modo
// auto y para cuentas.EvaluarAlarmas.
func UsablesDeCuentas(ctx context.Context, perfiles []cuentas.Perfil, limites cuentas.Limites) map[string]float64 {
	usables := map[string]float64{}
	for _, c := range CreditoDeCuentas(ctx, perfiles, limites) {
		if c.Error == nil {
			usables[c.Cuenta] = c.Usable
		}
	}
	return usables
}

// VerificarToken comprueba un token suelto contra la API y devuelve
// su informacion (workspace, caducidad). Es el paso previo a guardar
// una cuenta nueva, venga de un formulario o del flujo de login.
func VerificarToken(ctx context.Context, tokenID, tokenSecret string) (*InfoToken, error) {
	cliente, err := NuevoConToken(ctx, tokenID, tokenSecret)
	if err != nil {
		return nil, err
	}
	defer cliente.Cerrar()
	return cliente.InfoToken(ctx)
}

// VerificacionCuenta es el resultado de verificar el token de una
// cuenta en VerificarCuentas.
type VerificacionCuenta struct {
	Cuenta string
	Info   *InfoToken // nil si Error
	Error  error
}

// VerificarCuentas comprueba en paralelo que el token de cada
// cuenta sigue vivo.
func VerificarCuentas(ctx context.Context, perfiles []cuentas.Perfil) []VerificacionCuenta {
	salida := make([]VerificacionCuenta, len(perfiles))
	var wg sync.WaitGroup
	for i, perfil := range perfiles {
		wg.Add(1)
		go func(i int, perfil cuentas.Perfil) {
			defer wg.Done()
			salida[i].Cuenta = perfil.Nombre
			salida[i].Info, salida[i].Error = VerificarToken(ctx, perfil.TokenID, perfil.TokenSecret)
		}(i, perfil)
	}
	wg.Wait()
	sort.Slice(salida, func(i, j int) bool { return salida[i].Cuenta < salida[j].Cuenta })
	return salida
}

// TareaCorriendo es una app con contenedores corriendo ahora.
type TareaCorriendo struct {
	Cuenta string
	App    string
	ID     string
	Tareas int32
}

// TareasCorriendo lista, entre todas las cuentas, las apps con
// contenedores corriendo ahora (la comprobacion previa a desplegar
// del guardian del CLI). Las cuentas que fallan se devuelven aparte.
func TareasCorriendo(ctx context.Context, perfiles []cuentas.Perfil) (corriendo []TareaCorriendo, fallos []AppsDeCuenta) {
	for _, r := range ListarAppsDeCuentas(ctx, perfiles) {
		if r.Error != nil {
			fallos = append(fallos, r)
			continue
		}
		for _, app := range r.Apps {
			if app.Tareas > 0 {
				corriendo = append(corriendo, TareaCorriendo{Cuenta: r.Cuenta, App: app.Nombre, ID: app.ID, Tareas: app.Tareas})
			}
		}
	}
	return corriendo, fallos
}

// EsperarURL sondea una URL hasta que responde 2xx/3xx o se agota el
// timeout, y devuelve cuanto tardo. Es la espera tras desplegar.
func EsperarURL(ctx context.Context, url string, timeout time.Duration) (time.Duration, error) {
	inicio := time.Now()
	cliente := &http.Client{Timeout: 10 * time.Second}
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return 0, err
		}
		resp, err := cliente.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				return time.Since(inicio), nil
			}
		}
		if time.Since(inicio) >= timeout {
			return time.Since(inicio), fmt.Errorf("la URL %s no respondio en %s", url, timeout)
		}
		select {
		case <-ctx.Done():
			return time.Since(inicio), ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}
