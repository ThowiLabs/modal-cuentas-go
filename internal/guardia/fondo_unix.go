//go:build !windows

package guardia

import (
	"os"
	"os/exec"
	"syscall"
)

// LanzarFondo lanza un proceso separado, en su propia sesion, con su
// salida redirigida al archivo de log indicado. El proceso hijo queda
// vivo aunque el padre termine; no hay persistencia ante reinicios: si
// la maquina se apaga, el proceso muere.
func LanzarFondo(exe string, args []string, logPath string) (*os.Process, error) {
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	defer logFile.Close()
	cmd := exec.Command(exe, args...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Stdin = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd.Process, nil
}
