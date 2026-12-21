package cmd

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/costos"
	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/estado"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
	"github.com/ThowiLabs/modal-cuentas-go/proyectos"
)

// proyectoEstimarJSON es la salida de `proyectos estimar --json`.
type proyectoEstimarJSON struct {
	Archivo       string  `json:"archivo"`
	App           string  `json:"app"`
	GPU           string  `json:"gpu"`
	TarifaPorHora float64 `json:"tarifa_por_hora"`
	Horas         float64 `json:"horas"`
	CostoEstimado float64 `json:"costo_estimado"`
	Cuenta        string  `json:"cuenta,omitempty"`
	Libre         float64 `json:"libre,omitempty"`
	Alcanza       bool    `json:"alcanza"`
}

// proyectoDesplegarJSON es un item de `proyectos desplegar --json`.
type proyectoDesplegarJSON struct {
	Cuenta         string  `json:"cuenta"`
	App            string  `json:"app"`
	Archivo        string  `json:"archivo"`
	GPU            string  `json:"gpu"`
	CostoEstimado  float64 `json:"costo_estimado"`
	Desplegado     bool    `json:"desplegado"`
	Seco           bool    `json:"seco,omitempty"`
	URL            string  `json:"url,omitempty"`
	URLLista       bool    `json:"url_lista,omitempty"`
	EsperaSegundos float64 `json:"espera_segundos,omitempty"`
	Salida         string  `json:"salida,omitempty"`
}

// proyectoEscaneadoJSON es un item de `proyectos listar --escanear --json`.
type proyectoEscaneadoJSON struct {
	Archivo string `json:"archivo"`
	App     string `json:"app"`
}
type proyectoVolumenJSON struct {
	Cuenta      string `json:"cuenta"`
	Volumen     string `json:"volumen"`
	ID          string `json:"id"`
	Creado      string `json:"creado"`
	Tamano      string `json:"tamano,omitempty"`
	TamanoBytes uint64 `json:"tamano_bytes,omitempty"`
	Archivos    int    `json:"archivos,omitempty"`
	Parcial     bool   `json:"parcial,omitempty"`
}

// Proyectos ejecuta el subcomando proyectos: desplegar, estimar, listar
// y volumenes.
//
// El despliegue es REMOTO, en un Sandbox de Modal con el SDK de Go
// (ver internal/modalapi/despliegue.go): el SDK no cubre el despliegue
// de funciones y definirlas seguira siendo exclusivo de Python, asi
// que el `modal deploy` real corre dentro de un sandbox, sin el CLI
// de Python en esta maquina. El sandbox factura tiempo de ejecucion
// a la cuenta. Cuando Modal publique una forma de desplegar desde Go,
// este comando se reescribira sobre ella.
func Proyectos(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos <desplegar|estimar|listar|volumenes>")
		os.Exit(2)
	}
	switch args[0] {
	case "desplegar":
		proyectosDesplegar(args[1:])
	case "estimar":
		proyectosEstimar(args[1:])
	case "listar":
		proyectosListar(args[1:])
	case "volumenes":
		proyectosVolumenes(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: proyectos %s\n", args[0])
		os.Exit(2)
	}
}

// costoEstimadoProyecto lee el archivo del proyecto, detecta su GPU y
// devuelve el costo estimado de correrla `horas` horas, con la GPU y el
// nombre de la app detectados.
func costoEstimadoProyecto(archivo string, gpuFlag string, horas float64) (costo float64, gpu, nombreApp string, err error) {
	datos, err := os.ReadFile(archivo)
	if err != nil {
		return 0, "", "", fmt.Errorf("no se pudo leer el proyecto %q: %w", archivo, err)
	}
	contenido := string(datos)
	gpu = gpuFlag
	if gpu == "" {
		gpu = costos.DetectarGPU(contenido)
	}
	if gpu == "" {
		return 0, "", "", fmt.Errorf("no se detecto ninguna GPU en %s; indica una con --gpu (T4, L4 o L40S)", archivo)
	}
	costo, err = costos.Estimar(gpu, horas)
	if err != nil {
		return 0, gpu, "", err
	}
	nombreApp = proyectos.DetectarNombreApp(contenido)
	return costo, gpu, nombreApp, nil
}

// verificarCredito comprueba que el libre de la cuenta cubra el costo
// estimado. Devuelve el libre y, si no alcanza, un error que sugiere
// las cuentas con crédito usable suficiente para el costo.
func verificarCredito(ctx context.Context, lista []cuentas.Perfil, limites cuentas.Limites, presupuesto, costo float64, perfil cuentas.Perfil) (float64, error) {
	cliente, err := cliente(ctx, perfil)
	if err != nil {
		return 0, err
	}
	defer cliente.Cerrar()
	resumen, err := cliente.ResumenCredito(ctx)
	if err != nil {
		return 0, err
	}
	libre := presupuesto - resumen.Gastado
	if libre >= costo {
		return libre, nil
	}
	usables := usablesCuentas(lista, limites)
	delete(usables, perfil.Nombre)
	if s := cuentas.ResumenUsables(usables, costo); s != "" {
		return libre, fmt.Errorf("la cuenta %s tiene %s libre y el costo estimado es %s; no alcanza. Cuentas con crédito usable suficiente: %s",
			perfil.Nombre, dinero(libre), dinero(costo), s)
	}
	return libre, fmt.Errorf("la cuenta %s tiene %s libre y el costo estimado es %s; no alcanza, y ninguna otra cuenta tiene crédito usable suficiente",
		perfil.Nombre, dinero(libre), dinero(costo))
}

func proyectosEstimar(args []string) {
	fs := flag.NewFlagSet("proyectos estimar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "cuenta contra la que comparar el costo estimado (opcional)")
	autoFlag := fs.Bool("auto", false, "comparar contra la cuenta que elegiría el modo auto (la de menos crédito usable que alcance)")
	config := fs.String("config", "", "ruta del archivo .modal.toml a usar")
	gpuFlag := fs.String("gpu", "", "GPU a estimar (T4, L4 o L40S; por defecto: la detectada en el proyecto)")
	horas := fs.Float64("horas", 1, "horas de ejecucion a estimar")
	presupuestoFlag := fs.Float64("presupuesto", 0, "presupuesto mensual por cuenta en dolares")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos estimar <archivo.py|carpeta> [--cuenta NOMBRE] [--auto] [--gpu GPU] [--horas N] [--json]")
		fmt.Fprintln(os.Stderr, "Costo estimado de correr el proyecto, antes de desplegarlo. No despliega nada.")
		fmt.Fprintln(os.Stderr, "Con --cuenta o --auto (o el modo auto persistente) compara el costo con el crédito de esa cuenta.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	if *cuenta != "" && *autoFlag {
		salirError(fmt.Errorf("usa --cuenta o --auto, no los dos"))
	}
	archivo, err := resolverArchivoProyecto(fs.Arg(0))
	if err != nil {
		salirError(err)
	}
	costo, gpu, nombreApp, err := costoEstimadoProyecto(archivo, *gpuFlag, *horas)
	if err != nil {
		salirError(err)
	}
	salida := proyectoEstimarJSON{Archivo: archivo, App: nombreApp, GPU: gpu, TarifaPorHora: costos.Tarifas[gpu], Horas: *horas, CostoEstimado: costo, Alcanza: true}
	// Comparar contra una cuenta solo si se pidió (--cuenta, --auto)
	// o si el modo auto persistente está activo. Sin eso, estimar no
	// necesita archivo de cuentas y funciona sin él.
	comparar := *cuenta != "" || *autoFlag
	if !comparar {
		if rutaModo, _, errRuta := cuentas.ResolverToml(*config); errRuta == nil && modoAutoActivo(rutaModo) {
			comparar = true
		}
	}
	if comparar {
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
		var perfil cuentas.Perfil
		if *cuenta != "" {
			perfil, err = cuentas.Buscar(lista, *cuenta)
		} else {
			perfil, err = resolverCuentaUnica(lista, ruta, limites, opcionesCuenta{auto: true}, costo)
		}
		if err != nil {
			salirError(err)
		}
		libre, err := verificarCredito(context.Background(), lista, limites, presupuesto, costo, perfil)
		salida.Cuenta = perfil.Nombre
		salida.Libre = libre
		salida.Alcanza = err == nil
		if *enJSON {
			imprimirJSON(salida)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return
		}
		fmt.Printf("Proyecto %s (app %q): GPU %s, %s/h, %.1f h -> costo estimado %s.\n",
			archivo, nombreApp, gpu, dinero(costos.Tarifas[gpu]), *horas, dinero(costo))
		if err != nil {
			fmt.Printf("Cuenta %s: libre %s. NO ALCANZA: %v\n", perfil.Nombre, dinero(libre), err)
			os.Exit(1)
		}
		fmt.Printf("Cuenta %s: libre %s. Alcanza para el costo estimado.\n", perfil.Nombre, dinero(libre))
		return
	}
	if *enJSON {
		imprimirJSON(salida)
		return
	}
	fmt.Printf("Proyecto %s (app %q): GPU %s, %s/h, %.1f h -> costo estimado %s.\n",
		archivo, nombreApp, gpu, dinero(costos.Tarifas[gpu]), *horas, dinero(costo))
}

func proyectosDesplegar(args []string) {
	fs := flag.NewFlagSet("proyectos desplegar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "cuenta con la que desplegar (por defecto: la activa, el modo auto o el selector)")
	autoFlag := fs.Bool("auto", false, "elegir solo la cuenta con menos crédito usable que alcance (una vez; no cambia la configuración)")
	cuentasFlag := fs.String("cuentas", "", "varias cuentas separadas por comas, para desplegar el mismo proyecto en todas")
	config := fs.String("config", "", "ruta del archivo .modal.toml a usar")
	gpuFlag := fs.String("gpu", "", "GPU para el costo estimado (por defecto: la detectada en el proyecto)")
	horas := fs.Float64("horas", 1, "horas de ejecucion para el costo estimado previo al despliegue")
	sinVerificacion := fs.Bool("sin-verificacion-credito", false, "desplegar sin verificar antes que el credito alcance")
	seco := fs.Bool("seco", false, "mostrar lo que se haria sin desplegar nada")
	soloUno := fs.Bool("solo-uno", false, "si hay tareas corriendo en alguna cuenta, detenerlas sin preguntar")
	sinGuardian := fs.Bool("sin-guardian", false, "no revisar si hay tareas corriendo antes de desplegar")
	sinEsperar := fs.Bool("sin-esperar", false, "no esperar a que la URL de la app responda tras desplegar")
	esperaSegundos := fs.Int("espera-segundos", 120, "segundos maximos esperando a que la URL responda")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos desplegar <archivo.py|carpeta> [--cuenta NOMBRE | --cuentas A,B | --auto] [--gpu GPU] [--horas N] [--sin-verificacion-credito] [--seco] [--solo-uno] [--sin-guardian] [--sin-esperar] [--espera-segundos N] [--json]")
		fmt.Fprintln(os.Stderr, "Despliega un proyecto de Modal (Python) con la cuenta indicada, o con varias a la vez.")
		fmt.Fprintln(os.Stderr, "Sin --cuenta ni --cuentas, usa la cuenta activa, el modo auto ([modo] auto = true) o el selector si hay terminal.")
		fmt.Fprintln(os.Stderr, "Antes de desplegar verifica que el credito libre cubra el costo estimado de --horas horas de la GPU del proyecto.")
		fmt.Fprintln(os.Stderr, "El guardián revisa si hay tareas corriendo en alguna cuenta: con terminal pregunta si detenerlas, con --solo-uno las detiene sin preguntar, y sin terminal y sin --solo-uno cancela con error.")
		fmt.Fprintln(os.Stderr, "Tras desplegar espera a que la URL responda (120 s por defecto) y dice cuánto tardó; --sin-esperar lo salta.")
		fmt.Fprintln(os.Stderr, "El despliegue corre en un Sandbox de Modal (sin el CLI de Python en esta maquina); el sandbox factura tiempo de ejecucion a la cuenta.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	if *cuenta != "" && *cuentasFlag != "" {
		salirError(fmt.Errorf("usa --cuenta o --cuentas, no las dos"))
	}
	if *cuenta != "" && *autoFlag {
		salirError(fmt.Errorf("usa --cuenta o --auto, no los dos"))
	}
	if *cuentasFlag != "" && *autoFlag {
		salirError(fmt.Errorf("usa --cuentas o --auto, no los dos"))
	}
	rutaProyecto := fs.Arg(0)

	lista, presupuesto, rutaCuentas, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}

	archivo, err := resolverArchivoProyecto(rutaProyecto)
	if err != nil {
		salirError(err)
	}

	// Costo estimado (una vez, el proyecto es el mismo para todas).
	// Se calcula antes de resolver la cuenta porque el modo auto
	// necesita el costo para elegir.
	costo, gpu, nombreApp, err := costoEstimadoProyecto(archivo, *gpuFlag, *horas)
	if err != nil {
		salirError(err)
	}

	var nombresCuentas []string
	limites, err := cuentas.LeerLimites(rutaCuentas)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	if *cuentasFlag != "" {
		for _, n := range strings.Split(*cuentasFlag, ",") {
			if n = strings.TrimSpace(n); n != "" {
				nombresCuentas = append(nombresCuentas, n)
			}
		}
	} else {
		perfilUnico, err := resolverCuentaUnica(lista, rutaCuentas, limites, opcionesCuenta{cuenta: *cuenta, auto: *autoFlag}, costo)
		if err != nil {
			salirError(err)
		}
		nombresCuentas = []string{perfilUnico.Nombre}
	}
	var perfilesDestino []cuentas.Perfil
	for _, n := range nombresCuentas {
		p, err := cuentas.Buscar(lista, n)
		if err != nil {
			salirError(err)
		}
		perfilesDestino = append(perfilesDestino, p)
	}
	// Con --json el progreso va a stderr para que stdout sea solo JSON.
	imprimir := func(format string, a ...any) {
		if *enJSON {
			fmt.Fprintf(os.Stderr, format, a...)
		} else {
			fmt.Printf(format, a...)
		}
	}
	imprimir("Costo estimado: GPU %s, %.1f h -> %s por cuenta.\n", gpu, *horas, dinero(costo))
	// Guardián: antes de verificar el crédito y antes del --seco.
	// En seco solo informa, nunca detiene nada.
	if !*sinGuardian {
		if err := aplicarGuardian(lista, *soloUno, *seco); err != nil {
			salirError(err)
		}
	}
	resultados := []proyectoDesplegarJSON{}
	if *seco {
		for _, p := range perfilesDestino {
			imprimir("[seco] Se desplegaria %s en la cuenta %s (sandbox de Modal).\n", archivo, p.Nombre)
			resultados = append(resultados, proyectoDesplegarJSON{Cuenta: p.Nombre, App: nombreApp, Archivo: archivo, GPU: gpu, CostoEstimado: costo, Seco: true})
		}
		imprimir("No se desplego nada (--seco).\n")
		if *enJSON {
			imprimirJSON(resultados)
		}
		return
	}

	for _, p := range perfilesDestino {
		r := proyectoDesplegarJSON{Cuenta: p.Nombre, App: nombreApp, Archivo: archivo, GPU: gpu, CostoEstimado: costo}
		if !*sinVerificacion {
			libre, err := verificarCredito(context.Background(), lista, limites, presupuesto, costo, p)
			if err != nil {
				salirError(fmt.Errorf("cuenta %s: %w", p.Nombre, err))
			}
			imprimir("Cuenta %s: libre %s, alcanza para %s.\n", p.Nombre, dinero(libre), dinero(costo))
		}
		imprimir("Desplegando en un Sandbox de Modal (cuenta %s)...\n", p.Nombre)
		ctxDespliegue, cancelar := context.WithTimeout(context.Background(), 65*time.Minute)
		clienteDespliegue, err := cliente(ctxDespliegue, p)
		if err != nil {
			cancelar()
			salirError(fmt.Errorf("no se pudo conectar con la cuenta %s: %w", p.Nombre, err))
		}
		var salida bytes.Buffer
		var destino io.Writer = os.Stdout
		if *enJSON {
			destino = &salida
		}
		err = clienteDespliegue.DesplegarRemoto(ctxDespliegue, archivo, destino)
		clienteDespliegue.Cerrar()
		cancelar()
		if err != nil {
			salirError(fmt.Errorf("despliegue remoto fallo en la cuenta %s: %w", p.Nombre, err))
		}
		r.Desplegado = true
		r.Salida = salida.String()
		imprimir("Despliegue terminado en la cuenta %s.\n", p.Nombre)
		url, ruta, err := registrarDespliegue(p, rutaProyecto, archivo, nombreApp)
		if err != nil {
			fmt.Fprintf(os.Stderr, "aviso: no se pudo registrar el despliegue: %v\n", err)
		} else {
			r.URL = url
			imprimir("Despliegue registrado en %s\n", ruta)
			if url != "" {
				imprimir("URL: %s\n", url)
			}
		}
		// Esperar a que la URL responda, salvo --sin-esperar.
		if !*sinEsperar {
			if r.URL == "" {
				imprimir("La app no tiene URL web; no hay nada que esperar.\n")
			} else {
				tardó, lista := esperarURL(r.URL, time.Duration(*esperaSegundos)*time.Second)
				r.URLLista = lista
				r.EsperaSegundos = tardó.Round(time.Second).Seconds()
				if lista {
					imprimir("Listo, tardó %s — %s\n", tardó.Round(time.Second), r.URL)
				} else {
					imprimir("Desplegado, pero la URL no respondió en %s.\n", time.Duration(*esperaSegundos)*time.Second)
				}
			}
		}
		resultados = append(resultados, r)
	}
	if *enJSON {
		imprimirJSON(resultados)
	}
}

// registrarDespliegue busca la URL de la app recien desplegada (si se
// detecto su nombre) y guarda el despliegue en despliegues.json junto
// al ejecutable. Si no se puede resolver la URL, se registra igual sin
// URL: el registro dice en que cuenta quedo el proyecto. Devuelve la
// URL y la ruta del registro.
func registrarDespliegue(perfil cuentas.Perfil, rutaProyecto, archivo, nombreApp string) (string, string, error) {
	url := ""
	if nombreApp != "" {
		ctx := context.Background()
		if cliente, err := cliente(ctx, perfil); err == nil {
			defer cliente.Cerrar()
			if app, err := cliente.BuscarApp(ctx, nombreApp); err == nil {
				if urls := cliente.URLsWeb(ctx, app); len(urls) > 0 {
					url = urls[0]
				}
			}
		}
	}
	proyecto := filepath.Base(rutaProyecto)
	ruta, err := estado.RegistrarDespliegue(estado.Despliegue{
		Fecha:    time.Now(),
		Proyecto: proyecto,
		Archivo:  archivo,
		Cuenta:   perfil.Nombre,
		App:      nombreApp,
		URL:      url,
	})
	if err != nil {
		return url, "", err
	}
	return url, ruta, nil
}

// proyectosListar muestra el registro local de despliegues: en que cuenta
// quedo cada proyecto y su URL. Con --escanear <carpeta> escanea el
// disco en busca de archivos .py que parecen apps de Modal (port de
// find_projects de modal-cuentas, Python).
func proyectosListar(args []string) {
	fs := flag.NewFlagSet("proyectos listar", flag.ExitOnError)
	escanear := fs.String("escanear", "", "carpeta a escanear en busca de proyectos de Modal (en vez del registro de despliegues)")
	profundidad := fs.Int("profundidad", 2, "niveles de carpetas a mirar al escanear")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos listar [--json]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go proyectos listar --escanear <carpeta> [--profundidad N] [--json]")
		fmt.Fprintln(os.Stderr, "Registro local de despliegues (despliegues.json junto al ejecutable), o escaneo de proyectos en disco con --escanear.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if *escanear != "" {
		hallazgos, err := proyectos.Escanear(*escanear, *profundidad)
		if err != nil {
			salirError(err)
		}
		if *enJSON {
			salida := []proyectoEscaneadoJSON{}
			for _, h := range hallazgos {
				salida = append(salida, proyectoEscaneadoJSON{Archivo: h.Archivo, App: h.App})
			}
			imprimirJSON(salida)
			return
		}
		if len(hallazgos) == 0 {
			fmt.Printf("No hay proyectos de Modal en %s.\n", *escanear)
			return
		}
		fmt.Printf("%-32s  %s\n", "APP", "ARCHIVO")
		for _, h := range hallazgos {
			fmt.Printf("%-32s  %s\n", h.App, h.Archivo)
		}
		return
	}
	lista, err := estado.LeerDespliegues()
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		if lista == nil {
			lista = []estado.Despliegue{}
		}
		imprimirJSON(lista)
		return
	}
	if len(lista) == 0 {
		fmt.Println("No hay despliegues registrados todavia. `proyectos desplegar` registra cada despliegue aqui.")
		return
	}
	fmt.Printf("%-20s %-28s %-28s %-32s  %s\n", "FECHA", "PROYECTO", "CUENTA", "APP", "URL")
	for _, d := range lista {
		fmt.Printf("%-20s %-28s %-28s %-32s  %s\n",
			d.Fecha.Format("2006-01-02 15:04"), d.Proyecto, d.Cuenta, d.App, d.URL)
	}
}

// proyectosVolumenes lista los volumenes de cada cuenta y cuanto ocupan.
// Sin --con-tamano solo lista nombre, id y fecha; con --con-tamano suma
// los archivos de cada volumen (mas lento).
func proyectosVolumenes(args []string) {
	fs := flag.NewFlagSet("proyectos volumenes", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "listar solo esta cuenta")
	autoFlag := fs.Bool("auto", false, "listar solo la cuenta que elegiría el modo auto")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	conTamano := fs.Bool("con-tamano", false, "calcular tambien cuanto ocupa cada volumen sumando sus archivos (mas lento)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos volumenes [--cuenta NOMBRE] [--auto] [--config RUTA] [--con-tamano] [--json]")
		fmt.Fprintln(os.Stderr, "Volumenes de cada cuenta. La API no expone el tamano como campo: con --con-tamano se suma archivo por archivo (RPC VolumeListFiles, recursivo).")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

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

	type volsDeCuenta struct {
		vols     []modalapi.Volumen
		tamanos  map[string]uint64
		archivos map[string]int
		parcial  map[string]bool
	}
	resultados := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) (volsDeCuenta, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return volsDeCuenta{}, err
		}
		defer cliente.Cerrar()
		vols, err := cliente.ListarVolumenes(ctx)
		if err != nil {
			return volsDeCuenta{}, err
		}
		res := volsDeCuenta{vols: vols, tamanos: map[string]uint64{}, archivos: map[string]int{}, parcial: map[string]bool{}}
		if *conTamano {
			for _, v := range vols {
				tamano, n, parcial, err := cliente.TamanoVolumen(ctx, v.ID)
				if err != nil {
					fmt.Fprintf(os.Stderr, "%s: volumen %q: %v\n", p.Nombre, v.Nombre, err)
					continue
				}
				res.tamanos[v.ID] = tamano
				res.archivos[v.ID] = n
				res.parcial[v.ID] = parcial
			}
		}
		return res, nil
	})

	if *enJSON {
		salida := []proyectoVolumenJSON{}
		for _, r := range resultados {
			if r.Error != nil {
				fmt.Fprintf(os.Stderr, "%-28s error: %v\n", r.Perfil.Nombre, r.Error)
				continue
			}
			for _, v := range r.Valor.vols {
				item := proyectoVolumenJSON{Cuenta: r.Perfil.Nombre, Volumen: v.Nombre, ID: v.ID, Creado: v.Creado.Format("2006-01-02")}
				if *conTamano {
					if t, ok := r.Valor.tamanos[v.ID]; ok {
						item.TamanoBytes = t
						item.Tamano = costos.FormatoTamano(t)
						if r.Valor.parcial[v.ID] {
							item.Tamano = "~" + item.Tamano
							item.Parcial = true
						}
						item.Archivos = r.Valor.archivos[v.ID]
					}
				}
				salida = append(salida, item)
			}
		}
		imprimirJSON(salida)
		return
	}

	fmt.Printf("%-28s %-32s %-24s %-12s %10s %8s\n", "CUENTA", "VOLUMEN", "ID", "CREADO", "TAMANO", "ARCHIVOS")
	for _, r := range resultados {
		if r.Error != nil {
			fmt.Printf("%-28s error: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		if len(r.Valor.vols) == 0 {
			fmt.Printf("%-28s (sin volumenes)\n", r.Perfil.Nombre)
			continue
		}
		for _, v := range r.Valor.vols {
			tamano, archivos := "?", "?"
			if *conTamano {
				if t, ok := r.Valor.tamanos[v.ID]; ok {
					tamano = costos.FormatoTamano(t)
					if r.Valor.parcial[v.ID] {
						tamano = "~" + tamano
					}
					archivos = fmt.Sprintf("%d", r.Valor.archivos[v.ID])
				}
			}
			fmt.Printf("%-28s %-32s %-24s %-12s %10s %8s\n",
				r.Perfil.Nombre, v.Nombre, v.ID, v.Creado.Format("2006-01-02"), tamano, archivos)
		}
	}
}

// resolverArchivoProyecto acepta un archivo .py o una carpeta. En una
// carpeta busca el .py que define una app de Modal (contiene "modal.App(").
func resolverArchivoProyecto(ruta string) (string, error) {
	info, err := os.Stat(ruta)
	if err != nil {
		return "", fmt.Errorf("el proyecto %q no existe", ruta)
	}
	if !info.IsDir() {
		if strings.HasSuffix(strings.ToLower(ruta), ".py") {
			return ruta, nil
		}
		return "", fmt.Errorf("el proyecto %q no es un archivo .py ni una carpeta", ruta)
	}
	entradas, err := os.ReadDir(ruta)
	if err != nil {
		return "", fmt.Errorf("no se pudo leer la carpeta %q: %w", ruta, err)
	}
	var candidatos []string
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".py") {
			continue
		}
		p := filepath.Join(ruta, e.Name())
		datos, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if strings.Contains(string(datos), "modal.App(") {
			candidatos = append(candidatos, p)
		}
	}
	if len(candidatos) == 0 {
		return "", fmt.Errorf("en la carpeta %q no hay ningun .py que defina una app de Modal (modal.App()", ruta)
	}
	sort.Strings(candidatos)
	if len(candidatos) > 1 {
		fmt.Fprintln(os.Stderr, "Hay varios archivos con app de Modal; se usa el primero. Pasa el archivo directamente para elegir otro:")
		for _, c := range candidatos {
			fmt.Fprintf(os.Stderr, "  %s\n", c)
		}
	}
	return candidatos[0], nil
}
