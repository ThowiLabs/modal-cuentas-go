// Esperar a que la URL de una app recién desplegada responda.
package cmd

import (
	"net/http"
	"time"
)

// esperarURL sondea la URL con GET hasta que responda 2xx o 3xx o se
// agote el timeout. Devuelve cuánto tardó y si respondió.
func esperarURL(url string, timeout time.Duration) (time.Duration, bool) {
	inicio := time.Now()
	limite := inicio.Add(timeout)
	cliente := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	for {
		resp, err := cliente.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				return time.Since(inicio), true
			}
		}
		restante := time.Until(limite)
		if restante <= 0 {
			return time.Since(inicio), false
		}
		if restante < 2*time.Second {
			time.Sleep(restante)
		} else {
			time.Sleep(2 * time.Second)
		}
	}
}
