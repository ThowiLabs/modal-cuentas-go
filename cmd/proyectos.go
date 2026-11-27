package cmd

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Proyectos ejecuta el subcomando proyectos: desplegar.
//
// LIMITE DE LA v1: el despliegue nativo en Go no existe. El SDK oficial de
// Go lo dice en su propio README: "deploying Modal Functions [is] still
// handled in Python" y "defining Modal Functions will likely remain
// exclusive to Python". La definicion de funciones (modal.App, @app.function)
// solo existe en Python; el plano de control no ofrece una forma publica de
// registrar una app desde otro lenguaje.
//
// Lo que hace este comando en v1 es orquestar la via disponible: ejecuta
// `modal deploy` del CLI de Python instalado en esta maquina, con el perfil
// de la cuenta pedida. No inventa ningun despliegue. Cuando Modal publique
// una forma de desplegar desde Go, este comando se reescribira sobre ella.
func Proyectos(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos <desplegar>")
		os.Exit(2)
	}
	switch args[0] {
	case "desplegar":
		proyectosDesplegar(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: proyectos %s\n", args[0])
		os.Exit(2)
	}
}

func proyectosDesplegar(args []string) {
	fs := flag.NewFlagSet("proyectos desplegar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "cuenta con la que desplegar (obligatoria)")
	config := fs.String("config", "", "ruta del archivo .modal.toml a usar")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go proyectos desplegar <archivo.py|carpeta> --cuenta NOMBRE [--config RUTA]")
		fmt.Fprintln(os.Stderr, "Despliega un proyecto de Modal (Python) con la cuenta indicada.")
		fmt.Fprintln(os.Stderr, "En v1 el despliegue se delega al CLI de Python (`modal deploy`): el SDK de Go no cubre el despliegue.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 || *cuenta == "" {
		fs.Usage()
		os.Exit(2)
	}
	rutaProyecto := fs.Arg(0)

	// Resolver la cuenta: tiene que existir en el archivo de cuentas.
	lista, _, rutaToml, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	if _, err := filtrarPerfiles(lista, *cuenta); err != nil {
		salirError(err)
	}

	archivo, err := resolverArchivoProyecto(rutaProyecto)
	if err != nil {
		salirError(err)
	}

	modalExe, err := buscarModalCLI()
	if err != nil {
		salirError(err)
	}

	fmt.Println("Despliegue en Go (v1): el SDK de Go no cubre el despliegue de funciones;")
	fmt.Printf("se delega al CLI de Python: %s deploy %s (cuenta %s).\n", modalExe, archivo, *cuenta)
	cmd := exec.Command(modalExe, "deploy", archivo)
	cmd.Env = append(os.Environ(),
		"MODAL_PROFILE="+*cuenta,
		"MODAL_CONFIG_PATH="+rutaToml,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		salirError(fmt.Errorf("modal deploy fallo: %w", err))
	}
	fmt.Println("Despliegue terminado.")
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
