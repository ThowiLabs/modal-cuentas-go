// Paquete terminal: abre una terminal del sistema con el perfil de
// Modal elegido en el entorno (MODAL_PROFILE, y MODAL_CONFIG_PATH si
// se indica un archivo de cuentas).
//
// Port de open_terminal de modal-cuentas (Python). No toca el CLI de
// Modal: solo lanza el shell del sistema con variables de entorno, asi
// todo lo que se corra en esa terminal usa esa cuenta.
package terminal

import (
	"fmt"
	"os"
)

// Titulo es el titulo de la ventana de terminal para un perfil.
func Titulo(perfil string) string {
	if perfil == "" {
		perfil = "perfil activo"
	}
	return "Modal - " + perfil
}

// Entorno devuelve el entorno para la terminal: el actual mas
// MODAL_PROFILE y, si se pasa, MODAL_CONFIG_PATH.
func Entorno(perfil, tomlPath string) []string {
	env := os.Environ()
	if perfil != "" {
		env = append(env, "MODAL_PROFILE="+perfil)
	}
	if tomlPath != "" {
		env = append(env, "MODAL_CONFIG_PATH="+tomlPath)
	}
	return env
}

// Abrir abre la terminal del sistema con el perfil dado y devuelve el
// proceso lanzado. cwd es la carpeta de trabajo ("" = la actual).
// La implementacion es por sistema operativo (terminal_windows.go,
// terminal_unix.go).
func Abrir(perfil, tomlPath, cwd string) (*os.Process, error) {
	if cwd != "" {
		if info, err := os.Stat(cwd); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("la carpeta %q no existe", cwd)
		}
	}
	return abrir(perfil, tomlPath, cwd)
}
