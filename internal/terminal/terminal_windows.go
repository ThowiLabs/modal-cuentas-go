//go:build windows

package terminal

import (
	"os"
	"os/exec"
	"syscall"
)

// abrir abre una ventana nueva de cmd.exe con el perfil en el entorno,
// igual que open_terminal en Python: `cmd /c start <titulo> cmd /k`
// con CREATE_NEW_CONSOLE, que fuerza una ventana independiente. Si
// eso falla, reintenta con el lanzamiento directo.
func abrir(perfil, tomlPath, cwd string) (*os.Process, error) {
	titulo := Titulo(perfil)
	env := Entorno(perfil, tomlPath)
	cmd := exec.Command("cmd.exe", "/c", "start", titulo, "cmd.exe", "/k", "title "+titulo)
	cmd.Env = env
	cmd.Dir = cwd
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000010} // CREATE_NEW_CONSOLE
	if err := cmd.Start(); err == nil {
		return cmd.Process, nil
	} else {
		// Reintento directo, como en Python.
		cmd2 := exec.Command("cmd.exe", "/k", "title "+titulo)
		cmd2.Env = env
		cmd2.Dir = cwd
		cmd2.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000010}
		if err2 := cmd2.Start(); err2 != nil {
			return nil, err2
		}
		return cmd2.Process, nil
	}
}
