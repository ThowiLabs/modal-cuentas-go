package modalapi

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func escribirEnv(t *testing.T, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestLeerDotenv(t *testing.T) {
	ruta := escribirEnv(t, `# comentario
HF_TOKEN=hf_abc123
export GITHUB_TOKEN="ghp_con \"comillas\" y\nsalto"
SIMPLE='literal $sin-expandir'
CON_ESPACIOS = valor con espacios
VACIA=
CON_NOTA=valor # esto es nota
IGUAL=DENTRO=DEL=VALOR
HF_TOKEN=hf_repetido_gana
`)
	valores, orden, err := LeerDotenv(ruta)
	if err != nil {
		t.Fatal(err)
	}
	esperados := map[string]string{
		"HF_TOKEN":     "hf_repetido_gana",
		"GITHUB_TOKEN": "ghp_con \"comillas\" y\nsalto",
		"SIMPLE":       "literal $sin-expandir",
		"CON_ESPACIOS": "valor con espacios",
		"VACIA":        "",
		"CON_NOTA":     "valor",
		"IGUAL":        "DENTRO=DEL=VALOR",
	}
	if !reflect.DeepEqual(valores, esperados) {
		t.Fatalf("valores = %v, quiero %v", valores, esperados)
	}
	ordenEsperado := []string{"HF_TOKEN", "GITHUB_TOKEN", "SIMPLE", "CON_ESPACIOS", "VACIA", "CON_NOTA", "IGUAL"}
	if !reflect.DeepEqual(orden, ordenEsperado) {
		t.Fatalf("orden = %v, quiero %v", orden, ordenEsperado)
	}
}

func TestLeerDotenvErrores(t *testing.T) {
	if _, _, err := LeerDotenv(filepath.Join(t.TempDir(), "no-existe.env")); err == nil {
		t.Fatal("archivo inexistente debe dar error")
	}
	ruta := escribirEnv(t, "BIEN=1\nLINEA_SIN_IGUAL\n")
	if _, _, err := LeerDotenv(ruta); err == nil {
		t.Fatal("linea sin = debe dar error")
	}
}
