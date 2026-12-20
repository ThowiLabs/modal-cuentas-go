package modalapi

import (
	"runtime"
	"strings"
	"sync"
)

// plataforma devuelve la cadena del encabezado x-modal-platform en el
// mismo formato que el cliente oficial de Python (modal/client.py):
// "Sistema-version-arquitectura", por ejemplo "Windows-11-AMD64" o
// "Darwin-14.5-arm64". La pagina de autorizacion del flujo de token
// la muestra como "Platform"; sin el encabezado salia "Unknown".
// Los guiones dentro de cada parte van como "_" para que la cadena
// siempre tenga tres partes (el release del kernel de Linux trae
// guiones: "6.8.0-31-generic" -> "6.8.0_31_generic").
var (
	plataformaUnaVez sync.Once
	plataformaCache  string
)

func plataforma() string {
	plataformaUnaVez.Do(func() { plataformaCache = construirPlataforma() })
	return plataformaCache
}

func construirPlataforma() string {
	partes := []string{sistemaSO(), versionSO(), maquinaSO()}
	for i, parte := range partes {
		if parte == "" {
			parte = "0"
		}
		partes[i] = strings.ReplaceAll(parte, "-", "_")
	}
	return strings.Join(partes, "-")
}

// sistemaSO es platform.system() de Python.
func sistemaSO() string {
	switch runtime.GOOS {
	case "windows":
		return "Windows"
	case "darwin":
		return "Darwin"
	case "linux":
		return "Linux"
	default:
		return strings.ToUpper(runtime.GOOS[:1]) + runtime.GOOS[1:]
	}
}

// maquinaSO es platform.machine() de Python para las combinaciones
// que publicamos; el resto cae al GOARCH tal cual.
func maquinaSO() string {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "windows/amd64":
		return "AMD64"
	case "windows/arm64":
		return "ARM64"
	case "windows/386":
		return "x86"
	case "darwin/arm64":
		return "arm64"
	case "darwin/amd64", "linux/amd64":
		return "x86_64"
	case "linux/arm64":
		return "aarch64"
	case "linux/386":
		return "i686"
	case "linux/arm":
		return "armv7l"
	default:
		return runtime.GOARCH
	}
}
