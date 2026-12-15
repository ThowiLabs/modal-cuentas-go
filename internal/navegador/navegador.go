// Paquete navegador: abre una URL en el navegador del sistema.
//
// Port de open_url del cliente de Python (modal/_utils/browser_utils.py):
// si no se puede abrir, devuelve false y quien llama imprime la URL.
package navegador

import (
	"os/exec"
)

// Abrir abre url en el navegador del sistema. Devuelve false si no se
// pudo abrir (entonces hay que mostrar la URL para copiarla a mano).
func Abrir(url string) bool {
	cmd := abrirCmd(url)
	if cmd == nil {
		return false
	}
	return cmd.Run() == nil
}

// abrirCmd es el comando por sistema operativo (navegador_windows.go,
// navegador_unix.go).
func abrirCmd(url string) *exec.Cmd {
	return abrirCmdSO(url)
}
