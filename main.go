// modal-cuentas-go: CLI estatico y portable para gestionar varias cuentas de
// Modal desde una sola herramienta, consumiendo la API de Modal directamente
// (sin llamar al CLI de Python). El despliegue corre en un Sandbox de Modal
// con el SDK de Go (ver modalapi/despliegue.go): el `modal deploy`
// real se ejecuta dentro del sandbox, sin Python en esta maquina.
//
// Uso:
//
//	modal-cuentas-go doctor [--config RUTA] [--json]
//	modal-cuentas-go cuentas listar [--config RUTA] [--json]
//	modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--json]
//	modal-cuentas-go cuentas activa <nombre> [--config RUTA] [--json]
//	modal-cuentas-go cuentas usar <nombre> [--config RUTA] [--json]
//	modal-cuentas-go cuentas modo [auto|manual] [--config RUTA] [--json]
//	modal-cuentas-go cuentas sin-uso [--config RUTA] [--presupuesto USD] [--json]
//	modal-cuentas-go cuentas limite <cuenta> <monto> [--json]
//	modal-cuentas-go cuentas limite --todas <monto> [--json]
//	modal-cuentas-go credito [--cuenta NOMBRE] [--json] [--total]
//	modal-cuentas-go credito historial [--cuenta NOMBRE] [--auto] [--config RUTA] [--dias N] [--local] [--json]
//	modal-cuentas-go credito guardar [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--json]
//	modal-cuentas-go precios [--actualizar] [--json]
//	modal-cuentas-go horas <gpu> [--cuenta NOMBRE] [--json]
//	modal-cuentas-go apps listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--activas] [--con-tareas] [--estado ESTADO] [--resumen] [--con-url] [--json]
//	modal-cuentas-go apps buscar <texto> [--activas] [--con-tareas] [--estado ESTADO] [--json]
//	modal-cuentas-go apps detener <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
//	modal-cuentas-go apps detener --todas [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
//	modal-cuentas-go apps eliminar --todas [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
//	modal-cuentas-go apps iniciar <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
//	modal-cuentas-go apps metricas <id|nombre> [--horas N] [--json]
//	modal-cuentas-go apps registros <id|nombre> [--funcion NOMBRE] [--seguir] [--json]
//	modal-cuentas-go apps url <id|nombre> [--copiar] [--abrir] [--json]
//	modal-cuentas-go apps abrir <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
//	modal-cuentas-go apps guardia crear --app <nombre-o-id> --libre-minimo 0.50
//	modal-cuentas-go apps guardia start --config RUTA
//	modal-cuentas-go apps guardia estado --config RUTA [--json]
//	modal-cuentas-go apps guardia detener --config RUTA [--json]
//	modal-cuentas-go proyectos desplegar <archivo.py|carpeta> [--cuenta NOMBRE | --cuentas A,B | --auto] [--json]
//	modal-cuentas-go proyectos desplegar <archivo.py|carpeta> --cuentas A,B [--json]
//	modal-cuentas-go proyectos estimar <archivo.py|carpeta> [--cuenta NOMBRE] [--auto] [--json]
//	modal-cuentas-go proyectos listar [--json]
//	modal-cuentas-go proyectos volumenes [--cuenta NOMBRE] [--auto] [--config RUTA] [--con-tamano] [--json]
//	modal-cuentas-go secretos crear <nombre> [--desde-env RUTA] [--sobrescribir] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json] [CLAVE=VALOR...]
//	modal-cuentas-go secretos listar [--cuenta NOMBRE] [--json]
//	modal-cuentas-go secretos actualizar <nombre> [--desde-env RUTA] [--borrar CLAVE] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json] [CLAVE=VALOR...]
//	modal-cuentas-go secretos eliminar <nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
//	modal-cuentas-go proxy crear [nombre] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
//	modal-cuentas-go proxy listar [--cuenta NOMBRE] [--json]
//	modal-cuentas-go proxy eliminar <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
//	modal-cuentas-go reporte [--formato json|csv] [--salida RUTA]
package main

import (
	"fmt"
	"os"

	"github.com/ThowiLabs/modal-cuentas-go/cmd"
)

// Version del CLI.
const Version = "0.7.1"

func ayuda() {
	fmt.Printf(`modal-cuentas-go %s: gestion multi-cuenta de Modal, 100%% en Go.

Uso:
  modal-cuentas-go doctor [--config RUTA] [--json]
  modal-cuentas-go completion <bash|zsh|fish|powershell>
  modal-cuentas-go cuentas listar [--config RUTA] [--json]
  modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--config RUTA] [--sin-verificar] [--activo] [--forzar] [--json]
  modal-cuentas-go cuentas agregar --navegador [--nombre NOMBRE] [--expira 7d] [--config RUTA] [--activo] [--json]
  modal-cuentas-go cuentas activa <nombre> [--config RUTA] [--json]
  modal-cuentas-go cuentas usar <nombre> [--config RUTA] [--json]
  modal-cuentas-go cuentas modo [auto|manual] [--config RUTA] [--json]
  modal-cuentas-go cuentas eliminar <nombre> [--config RUTA] [--si] [--json]
  modal-cuentas-go cuentas renombrar <viejo> <nuevo> [--config RUTA] [--json]
  modal-cuentas-go cuentas verificar [--cuenta NOMBRE] [--config RUTA] [--json]
  modal-cuentas-go cuentas terminal [--cuenta NOMBRE] [--config RUTA] [--carpeta RUTA] [--json]
  modal-cuentas-go cuentas sincronizar [--origen RUTA] [--json]
  modal-cuentas-go cuentas sin-uso [--config RUTA] [--presupuesto USD] [--json]
  modal-cuentas-go cuentas limite <cuenta> <monto> [--config RUTA] [--json]
  modal-cuentas-go cuentas limite --todas <monto> [--config RUTA] [--json]
  modal-cuentas-go cuentas limite [--config RUTA] [--json]
  modal-cuentas-go credito [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--total] [--alarma-cuenta USD] [--alarma-total USD] [--guardar] [--json]
  modal-cuentas-go credito historial [--cuenta NOMBRE] [--auto] [--config RUTA] [--dias N] [--local] [--json]
  modal-cuentas-go credito guardar [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--json]
  modal-cuentas-go precios [--actualizar] [--json]
  modal-cuentas-go horas <gpu> [--cuenta NOMBRE] [--config RUTA] [--json]
  modal-cuentas-go apps listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--activas] [--con-tareas] [--estado ESTADO] [--resumen] [--con-url] [--json]
  modal-cuentas-go apps buscar <texto> [--cuenta NOMBRE] [--auto] [--config RUTA] [--activas] [--con-tareas] [--estado ESTADO] [--con-url] [--json]
  modal-cuentas-go apps detener <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
  modal-cuentas-go apps detener --todas [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
  modal-cuentas-go apps eliminar <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
  modal-cuentas-go apps eliminar --todas [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
  modal-cuentas-go apps iniciar <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
  modal-cuentas-go apps metricas <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--horas N] [--json]
  modal-cuentas-go apps registros <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--funcion NOMBRE] [--limite N] [--horas N] [--seguir] [--json]
  modal-cuentas-go apps url <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--copiar] [--abrir] [--json]
  modal-cuentas-go apps abrir <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
  modal-cuentas-go apps guardia crear --app <nombre-o-id> --libre-minimo 0.50 [--cuenta NOMBRE] [--intervalo 60] [--hook RUTA] [--espera 30] [--espera-maxima 60] [--hook-timeout 120] [--abortar-si-hook-falla] [--salida RUTA] [--json]
  modal-cuentas-go apps guardia start --config RUTA [--config-cuentas RUTA] [--cuenta NOMBRE] [--primer-plano] [--json]
  modal-cuentas-go apps guardia estado --config RUTA [--json]
  modal-cuentas-go apps guardia detener --config RUTA [--json]
  modal-cuentas-go proyectos desplegar <archivo.py|carpeta> [--cuenta NOMBRE | --cuentas A,B | --auto] [--config RUTA] [--gpu GPU] [--horas N] [--sin-verificacion-credito] [--seco] [--solo-uno] [--sin-guardian] [--sin-esperar] [--espera-segundos N] [--json]
  modal-cuentas-go proyectos estimar <archivo.py|carpeta> [--cuenta NOMBRE] [--auto] [--config RUTA] [--gpu GPU] [--horas N] [--presupuesto USD] [--json]
  modal-cuentas-go proyectos listar [--json]
  modal-cuentas-go proyectos listar --escanear <carpeta> [--profundidad N] [--json]
  modal-cuentas-go proyectos volumenes [--cuenta NOMBRE] [--auto] [--config RUTA] [--con-tamano] [--json]
  modal-cuentas-go secretos crear <nombre> [--desde-env RUTA] [--sobrescribir] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json] [CLAVE=VALOR...]
  modal-cuentas-go secretos listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
  modal-cuentas-go secretos actualizar <nombre> [--desde-env RUTA] [--borrar CLAVE] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json] [CLAVE=VALOR...]
  modal-cuentas-go secretos eliminar <nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
  modal-cuentas-go proxy crear [nombre] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
  modal-cuentas-go proxy listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
  modal-cuentas-go proxy eliminar <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
  modal-cuentas-go reporte [--config RUTA] [--formato json|csv] [--salida RUTA] [--presupuesto USD] [--con-url]

Cuentas:
  Por defecto se leen de MODAL_CONFIG_PATH, de cuentas.toml junto al
  ejecutable o de ~/.modal.toml, en ese orden. Los tokens solo se leen en
  tiempo de ejecucion; nunca se guardan en el repositorio.

  `+"`modal-cuentas-go <comando> -h` muestra la ayuda de ese comando.\n", Version)
}

func main() {
	cmd.Version = Version
	if len(os.Args) < 2 {
		ayuda()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "-h", "--help", "ayuda":
		ayuda()
	case "-v", "--version", "version":
		fmt.Printf("modal-cuentas-go %s\n", Version)
	case "doctor":
		cmd.Doctor(os.Args[2:])
	case "completion":
		cmd.Completion(os.Args[2:])
	case "cuentas":
		cmd.Cuentas(os.Args[2:])
	case "credito":
		cmd.Credito(os.Args[2:])
	case "precios":
		cmd.Precios(os.Args[2:])
	case "horas":
		cmd.Horas(os.Args[2:])
	case "apps":
		cmd.Apps(os.Args[2:])
	case "proyectos":
		cmd.Proyectos(os.Args[2:])
	case "secretos":
		cmd.Secretos(os.Args[2:])
	case "proxy":
		cmd.Proxy(os.Args[2:])
	case "reporte":
		cmd.Reporte(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "comando desconocido: %s\n", os.Args[1])
		ayuda()
		os.Exit(2)
	}
}
