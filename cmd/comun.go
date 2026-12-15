// Paquete cmd: comandos del CLI modal-cuentas-go.
//
// Cada comando es una funcion Ejecutar que recibe sus argumentos. La ayuda
// de cada uno se imprime con -h. Los comandos que tocan la API real lo hacen
// solo en lectura, salvo apps detener / apps iniciar / proyectos desplegar,
// que piden confirmacion explicita (--si) o actuan sobre lo que el usuario
// indico.
package cmd

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

// Version del CLI, la fija main.go al arrancar.
var Version = "dev"

// reordenarFlags mueve las opciones (--opcion valor, --opcion=valor,
// --booleano) antes de los argumentos posicionales. El paquete flag deja de
// leer opciones al encontrar el primer argumento posicional, asi que sin
// esto `apps detener <id> --cuenta x` no entenderia --cuenta.
func reordenarFlags(fs *flag.FlagSet, args []string) []string {
	var opciones, posicionales []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			posicionales = append(posicionales, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			nombre := strings.TrimLeft(a, "-")
			if j := strings.Index(nombre, "="); j >= 0 {
				nombre = nombre[:j]
			}
			opciones = append(opciones, a)
			// Una opcion no booleana sin "=" consume el siguiente valor.
			if !strings.Contains(a, "=") {
				if f := fs.Lookup(nombre); f != nil {
					if _, esBool := f.Value.(interface{ IsBoolFlag() bool }); !esBool {
						if i+1 < len(args) {
							i++
							opciones = append(opciones, args[i])
						}
					}
				}
			}
			continue
		}
		posicionales = append(posicionales, a)
	}
	return append(opciones, posicionales...)
}

// dinero formatea un importe en dolares con dos decimales.
func dinero(v float64) string {
	return fmt.Sprintf("$%.2f", v)
}

// perfiles resuelve el archivo de cuentas y devuelve sus perfiles.
func perfiles(config string) ([]cuentas.Perfil, float64, string, error) {
	lista, presupuesto, ruta, _, err := cuentas.CargarPerfiles(config)
	if err != nil {
		return nil, 0, "", err
	}
	return lista, presupuesto, ruta, nil
}

// filtrarPerfiles deja solo el perfil pedido, o todos si nombre es "".
func filtrarPerfiles(lista []cuentas.Perfil, nombre string) ([]cuentas.Perfil, error) {
	if nombre == "" {
		return lista, nil
	}
	p, err := cuentas.Buscar(lista, nombre)
	if err != nil {
		return nil, err
	}
	return []cuentas.Perfil{p}, nil
}

// resultado agrupa lo que devuelve una consulta por cuenta.
type resultado[T any] struct {
	Perfil cuentas.Perfil
	Valor  T
	Error  error
}

// enParalelo ejecuta fn una vez por perfil, a la vez, y devuelve los
// resultados ordenados por nombre de cuenta.
func enParalelo[T any](lista []cuentas.Perfil, fn func(context.Context, cuentas.Perfil) (T, error)) []resultado[T] {
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancelar()
	salida := make([]resultado[T], len(lista))
	var wg sync.WaitGroup
	for i, p := range lista {
		wg.Add(1)
		go func(i int, p cuentas.Perfil) {
			defer wg.Done()
			valor, err := fn(ctx, p)
			salida[i] = resultado[T]{Perfil: p, Valor: valor, Error: err}
		}(i, p)
	}
	wg.Wait()
	sort.Slice(salida, func(i, j int) bool { return salida[i].Perfil.Nombre < salida[j].Perfil.Nombre })
	return salida
}

// cliente abre un cliente de la API para un perfil y lo cierra al terminar.
func cliente(ctx context.Context, p cuentas.Perfil) (*modalapi.Cliente, error) {
	return modalapi.Nuevo(ctx, p)
}

// salirError imprime el error en stderr y termina con codigo 1.
func salirError(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}

// imprimirJSON escribe un valor como JSON con sangria en stdout.
// Es la salida de los comandos con --json: solo JSON valido, sin texto.
func imprimirJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		salirError(err)
	}
}
