//go:build !windows && !darwin && !linux

package modalapi

// versionSO en sistemas sin lectura conocida: "0", como un release
// desconocido; la cadena sigue teniendo tres partes.
func versionSO() string { return "0" }
