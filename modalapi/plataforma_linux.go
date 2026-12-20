//go:build linux

package modalapi

import (
	"os"
	"strings"
)

// versionSO es platform.release() de Python en Linux: el release del
// kernel (por ejemplo "6.8.0-31-generic"; los guiones los convierte
// construirPlataforma).
func versionSO() string {
	datos, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return "0"
	}
	return strings.TrimSpace(string(datos))
}
