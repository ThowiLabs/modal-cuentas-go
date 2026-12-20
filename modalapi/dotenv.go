package modalapi

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// LeerDotenv lee un archivo .env y devuelve sus pares clave=valor y
// las claves en orden de primera aparicion. Es el equivalente de
// `modal secret create --from-dotenv` del CLI de Python
// (python-dotenv), con estas reglas:
//
//   - Lineas vacias y comentarios (#...) se ignoran.
//   - Prefijo opcional `export `.
//   - Espacios alrededor del `=` se recortan.
//   - Valor entre comillas simples: literal. Entre comillas dobles:
//     se procesan los escapes \n, \r, \t, \\ y \".
//   - Valor sin comillas: comentario en linea tras un espacio
//     (`CLAVE=valor # nota`) se descarta.
//   - Clave repetida: gana la ultima, como python-dotenv.
//   - Una linea sin `=` es error, con su numero de linea.
//
// No hay interpolacion de variables (${OTRA}); el valor va tal cual.
func LeerDotenv(ruta string) (map[string]string, []string, error) {
	archivo, err := os.Open(ruta)
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo leer el archivo .env: %w", err)
	}
	defer archivo.Close()

	valores := map[string]string{}
	var orden []string
	escaner := bufio.NewScanner(archivo)
	// Lineas largas (tokens, claves PEM en una linea) sin truncar.
	escaner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	numero := 0
	for escaner.Scan() {
		numero++
		linea := strings.TrimSpace(strings.TrimPrefix(escaner.Text(), "\ufeff"))
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		linea = strings.TrimSpace(strings.TrimPrefix(linea, "export "))
		clave, valor, ok := strings.Cut(linea, "=")
		clave = strings.TrimSpace(clave)
		if !ok || clave == "" || strings.ContainsAny(clave, " \t") {
			return nil, nil, fmt.Errorf("%s:%d: linea .env no valida (se espera CLAVE=VALOR): %q", ruta, numero, linea)
		}
		valor = strings.TrimSpace(valor)
		switch {
		case len(valor) >= 2 && valor[0] == '\'' && valor[len(valor)-1] == '\'':
			valor = valor[1 : len(valor)-1]
		case len(valor) >= 2 && valor[0] == '"' && valor[len(valor)-1] == '"':
			valor = desescaparDotenv(valor[1 : len(valor)-1])
		default:
			if i := strings.Index(valor, " #"); i >= 0 {
				valor = strings.TrimSpace(valor[:i])
			}
		}
		if _, existe := valores[clave]; !existe {
			orden = append(orden, clave)
		}
		valores[clave] = valor
	}
	if err := escaner.Err(); err != nil {
		return nil, nil, fmt.Errorf("leyendo %s: %w", ruta, err)
	}
	return valores, orden, nil
}

// desescaparDotenv procesa los escapes de un valor entre comillas
// dobles, como python-dotenv.
func desescaparDotenv(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			default:
				b.WriteByte(s[i])
				b.WriteByte(s[i+1])
			}
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
