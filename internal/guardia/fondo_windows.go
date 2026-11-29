//go:build windows

package guardia

import (
	"os"
	"os/exec"
	"syscall"
)

// LanzarFondo lanza un proceso separado, sin consola, con su salida
// redirigida al archivo de log indicado. El proceso hijo queda vivo
// aunque el padre termine; no hay persistencia ante reinicios: si la
// maquina se apaga, el proceso muere.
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
	cmd.SysProcAttr = &syscall.SysProcAttr{
		// DETACHED_PROCESS (0x8) y CREATE_NEW_PROCESS_GROUP (0x200):
		// el hijo queda sin consola y en su propio grupo, vivo aunque
		// el padre termine. La stdlib no expone DETACHED_PROCESS.
		CreationFlags: 0x00000008 | 0x00000200,
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd.Process, nil
}
