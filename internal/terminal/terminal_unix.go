//go:build !windows

package terminal

import (
	"os"
	"os/exec"
)

// abrir intenta un emulador de terminal grafico con el perfil en el
// entorno; si no hay ninguno, abre el shell del usuario en la
// terminal actual. Igual que open_terminal en Python.
func abrir(perfil, tomlPath, cwd string) (*os.Process, error) {
	env := Entorno(perfil, tomlPath)
	emuladores := [][]string{
		{"gnome-terminal", "--"},
		{"xterm", "-e", "bash"},
		{"konsole", "-e", "bash"},
	}
	for _, term := range emuladores {
		if _, err := exec.LookPath(term[0]); err != nil {
			continue
		}
		cmd := exec.Command(term[0], term[1:]...)
		cmd.Env = env
		cmd.Dir = cwd
		if err := cmd.Start(); err == nil {
			return cmd.Process, nil
		}
	}
	// Sin terminal grafica: el shell en la terminal actual.
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "bash"
	}
	cmd := exec.Command(shell)
	cmd.Env = env
	cmd.Dir = cwd
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd.Process, nil
}
