// Paquete estado: estado local portable del CLI, junto al ejecutable.
//
// Guarda dos archivos JSON junto al ejecutable (nunca en el repo):
//
//   - gasto-historial.json: instantaneas de gasto por cuenta, una por
//     cada `credito guardar`.
//   - despliegues.json: registro de en que cuenta se desplego cada
//     proyecto y su URL.
//
// Los tokens nunca se guardan aqui. Los archivos se crean con permiso
// 0600, como cuentas.toml.
package estado

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// dirEjecutable devuelve el directorio del ejecutable en curso.
func dirEjecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("no se pudo localizar el ejecutable: %w", err)
	}
	return filepath.Dir(exe), nil
}

// Ruta devuelve la ruta de un archivo de estado junto al ejecutable.
func Ruta(nombre string) (string, error) {
	dir, err := dirEjecutable()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, nombre), nil
}

// leer lee un JSON en una estructura, o devuelve el valor cero si el
// archivo no existe todavia. Un archivo corrupto si es un error.
func leer[T any](nombre string, destino *T) error {
	ruta, err := Ruta(nombre)
	if err != nil {
		return err
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	if len(datos) == 0 {
		return nil
	}
	if err := json.Unmarshal(datos, destino); err != nil {
		return fmt.Errorf("el archivo %s no es JSON valido: %w", ruta, err)
	}
	return nil
}

// escribir escribe una estructura como JSON con sangria, permiso 0600.
func escribir[T any](nombre string, valor T) (string, error) {
	ruta, err := Ruta(nombre)
	if err != nil {
		return "", err
	}
	datos, err := json.MarshalIndent(valor, "", "  ")
	if err != nil {
		return "", fmt.Errorf("no se pudo generar %s: %w", ruta, err)
	}
	if err := os.WriteFile(ruta, append(datos, '\n'), 0600); err != nil {
		return "", fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return ruta, nil
}

// Instantanea es una medicion de gasto de una cuenta en un momento dado.
type Instantanea struct {
	Fecha       time.Time `json:"fecha"`
	Cuenta      string    `json:"cuenta"`
	Gastado     float64   `json:"gastado"`
	Libre       float64   `json:"libre"`
	Presupuesto float64   `json:"presupuesto"`
}

// GuardarGasto anade instantaneas al historial local de gasto.
func GuardarGasto(nuevas []Instantanea) (string, error) {
	var historial []Instantanea
	if err := leer("gasto-historial.json", &historial); err != nil {
		return "", err
	}
	historial = append(historial, nuevas...)
	return escribir("gasto-historial.json", historial)
}

// LeerGasto devuelve el historial local de gasto (vacio si no existe).
func LeerGasto() ([]Instantanea, error) {
	var historial []Instantanea
	if err := leer("gasto-historial.json", &historial); err != nil {
		return nil, err
	}
	return historial, nil
}

// Despliegue es un despliegue registrado: proyecto, cuenta y URL.
type Despliegue struct {
	Fecha    time.Time `json:"fecha"`
	Proyecto string    `json:"proyecto"`
	Archivo  string    `json:"archivo"`
	Cuenta   string    `json:"cuenta"`
	App      string    `json:"app,omitempty"`
	URL      string    `json:"url,omitempty"`
}

// RegistrarDespliegue anade un despliegue al registro local.
func RegistrarDespliegue(d Despliegue) (string, error) {
	var lista []Despliegue
	if err := leer("despliegues.json", &lista); err != nil {
		return "", err
	}
	lista = append(lista, d)
	return escribir("despliegues.json", lista)
}

// LeerDespliegues devuelve el registro local de despliegues.
func LeerDespliegues() ([]Despliegue, error) {
	var lista []Despliegue
	if err := leer("despliegues.json", &lista); err != nil {
		return nil, err
	}
	return lista, nil
}
