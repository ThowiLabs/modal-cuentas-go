package cmd

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEsperarURLResponde(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	tardó, ok := esperarURL(srv.URL, 10*time.Second)
	if !ok {
		t.Errorf("deberia haber respondido")
	}
	if tardó > 5*time.Second {
		t.Errorf("tardo demasiado: %v", tardó)
	}
}

func TestEsperarURLRedirige(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/otro")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()
	if _, ok := esperarURL(srv.URL, 10*time.Second); !ok {
		t.Errorf("un 302 deberia contar como listo")
	}
}

func TestEsperarURLAgota(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	inicio := time.Now()
	_, ok := esperarURL(srv.URL, 3*time.Second)
	if ok {
		t.Errorf("un 500 no deberia contar como listo")
	}
	if time.Since(inicio) < 3*time.Second {
		t.Errorf("deberia haber esperado el timeout")
	}
}
