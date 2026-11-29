package cmd

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/internal/estado"
)

// Los esquemas JSON tienen que ser estables: estos tests fijan los
// campos de cada comando con --json. Si cambia un campo, hay que
// actualizar el test y la documentacion a la vez.
func TestJSONCredito(t *testing.T) {
	salida := []creditoJSON{
		{Cuenta: "cuenta-x", Gastado: 3.53, Libre: 26.47, Limite: 29, Usable: 25.47, Presupuesto: 30, CobroReal: 0, CreditosAplicados: 0},
		{Cuenta: "cuenta-y", Error: "la API no responde"},
	}
	datos, err := json.Marshal(salida)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(datos)
	for _, campo := range []string{`"cuenta"`, `"gastado"`, `"libre"`, `"limite"`, `"usable"`, `"presupuesto"`, `"cobro_real"`, `"creditos_aplicados"`, `"error"`} {
		if !strings.Contains(texto, campo) {
			t.Errorf("falta el campo %s en %s", campo, texto)
		}
	}
}

func TestJSONCreditoTotal(t *testing.T) {
	salida := creditoTotalJSON{
		Cuentas:           []creditoJSON{{Cuenta: "cuenta-x", Gastado: 1, Libre: 29, Limite: 29, Usable: 28, Presupuesto: 30}},
		Totales:           totalesJSON{Gastado: 1, Libre: 29, Usable: 28},
		ProyeccionesHoras: []proyeccionJSON{{GPU: "L4", Horas: 25, TarifaPorHora: 1.12}},
	}
	datos, err := json.Marshal(salida)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(datos)
	for _, campo := range []string{`"cuentas"`, `"totales"`, `"proyecciones_horas"`, `"gpu"`, `"horas"`, `"tarifa_por_hora"`} {
		if !strings.Contains(texto, campo) {
			t.Errorf("falta el campo %s en %s", campo, texto)
		}
	}
}

func TestJSONCuentas(t *testing.T) {
	lista := []cuentaListaJSON{{Cuenta: "cuenta-x", Limite: 29, Origen: "global", Activa: true}}
	datos, err := json.Marshal(lista)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"cuenta"`, `"limite"`, `"origen"`, `"activa"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
	limites := limitesListaJSON{PorDefecto: 29, Limites: []limiteJSON{{Cuenta: "cuenta-x", Limite: 29, Origen: "global"}}}
	datos, err = json.Marshal(limites)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"por_defecto"`, `"limites"`, `"origen"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
	sinUso := []cuentaSinUsoJSON{{Cuenta: "cuenta-x", Gastado: 0, Libre: 30, Estado: "sin uso (gasto cero)"}}
	datos, err = json.Marshal(sinUso)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"cuenta"`, `"gastado"`, `"libre"`, `"estado"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
}

func TestJSONApps(t *testing.T) {
	app := appJSON{Cuenta: "cuenta-x", App: "mi-app", ID: "ap-1", Estado: "deployed", Tareas: 2, URLs: []string{"https://ejemplo.modal.run"}, Funciones: []string{"serve"}}
	datos, err := json.Marshal(app)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"cuenta"`, `"app"`, `"id"`, `"estado"`, `"tareas"`, `"urls"`, `"funciones"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
	detenidas := appsDetenidasJSON{Detenidas: []appAccionJSON{{appJSON: app, Ejecutado: true}}, NoEncontradas: []string{"otra"}}
	datos, err = json.Marshal(detenidas)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"detenidas"`, `"ejecutado"`, `"no_encontradas"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
	registros := registrosSalidaJSON{Cuenta: "cuenta-x", App: "mi-app", Funcion: "serve", Registros: []registroJSON{{Fecha: time.Now().Format(time.RFC3339), Fuente: "stdout", Mensaje: "hola"}}}
	datos, err = json.Marshal(registros)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"cuenta"`, `"app"`, `"funcion"`, `"registros"`, `"fecha"`, `"fuente"`, `"mensaje"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
	url := appURLJSON{Cuenta: "cuenta-x", App: "mi-app", ID: "ap-1", URL: "https://ejemplo.modal.run", URLs: []string{"https://ejemplo.modal.run"}, Copiada: true}
	datos, err = json.Marshal(url)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"url"`, `"urls"`, `"copiada"`, `"abierta"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
}

func TestJSONProyectos(t *testing.T) {
	estimar := proyectoEstimarJSON{Archivo: "app.py", App: "mi-app", GPU: "L4", TarifaPorHora: 1.12, Horas: 2, CostoEstimado: 2.24, Cuenta: "cuenta-x", Libre: 25.47, Alcanza: true}
	datos, err := json.Marshal(estimar)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"archivo"`, `"app"`, `"gpu"`, `"tarifa_por_hora"`, `"horas"`, `"costo_estimado"`, `"cuenta"`, `"libre"`, `"alcanza"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
	desplegar := []proyectoDesplegarJSON{{Cuenta: "cuenta-x", App: "mi-app", Archivo: "app.py", GPU: "L4", CostoEstimado: 1.12, Desplegado: true, URL: "https://ejemplo.modal.run", Salida: "ok"}}
	datos, err = json.Marshal(desplegar)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"cuenta"`, `"app"`, `"archivo"`, `"gpu"`, `"costo_estimado"`, `"desplegado"`, `"url"`, `"salida"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
	volumenes := []proyectoVolumenJSON{{Cuenta: "cuenta-x", Volumen: "vol-1", ID: "vo-1", Creado: "2026-11-29", Tamano: "1.0 GiB", TamanoBytes: 1073741824, Archivos: 10}}
	datos, err = json.Marshal(volumenes)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"cuenta"`, `"volumen"`, `"id"`, `"creado"`, `"tamano"`, `"tamano_bytes"`, `"archivos"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
	lista := []estado.Despliegue{{Fecha: time.Now(), Proyecto: "proj", Archivo: "app.py", Cuenta: "cuenta-x", App: "mi-app", URL: "https://ejemplo.modal.run"}}
	datos, err = json.Marshal(lista)
	if err != nil {
		t.Fatal(err)
	}
	for _, campo := range []string{`"fecha"`, `"proyecto"`, `"archivo"`, `"cuenta"`, `"app"`, `"url"`} {
		if !strings.Contains(string(datos), campo) {
			t.Errorf("falta el campo %s en %s", campo, datos)
		}
	}
}
