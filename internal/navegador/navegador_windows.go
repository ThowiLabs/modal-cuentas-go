//go:build windows

package navegador

import "os/exec"

func abrirCmdSO(url string) *exec.Cmd {
	return exec.Command("cmd", "/c", "start", "", url)
}
