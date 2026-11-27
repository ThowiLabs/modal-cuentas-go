// modal-cuentas-go: CLI estatico y portable para gestionar varias cuentas de
// Modal desde una sola herramienta, consumiendo la API de Modal directamente
// (sin llamar al CLI de Python), salvo el despliegue, que en v1 se delega al
// CLI de Python porque el SDK de Go no lo cubre (ver cmd/proyectos.go).
//
// Uso:
//
//	modal-cuentas-go cuentas listar
//	modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO
//	modal-cuentas-go credito [--cuenta NOMBRE] [--json]
//	modal-cuentas-go apps listar [--cuenta NOMBRE] [--con-url]
//	modal-cuentas-go apps detener <id|nombre> [--cuenta NOMBRE] [--si]
//	modal-cuentas-go apps iniciar <id|nombre> [--cuenta NOMBRE] [--si]
//	modal-cuentas-go proyectos desplegar <archivo.py|carpeta> --cuenta NOMBRE
package main

import (
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/cmd"
)

// Version del CLI.
const Version = "0.1.0"

func ayuda() {
	fmt.Printf(`modal-cuentas-go %s: gestion multi-cuenta de Modal, 100%% en Go.

Uso:
  modal-cuentas-go cuentas listar
  modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--activo] [--forzar]
  modal-cuentas-go credito [--cuenta NOMBRE] [--config RUTA] [--presupuesto USD] [--json]
  modal-cuentas-go apps listar [--cuenta NOMBRE] [--config RUTA] [--con-url]
  modal-cuentas-go apps detener <id|nombre> [--cuenta NOMBRE] [--si]
  modal-cuentas-go apps iniciar <id|nombre> [--cuenta NOMBRE] [--si]
  modal-cuentas-go proyectos desplegar <archivo.py|carpeta> --cuenta NOMBRE [--config RUTA]

Cuentas:
  Por defecto se leen de MODAL_CONFIG_PATH, de cuentas.toml junto al
  ejecutable o de ~/.modal.toml, en ese orden. Los tokens solo se leen en
  tiempo de ejecucion; nunca se guardan en el repositorio.

  `+"`modal-cuentas-go <comando> -h` muestra la ayuda de ese comando.\n", Version)
}

func main() {
	if len(os.Args) < 2 {
		ayuda()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "-h", "--help", "ayuda":
		ayuda()
	case "-v", "--version", "version":
		fmt.Printf("modal-cuentas-go %s\n", Version)
	case "cuentas":
		cmd.Cuentas(os.Args[2:])
	case "credito":
		cmd.Credito(os.Args[2:])
	case "apps":
		cmd.Apps(os.Args[2:])
	case "proyectos":
		cmd.Proyectos(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "comando desconocido: %s\n", os.Args[1])
		ayuda()
		os.Exit(2)
	}
}
