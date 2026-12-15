// Guardián de un solo contenedor: antes de desplegar, revisa si hay
// tareas corriendo en alguna cuenta. Si las hay, con terminal pregunta
// si detenerlas, con --solo-uno las detiene sin preguntar, y sin
// terminal y sin --solo-uno cancela con error. Con --seco solo
// informa, nunca detiene nada.
package cmd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

// tareaCorriendo es una app con tareas en ejecución.
type tareaCorriendo struct {
	Perfil cuentas.Perfil
	App    modalapi.App
}

// tareasCorriendo barre todas las cuentas y devuelve las apps con
// Tareas > 0. Si una cuenta no se puede listar, avisa por stderr y
// sigue con las demás.
func tareasCorriendo(lista []cuentas.Perfil) []tareaCorriendo {
	var corriendo []tareaCorriendo
	for _, r := range listarAppsTodas(lista, false) {
		if r.Error != nil {
			fmt.Fprintf(os.Stderr, "aviso: no se pudo revisar la cuenta %s: %v\n", r.Perfil.Nombre, r.Error)
			continue
		}
		for _, app := range r.Valor.apps {
			if app.Tareas > 0 {
				corriendo = append(corriendo, tareaCorriendo{Perfil: r.Perfil, App: app})
			}
		}
	}
	sort.Slice(corriendo, func(i, j int) bool {
		if corriendo[i].Perfil.Nombre != corriendo[j].Perfil.Nombre {
			return corriendo[i].Perfil.Nombre < corriendo[j].Perfil.Nombre
		}
		return corriendo[i].App.Nombre < corriendo[j].App.Nombre
	})
	return corriendo
}

// describirTareas formatea la lista de tareas corriendo.
func describirTareas(corriendo []tareaCorriendo) string {
	partes := make([]string, 0, len(corriendo))
	for _, t := range corriendo {
		partes = append(partes, fmt.Sprintf("%s/%s (%d tareas)", t.Perfil.Nombre, t.App.Nombre, t.App.Tareas))
	}
	return strings.Join(partes, ", ")
}

// detenerTareas detiene cada app de la lista.
func detenerTareas(corriendo []tareaCorriendo) error {
	ctx := context.Background()
	for _, t := range corriendo {
		cliente, err := cliente(ctx, t.Perfil)
		if err != nil {
			return fmt.Errorf("cuenta %s: %w", t.Perfil.Nombre, err)
		}
		if _, err := cliente.DetenerApp(ctx, t.App.ID); err != nil {
			cliente.Cerrar()
			return fmt.Errorf("no se pudo detener %s/%s: %w", t.Perfil.Nombre, t.App.Nombre, err)
		}
		cliente.Cerrar()
		fmt.Printf("Tarea detenida: %s/%s.\n", t.Perfil.Nombre, t.App.Nombre)
	}
	return nil
}

// confirmarDetener lee una respuesta s/N de r. Solo "s", "si" o "sí"
// (con o sin mayúsculas) es sí; cualquier otra cosa, incluido EOF,
// es no.
func confirmarDetener(r io.Reader) bool {
	linea, _ := bufio.NewReader(r).ReadString('\n')
	respuesta := strings.ToLower(strings.TrimSpace(linea))
	return respuesta == "s" || respuesta == "si" || respuesta == "sí"
}

// aplicarGuardian revisa si hay tareas corriendo y actúa según los
// flags. seco solo informa. Devuelve nil si se puede seguir.
func aplicarGuardian(lista []cuentas.Perfil, soloUno, seco bool) error {
	corriendo := tareasCorriendo(lista)
	if len(corriendo) == 0 {
		return nil
	}
	if seco {
		fmt.Printf("Hay %d tareas corriendo: %s (seco: no se detiene nada).\n", len(corriendo), describirTareas(corriendo))
		return nil
	}
	if soloUno {
		fmt.Printf("Hay %d tareas corriendo: %s. Se detienen (--solo-uno).\n", len(corriendo), describirTareas(corriendo))
		return detenerTareas(corriendo)
	}
	if hayTerminal() {
		fmt.Printf("Hay %d tareas corriendo: %s.\n", len(corriendo), describirTareas(corriendo))
		fmt.Print("¿Detenerlas y seguir con el despliegue? [s/N]: ")
		if confirmarDetener(os.Stdin) {
			return detenerTareas(corriendo)
		}
		return fmt.Errorf("despliegue cancelado: hay tareas corriendo")
	}
	return fmt.Errorf("hay %d tareas corriendo: %s; deténlas o usa --solo-uno", len(corriendo), describirTareas(corriendo))
}
