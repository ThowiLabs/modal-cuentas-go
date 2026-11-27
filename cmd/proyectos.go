package cmd

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/internal/costos"
	"github.com/ThowiLabs/modal-cuentas-go/internal/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/internal/estado"
	"github.com/ThowiLabs/modal-cuentas-go/internal/modalapi"
)

// Proyectos ejecuta el subcomando proyectos: desplegar, estimar, listar
// y volumenes.
//
// LIMITE: el despliegue nativo en Go no existe. El SDK oficial de Go lo
// dice en su propio README: "deploying Modal Functions [is] still handled
// in Python" y "defining Modal Functions will likely remain exclusive to
// Python". La definicion de funciones (modal.App, @app.function) solo
// existe en Python; el plano de control no ofrece una forma publica de
// registrar una app desde otro lenguaje.
//
// Lo que hace este comando es orquestar la via disponible: ejecuta
// `modal deploy` del CLI de Python instalado en esta maquina, con el
// perfil de cada cuenta pedida. No inventa ningun despliegue. Cuando Modal
// publique una forma de desplegar desde Go, este comando se reescribira
// sobre ella.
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
	nombreApp = detectarNombreApp(contenido)
	return costo, gpu, nombreApp, nil
}

var reNombreApp = regexp.MustCompile(`modal\.App\(\s*["']([^"']+)["']`)

// detectarNombreApp busca modal.App("nombre") en el codigo del proyecto.
func detectarNombreApp(contenido string) string {
	if m := reNombreApp.FindStringSubmatch(contenido); m != nil {
		return m[1]
	}
	return ""
}

// verificarCredito comprueba que el libre de la cuenta cubra el costo
// estimado. Devuelve el libre y un error si no alcanza.
func verificarCredito(ctx context.Context, perfil cuentas.Perfil, presupuesto, costo float64) (float64, error) {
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
	if libre < costo {
		return libre, fmt.Errorf("la cuenta %s tiene %s libre y el costo estimado es %s; no alcanza",
			perfil.Nombre, dinero(libre), dinero(costo))
	}
	return libre, nil
}

func proyectosEstimar(args []string) {
	fs := flag.NewFlagSet("proyectos estimar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "cuenta contra la que comparar el costo estimado (opcional)")
	config := fs.String("config", "", "ruta del archivo .modal.toml a usar")
	gpuFlag := fs.String("gpu", "", "GPU a estimar (T4, L4 o L40S; por defecto: la detectada en el proyecto)")
	horas := fs.Float64("horas", 1, "horas de ejecucion a estimar")
	presupuestoFlag := fs.Float64("presupuesto", 0, "presupuesto mensual por cuenta en dolares")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos estimar <archivo.py|carpeta> [--cuenta NOMBRE] [--gpu GPU] [--horas N]")
		fmt.Fprintln(os.Stderr, "Costo estimado de correr el proyecto, antes de desplegarlo. No despliega nada.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	archivo, err := resolverArchivoProyecto(fs.Arg(0))
	if err != nil {
		salirError(err)
	}
	costo, gpu, nombreApp, err := costoEstimadoProyecto(archivo, *gpuFlag, *horas)
	if err != nil {
		salirError(err)
	}
	fmt.Printf("Proyecto %s (app %q): GPU %s, %s/h, %.1f h -> costo estimado %s.\n",
		archivo, nombreApp, gpu, dinero(costos.Tarifas[gpu]), *horas, dinero(costo))
	if *cuenta == "" {
		return
	}
	lista, presupuestoArchivo, _, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	presupuesto := presupuestoArchivo
	if *presupuestoFlag > 0 {
		presupuesto = *presupuestoFlag
	}
	perfil, err := cuentas.Buscar(lista, *cuenta)
	if err != nil {
		salirError(err)
	}
	libre, err := verificarCredito(context.Background(), perfil, presupuesto, costo)
	if err != nil {
		fmt.Printf("Cuenta %s: libre %s. NO ALCANZA: %v\n", perfil.Nombre, dinero(libre), err)
		os.Exit(1)
	}
	fmt.Printf("Cuenta %s: libre %s. Alcanza para el costo estimado.\n", perfil.Nombre, dinero(libre))
}

func proyectosDesplegar(args []string) {
	fs := flag.NewFlagSet("proyectos desplegar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "cuenta con la que desplegar (obligatoria si no se usa --cuentas)")
	cuentasFlag := fs.String("cuentas", "", "varias cuentas separadas por comas, para desplegar el mismo proyecto en todas")
	config := fs.String("config", "", "ruta del archivo .modal.toml a usar")
	gpuFlag := fs.String("gpu", "", "GPU para el costo estimado (por defecto: la detectada en el proyecto)")
	horas := fs.Float64("horas", 1, "horas de ejecucion para el costo estimado previo al despliegue")
	sinVerificacion := fs.Bool("sin-verificacion-credito", false, "desplegar sin verificar antes que el credito alcance")
	seco := fs.Bool("seco", false, "mostrar lo que se haria sin desplegar nada")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos desplegar <archivo.py|carpeta> --cuenta NOMBRE | --cuentas A,B [--gpu GPU] [--horas N] [--sin-verificacion-credito] [--seco]")
		fmt.Fprintln(os.Stderr, "Despliega un proyecto de Modal (Python) con la cuenta indicada, o con varias a la vez.")
		fmt.Fprintln(os.Stderr, "Antes de desplegar verifica que el credito libre cubra el costo estimado de --horas horas de la GPU del proyecto.")
		fmt.Fprintln(os.Stderr, "En v1 el despliegue se delega al CLI de Python (`modal deploy`): el SDK de Go no cubre el despliegue.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 || (*cuenta == "" && *cuentasFlag == "") {
		fs.Usage()
		os.Exit(2)
	}
	if *cuenta != "" && *cuentasFlag != "" {
		salirError(fmt.Errorf("usa --cuenta o --cuentas, no las dos"))
	}
	var nombresCuentas []string
	if *cuentasFlag != "" {
		for _, n := range strings.Split(*cuentasFlag, ",") {
			if n = strings.TrimSpace(n); n != "" {
				nombresCuentas = append(nombresCuentas, n)
			}
		}
	} else {
		nombresCuentas = []string{*cuenta}
	}
	rutaProyecto := fs.Arg(0)

	lista, presupuesto, rutaToml, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	var perfilesDestino []cuentas.Perfil
	for _, n := range nombresCuentas {
		p, err := cuentas.Buscar(lista, n)
		if err != nil {
			salirError(err)
		}
		perfilesDestino = append(perfilesDestino, p)
	}

	archivo, err := resolverArchivoProyecto(rutaProyecto)
	if err != nil {
		salirError(err)
	}
	modalExe, err := buscarModalCLI()
	if err != nil {
		salirError(err)
	}

	// Costo estimado (una vez, el proyecto es el mismo para todas).
	costo, gpu, nombreApp, err := costoEstimadoProyecto(archivo, *gpuFlag, *horas)
	if err != nil {
		salirError(err)
	}
	fmt.Printf("Costo estimado: GPU %s, %.1f h -> %s por cuenta.\n", gpu, *horas, dinero(costo))
	if *seco {
		for _, p := range perfilesDestino {
			fmt.Printf("[seco] Se desplegaria %s en la cuenta %s con %s.\n", archivo, p.Nombre, modalExe)
		}
		fmt.Println("No se desplego nada (--seco).")
		return
	}

	for _, p := range perfilesDestino {
		if !*sinVerificacion {
			libre, err := verificarCredito(context.Background(), p, presupuesto, costo)
			if err != nil {
				salirError(fmt.Errorf("cuenta %s: %w", p.Nombre, err))
			}
			fmt.Printf("Cuenta %s: libre %s, alcanza para %s.\n", p.Nombre, dinero(libre), dinero(costo))
		}
		fmt.Println("Despliegue en Go (v1): el SDK de Go no cubre el despliegue de funciones;")
		fmt.Printf("se delega al CLI de Python: %s deploy %s (cuenta %s).\n", modalExe, archivo, p.Nombre)
		cmd := exec.Command(modalExe, "deploy", archivo)
		cmd.Env = append(os.Environ(),
			"MODAL_PROFILE="+p.Nombre,
			"MODAL_CONFIG_PATH="+rutaToml,
		)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		if err := cmd.Run(); err != nil {
			salirError(fmt.Errorf("modal deploy fallo en la cuenta %s: %w", p.Nombre, err))
		}
		fmt.Printf("Despliegue terminado en la cuenta %s.\n", p.Nombre)
		registrarDespliegue(p, rutaProyecto, archivo, nombreApp)
	}
}

// registrarDespliegue busca la URL de la app recien desplegada (si se
// detecto su nombre) y guarda el despliegue en despliegues.json junto
// al ejecutable. Si no se puede resolver la URL, se registra igual sin
// URL: el registro dice en que cuenta quedo el proyecto.
func registrarDespliegue(perfil cuentas.Perfil, rutaProyecto, archivo, nombreApp string) {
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
		fmt.Fprintf(os.Stderr, "aviso: no se pudo registrar el despliegue: %v\n", err)
		return
	}
	fmt.Printf("Despliegue registrado en %s\n", ruta)
	if url != "" {
		fmt.Printf("URL: %s\n", url)
	}
}

// proyectosListar muestra el registro local de despliegues: en que cuenta
// quedo cada proyecto y su URL.
func proyectosListar(args []string) {
	fs := flag.NewFlagSet("proyectos listar", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos listar")
		fmt.Fprintln(os.Stderr, "Registro local de despliegues (despliegues.json junto al ejecutable).")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	lista, err := estado.LeerDespliegues()
	if err != nil {
		salirError(err)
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
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	conTamano := fs.Bool("con-tamano", false, "calcular tambien cuanto ocupa cada volumen sumando sus archivos (mas lento)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos volumenes [--cuenta NOMBRE] [--config RUTA] [--con-tamano]")
		fmt.Fprintln(os.Stderr, "Volumenes de cada cuenta. La API no expone el tamano como campo: con --con-tamano se suma archivo por archivo (RPC VolumeListFiles, recursivo).")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, _, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	lista, err = filtrarPerfiles(lista, *cuenta)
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

// buscarModalCLI localiza el CLI de Python de Modal: primero en el PATH y
// despues en el entorno conda `modal` de esta maquina.
func buscarModalCLI() (string, error) {
	if exe, err := exec.LookPath("modal"); err == nil {
		return exe, nil
	}
	candidatos := []string{
		`C:\ProgramData\miniconda3\envs\modal\Scripts\modal.exe`,
	}
	for _, c := range candidatos {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("no se encontro el CLI de Python de Modal (modal). Instalalo o ponlo en el PATH para desplegar")
}
