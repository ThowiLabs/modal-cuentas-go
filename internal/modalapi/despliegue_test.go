package modalapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArchivosProyecto(t *testing.T) {
	raiz := t.TempDir()
	archivos := map[string]string{
		"app.py":                  "import modal\n",
		"requisitos.txt":          "modal\n",
		"sub/otro.py":             "x = 1\n",
		".git/config":             "x",
		"__pycache__/app.pyc":     "x",
		"modulo.pyc":              "x",
		".venv/lib/cosa.py":       "x",
		"node_modules/x/index.js": "x",
	}
	for rel, contenido := range archivos {
		ruta := filepath.Join(raiz, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(ruta), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ArchivosProyecto(raiz)
	if err != nil {
		t.Fatalf("ArchivosProyecto: %v", err)
	}
	quiere := []string{"app.py", "requisitos.txt", filepath.Join("sub", "otro.py")}
	if len(got) != len(quiere) {
		t.Fatalf("archivos = %v, quiero %v", got, quiere)
	}
	for i := range quiere {
		if got[i] != quiere[i] {
			t.Errorf("archivos[%d] = %q, quiero %q", i, got[i], quiere[i])
		}
	}
}
