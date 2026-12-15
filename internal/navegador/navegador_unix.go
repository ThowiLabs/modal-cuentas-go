//go:build !windows

package navegador

import (
	"os/exec"
	"runtime"
)

func abrirCmdSO(url string) *exec.Cmd {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", url)
	}
	return exec.Command("xdg-open", url)
}
