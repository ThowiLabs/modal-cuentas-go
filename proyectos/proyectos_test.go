package proyectos

import (
	"os"
	"path/filepath"
	"testing"
)

func escribir(t *testing.T, ruta, contenido string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0600); err != nil {
		t.Fatal(err)
	}
}

const appPy = "import modal\napp = modal.App(\"mi-app\")\n@app.function()\ndef f():\n    pass\n"

func TestEscanear(t *testing.T) {
	raiz := t.TempDir()
	escribir(t, filepath.Join(raiz, "a.py"), appPy)
	escribir(t, filepath.Join(raiz, "sub", "b.py"), "import modal\n@app.function()\ndef g():\n    pass\n")
	escribir(t, filepath.Join(raiz, "sub", "deep", "c.py"), appPy)
	escribir(t, filepath.Join(raiz, "a", "b", "c.py"), appPy)      // 2 niveles: dentro
	escribir(t, filepath.Join(raiz, "a", "b", "c", "d.py"), appPy) // 3 niveles: fuera
	escribir(t, filepath.Join(raiz, "sin-modal.py"), "app = modal.App(\"x\")\n")
	escribir(t, filepath.Join(raiz, "sin-marcador.py"), "import modal\nprint('hola')\n")
	escribir(t, filepath.Join(raiz, "__pycache__", "d.py"), appPy)
	escribir(t, filepath.Join(raiz, ".venv", "e.py"), appPy)
	escribir(t, filepath.Join(raiz, "notas.txt"), appPy)

	hallazgos, err := Escanear(raiz, 2)
	if err != nil {
		t.Fatalf("Escanear: %v", err)
	}
	quiere := map[string]string{
		filepath.Join(raiz, "a.py"):                "mi-app",
		filepath.Join(raiz, "sub", "b.py"):         "",
		filepath.Join(raiz, "sub", "deep", "c.py"): "mi-app",
		filepath.Join(raiz, "a", "b", "c.py"):      "mi-app",
	}
	if len(hallazgos) != len(quiere) {
		t.Fatalf("hallazgos = %v, quiero %d", hallazgos, len(quiere))
	}
	for _, h := range hallazgos {
		app, ok := quiere[h.Archivo]
		if !ok {
			t.Errorf("hallazgo inesperado: %s", h.Archivo)
			continue
		}
		if h.App != app {
			t.Errorf("%s: app = %q, quiero %q", h.Archivo, h.App, app)
		}
	}
}

func TestEscanearRaizInexistente(t *testing.T) {
	hallazgos, err := Escanear(filepath.Join(t.TempDir(), "no-existe"), 2)
	if err != nil {
		t.Fatalf("Escanear: %v", err)
	}
	if len(hallazgos) != 0 {
		t.Errorf("hallazgos = %v, quiero ninguno", hallazgos)
	}
}

func TestDetectarNombreApp(t *testing.T) {
	if got := DetectarNombreApp(appPy); got != "mi-app" {
		t.Errorf("DetectarNombreApp = %q", got)
	}
	if got := DetectarNombreApp("import modal\n"); got != "" {
		t.Errorf("DetectarNombreApp sin App = %q", got)
	}
}
