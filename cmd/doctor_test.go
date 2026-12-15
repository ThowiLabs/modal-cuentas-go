package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRevisarPermisos(t *testing.T) {
	bueno := filepath.Join(t.TempDir(), "cuentas.toml")
	if err := os.WriteFile(bueno, []byte("[a]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if rev := revisarPermisos(bueno); rev.Estado != "ok" {
		t.Errorf("0600 deberia ser ok: %+v", rev)
	}
	malo := filepath.Join(t.TempDir(), "cuentas2.toml")
	if err := os.WriteFile(malo, []byte("[a]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if rev := revisarPermisos(malo); rev.Estado != "aviso" {
		t.Errorf("0644 deberia ser aviso: %+v", rev)
	}
	if rev := revisarPermisos(filepath.Join(t.TempDir(), "noexiste.toml")); rev.Estado != "error" {
		t.Errorf("archivo inexistente deberia ser error: %+v", rev)
	}
}
