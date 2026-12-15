// Paquete proyectos: deteccion y escaneo de proyectos de Modal en
// disco, sin ejecutar nada (solo lectura de texto).
//
// Port de find_projects de modal-cuentas (Python).
package proyectos

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Marcadores de un archivo .py que parece una app de Modal (los
// mismos que en Python).
var marcadores = []string{
	"modal.App",
	"@app.function",
	"@modal.web_server",
	"modal.web_server",
	"@app.local_entrypoint",
}

var reNombreApp = regexp.MustCompile(`modal\.App\(\s*["']([^"']+)["']`)

// DetectarNombreApp busca modal.App("nombre") en el codigo del proyecto.
func DetectarNombreApp(contenido string) string {
	if m := reNombreApp.FindStringSubmatch(contenido); m != nil {
		return m[1]
	}
	return ""
}

// Hallazgo es un archivo .py que parece una app de Modal.
type Hallazgo struct {
	Archivo string // ruta completa
	App     string // nombre de la app ("" si no se detecto)
}

// Escanear busca archivos .py en el arbol `raiz` que parecen apps de
// Modal: contienen "import modal" y alguno de los marcadores. No
// ejecuta nada, solo lee texto. profundidad es cuantos niveles de
// carpetas por debajo de la raiz se miran (2 por defecto, como en
// Python); se saltan __pycache__ y .venv.
func Escanear(raiz string, profundidad int) ([]Hallazgo, error) {
	info, err := os.Stat(raiz)
	if err != nil || !info.IsDir() {
		return nil, nil
	}
	var hallazgos []Hallazgo
	_ = filepath.WalkDir(raiz, func(ruta string, entrada os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(raiz, ruta)
		if err != nil {
			return nil
		}
		partes := strings.Split(rel, string(filepath.Separator))
		if entrada.IsDir() {
			// No bajar mas alla de la profundidad ni a carpetas excluidas.
			if len(partes) > profundidad {
				return filepath.SkipDir
			}
			if entrada.Name() == "__pycache__" || entrada.Name() == ".venv" {
				return filepath.SkipDir
			}
			return nil
		}
		if len(partes) > profundidad+1 {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(entrada.Name()), ".py") {
			return nil
		}
		datos, err := os.ReadFile(ruta)
		if err != nil {
			return nil
		}
		texto := string(datos)
		if !strings.Contains(texto, "import modal") {
			return nil
		}
		for _, m := range marcadores {
			if strings.Contains(texto, m) {
				hallazgos = append(hallazgos, Hallazgo{Archivo: ruta, App: DetectarNombreApp(texto)})
				break
			}
		}
		return nil
	})
	sort.Slice(hallazgos, func(i, j int) bool { return hallazgos[i].Archivo < hallazgos[j].Archivo })
	return hallazgos, nil
}
