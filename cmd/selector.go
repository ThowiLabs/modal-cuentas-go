// Selector interactivo de cuenta: lista las cuentas con su usable y
// deja elegir con flechas arriba/abajo (o j/k) + Enter. Esc o Ctrl+C
// cancela. Solo funciona si stdin es una terminal; en scripts nunca
// se queda esperando entrada (el llamador comprueba hayTerminal).
package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"golang.org/x/term"
)

// seleccionarCuenta muestra las cuentas y devuelve la elegida.
func seleccionarCuenta(lista []cuentas.Perfil, usables map[string]float64) (cuentas.Perfil, error) {
	fd := int(os.Stdin.Fd())
	estadoAnterior, err := term.MakeRaw(fd)
	if err != nil {
		return cuentas.Perfil{}, fmt.Errorf("no se pudo leer la terminal: %w", err)
	}
	defer term.Restore(fd, estadoAnterior)
	fmt.Print("\x1b[?25l")       // ocultar cursor
	defer fmt.Print("\x1b[?25h") // mostrar cursor al salir
	defer fmt.Print("\r\n")

	indice := 0
	for i, p := range lista {
		if p.Activo {
			indice = i
			break
		}
	}
	// La primera cuenta con usable se prefiere como posicion inicial
	// si ninguna es activa.
	if _, hayActiva := cuentas.Activa(lista); !hayActiva {
		for i, p := range lista {
			if u, ok := usables[p.Nombre]; ok && u > 0 {
				indice = i
				break
			}
		}
	}

	teclas := make(chan byte, 16)
	go func() {
		buf := make([]byte, 1)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil || n == 0 {
				close(teclas)
				return
			}
			teclas <- buf[0]
		}
	}()

	// leerTecla lee una tecla; despues de ESC espera 50 ms por si es
	// una secuencia de flecha (ESC [ A / ESC [ B).
	leerTecla := func() (string, bool) {
		b, ok := <-teclas
		if !ok {
			return "", false
		}
		if b != 0x1b {
			return string(b), true
		}
		select {
		case b2, ok := <-teclas:
			if !ok {
				return "esc", true
			}
			if b2 != '[' {
				return "esc", true
			}
			select {
			case b3, ok := <-teclas:
				if !ok {
					return "esc", true
				}
				return "\x1b[" + string(b3), true
			case <-time.After(50 * time.Millisecond):
				return "esc", true
			}
		case <-time.After(50 * time.Millisecond):
			return "esc", true
		}
	}

	render := func(primera bool) {
		if !primera {
			fmt.Printf("\x1b[%dA", len(lista)+1) // subir al inicio
		}
		fmt.Print("Elige una cuenta (flechas + Enter, Esc cancela):\r\n")
		for i, p := range lista {
			marca := " "
			if i == indice {
				marca = ">"
			}
			usable := "?"
			if u, ok := usables[p.Nombre]; ok {
				usable = dinero(u)
			}
			activa := ""
			if p.Activo {
				activa = " (activa)"
			}
			fmt.Printf("\x1b[K%s %-28s usable %s%s\r\n", marca, p.Nombre, usable, activa)
		}
		fmt.Print("\x1b[K")
	}
	render(true)
	for {
		tecla, ok := leerTecla()
		if !ok {
			return cuentas.Perfil{}, fmt.Errorf("se cerro la entrada")
		}
		switch tecla {
		case "\x1b[A", "k":
			indice = (indice - 1 + len(lista)) % len(lista)
		case "\x1b[B", "j":
			indice = (indice + 1) % len(lista)
		case "\r", "\n":
			return lista[indice], nil
		case "esc", "\x03":
			return cuentas.Perfil{}, fmt.Errorf("seleccion cancelada")
		}
		render(false)
	}
}
