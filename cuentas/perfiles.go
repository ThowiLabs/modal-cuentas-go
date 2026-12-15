// Perfiles: eliminar y renombrar cuentas en el archivo de cuentas.
//
// Igual que delete_profile / rename_profile de modal-cuentas (Python):
// la edicion es por lineas, no reescribiendo el TOML entero, para
// conservar comentarios, orden y el resto de tablas ([limites],
// [presupuesto], [alarmas]...). Antes de escribir se guarda una copia
// de seguridad con sufijo .bak (cuentas.toml.bak).
//
// Borrar un perfil solo quita su credencial de esta PC. Para revocar
// el token en el servidor hay que borrarlo en el dashboard de Modal
// (Settings > API Tokens). Renombrar tambien renombra su limite propio
// en [limites] si lo tiene, para que el tope siga a la cuenta.
package cuentas

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// nombrePerfilValido es el patron de Python para nombres de perfil:
// letras, numeros, guion (-) y guion bajo (_), sin espacios.
var nombrePerfilValido = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// ValidarNombrePerfil comprueba que un nombre sirva como perfil.
func ValidarNombrePerfil(nombre string) error {
	if !nombrePerfilValido.MatchString(nombre) {
		return fmt.Errorf("el nombre de la cuenta %q solo admite letras, numeros, guion (-) y guion bajo (_), sin espacios", nombre)
	}
	return nil
}

// encabezadoSeccion es una linea "[nombre]" (con o sin comillas).
var encabezadoSeccion = regexp.MustCompile(`^\s*\[\s*([^\]]+?)\s*\]\s*$`)

// nombreSeccion extrae el nombre de un encabezado de seccion TOML, o
// "" si la linea no es un encabezado.
func nombreSeccion(linea string) string {
	m := encabezadoSeccion.FindStringSubmatch(linea)
	if m == nil {
		return ""
	}
	return strings.Trim(m[1], `"'`)
}

// copiarRespaldo guarda una copia del archivo con sufijo .bak.
func copiarRespaldo(ruta string) error {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	if err := os.WriteFile(ruta+".bak", datos, 0600); err != nil {
		return fmt.Errorf("no se pudo guardar la copia de seguridad %s.bak: %w", ruta, err)
	}
	return nil
}

// Eliminar borra un perfil del archivo de cuentas, con copia .bak.
// Devuelve un error si el perfil no existe.
func Eliminar(ruta, nombre string) error {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	lineas := strings.SplitAfter(string(datos), "\n")
	var salida []string
	omitir := false
	encontrado := false
	for _, linea := range lineas {
		if seccion := nombreSeccion(linea); seccion != "" {
			omitir = seccion == nombre
			if omitir {
				encontrado = true
				continue
			}
		}
		if !omitir {
			salida = append(salida, linea)
		}
	}
	if !encontrado {
		return fmt.Errorf("la cuenta %q no existe en %s", nombre, ruta)
	}
	if err := copiarRespaldo(ruta); err != nil {
		return err
	}
	if err := os.WriteFile(ruta, []byte(strings.Join(salida, "")), 0600); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return nil
}

// Renombrar cambia el nombre de un perfil en el archivo de cuentas,
// con copia .bak. Tambien renombra su limite propio en [limites] si
// lo tiene. Devuelve un error si el perfil viejo no existe, si ya
// existe uno con el nombre nuevo o si el nombre nuevo no es valido.
func Renombrar(ruta, viejo, nuevo string) error {
	if err := ValidarNombrePerfil(nuevo); err != nil {
		return err
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	lineas := strings.SplitAfter(string(datos), "\n")
	var salida []string
	encontradoViejo := false
	enLimites := false
	// claveLimite es una linea "nombre = monto" dentro de [limites].
	// Sin $ final: la linea trae el salto de linea y .* no lo come.
	claveLimite := regexp.MustCompile(`^(\s*)` + regexp.QuoteMeta(viejo) + `(\s*=.*)`)
	for _, linea := range lineas {
		if seccion := nombreSeccion(linea); seccion != "" {
			enLimites = seccion == "limites"
			if seccion == nuevo {
				return fmt.Errorf("ya existe una cuenta llamada %q", nuevo)
			}
			if seccion == viejo {
				encontradoViejo = true
				salida = append(salida, "["+nuevo+"]\n")
				continue
			}
		} else if enLimites {
			if m := claveLimite.FindStringSubmatch(linea); m != nil {
				salida = append(salida, m[1]+nuevo+m[2]+"\n")
				continue
			}
		}
		salida = append(salida, linea)
	}
	if !encontradoViejo {
		return fmt.Errorf("la cuenta %q no existe en %s", viejo, ruta)
	}
	if err := copiarRespaldo(ruta); err != nil {
		return err
	}
	if err := os.WriteFile(ruta, []byte(strings.Join(salida, "")), 0600); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return nil
}
