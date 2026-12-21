// Paquete cuentas: gestion de perfiles de Modal y configuracion portable.
//
// La configuracion vive junto al ejecutable (cuentas.toml) o en la ruta que
// indique MODAL_CONFIG_PATH. Los tokens solo se leen en tiempo de ejecucion;
// nunca se escriben en el repositorio ni en los registros.
package cuentas

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// PresupuestoMensualPorDefecto es el credito mensual del plan Starter de Modal.
// Es el mismo presupuesto que usa modal-cuentas (Python) para calcular el
// credito restante: Modal no expone un "credito restante" en su API.
const PresupuestoMensualPorDefecto = 30.0

// Perfil es una cuenta de Modal: nombre y credenciales de su token.
// Es un struct plano a proposito: quien usa la libreria puede
// guardarlo donde quiera (archivo toml, base de datos en texto
// plano, memoria) y pasarlo tal cual a modalapi.Nuevo.
type Perfil struct {
	Nombre      string `json:"nombre"`
	TokenID     string `json:"token_id"`
	TokenSecret string `json:"token_secret"`
	Activo      bool   `json:"activo"`
}

// NuevoPerfil crea un perfil validando nombre y credenciales, para
// guardarlo en el almacen que sea (toml, DB, memoria). No comprueba
// el token contra la API: eso es modalapi.VerificarToken.
func NuevoPerfil(nombre, tokenID, tokenSecret string) (Perfil, error) {
	nombre = strings.TrimSpace(nombre)
	tokenID = strings.TrimSpace(tokenID)
	tokenSecret = strings.TrimSpace(tokenSecret)
	if err := ValidarNombrePerfil(nombre); err != nil {
		return Perfil{}, err
	}
	if tokenID == "" || tokenSecret == "" {
		return Perfil{}, fmt.Errorf("el token de %q necesita token_id y token_secret", nombre)
	}
	return Perfil{Nombre: nombre, TokenID: tokenID, TokenSecret: tokenSecret}, nil
}

// Origen describe de donde salio un perfil, sin revelar credenciales.
type Origen struct {
	Ruta        string
	Descripcion string
}

// rutaEjecutable devuelve el directorio del ejecutable en curso.
func rutaEjecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("no se pudo localizar el ejecutable: %w", err)
	}
	return filepath.Dir(exe), nil
}

// RutaLocal es la ruta del archivo de cuentas portable, junto al ejecutable.
func RutaLocal() (string, error) {
	dir, err := rutaEjecutable()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cuentas.toml"), nil
}

// ResolverToml decide que archivo .modal.toml leer, en este orden:
//  1. La ruta explicita que se pase como argumento (o MODAL_CONFIG_PATH).
//  2. cuentas.toml junto al ejecutable, si existe.
//  3. ~/.modal.toml del usuario.
func ResolverToml(explicita string) (ruta string, descripcion string, err error) {
	if explicita != "" {
		if _, statErr := os.Stat(explicita); statErr != nil {
			return "", "", fmt.Errorf("el archivo de configuracion %q no existe", explicita)
		}
		return explicita, "ruta indicada por el usuario", nil
	}
	if env := os.Getenv("MODAL_CONFIG_PATH"); env != "" {
		if _, statErr := os.Stat(env); statErr != nil {
			return "", "", fmt.Errorf("MODAL_CONFIG_PATH apunta a %q, que no existe", env)
		}
		return env, "MODAL_CONFIG_PATH", nil
	}
	local, err := RutaLocal()
	if err == nil {
		if _, statErr := os.Stat(local); statErr == nil {
			return local, "cuentas.toml junto al ejecutable", nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", fmt.Errorf("no se encontro ningun archivo de cuentas y no se pudo localizar el directorio del usuario: %w", err)
	}
	defecto := filepath.Join(home, ".modal.toml")
	if _, statErr := os.Stat(defecto); statErr != nil {
		return "", "", fmt.Errorf("no se encontro ningun archivo de cuentas (se busco cuentas.toml junto al ejecutable y %s)", defecto)
	}
	return defecto, "~/.modal.toml", nil
}

// Cargar lee los perfiles de un archivo .modal.toml. Cada tabla de primer
// nivel con token_id es un perfil. La tabla [presupuesto] es opcional.
func Cargar(ruta string) ([]Perfil, float64, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, 0, fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	var crudo map[string]any
	if err := toml.Unmarshal(datos, &crudo); err != nil {
		return nil, 0, fmt.Errorf("el archivo %s no es TOML valido: %w", ruta, err)
	}
	presupuesto := PresupuestoMensualPorDefecto
	if tabla, ok := crudo["presupuesto"].(map[string]any); ok {
		if mensual, ok := tabla["mensual"].(float64); ok && mensual > 0 {
			presupuesto = mensual
		}
	}
	var perfiles []Perfil
	for nombre, valor := range crudo {
		tabla, ok := valor.(map[string]any)
		if !ok {
			continue
		}
		tokenID, _ := tabla["token_id"].(string)
		tokenSecret, _ := tabla["token_secret"].(string)
		if tokenID == "" || tokenSecret == "" {
			continue
		}
		activo, _ := tabla["active"].(bool)
		perfiles = append(perfiles, Perfil{
			Nombre:      nombre,
			TokenID:     tokenID,
			TokenSecret: tokenSecret,
			Activo:      activo,
		})
	}
	sort.Slice(perfiles, func(i, j int) bool { return perfiles[i].Nombre < perfiles[j].Nombre })
	return perfiles, presupuesto, nil
}

// CargarPerfiles resuelve el archivo de cuentas y lo carga.
func CargarPerfiles(rutaExplicita string) ([]Perfil, float64, string, string, error) {
	ruta, descripcion, err := ResolverToml(rutaExplicita)
	if err != nil {
		return nil, 0, "", "", err
	}
	perfiles, presupuesto, err := Cargar(ruta)
	if err != nil {
		return nil, 0, "", "", err
	}
	if len(perfiles) == 0 {
		return nil, 0, "", "", fmt.Errorf("el archivo %s no contiene ningun perfil con token_id y token_secret", ruta)
	}
	return perfiles, presupuesto, ruta, descripcion, nil
}

// Buscar devuelve el perfil con ese nombre, o un error si no existe.
func Buscar(perfiles []Perfil, nombre string) (Perfil, error) {
	for _, p := range perfiles {
		if p.Nombre == nombre {
			return p, nil
		}
	}
	return Perfil{}, fmt.Errorf("la cuenta %q no existe en el archivo de cuentas", nombre)
}

// MascararToken es el port de mask_token de modal-cuentas (Python):
// "ak-1234...abcd" -> "ak-...abcd". Nunca muestra el token completo.
// Un token de 8 caracteres o menos se muestra como "***".
func MascararToken(tokenID string) string {
	tokenID = strings.TrimSpace(tokenID)
	if len(tokenID) <= 8 {
		return "***"
	}
	return tokenID[:3] + "..." + tokenID[len(tokenID)-4:]
}

// Sincronizar copia las cuentas de este PC al archivo portable junto
// al ejecutable, para que el modo portable vea las mismas cuentas sin
// agregarlas una por una. Port de sync_local_accounts de modal-cuentas
// (Python). origen es el archivo de cuentas del PC (por defecto
// MODAL_CONFIG_PATH o ~/.modal.toml) y destino el archivo portable
// (por defecto cuentas.toml junto al ejecutable). Devuelve los nombres
// de los perfiles copiados. Si origen y destino son el mismo archivo
// no copia nada y devuelve sus perfiles. Si el origen no existe
// devuelve una lista vacia sin error.
func Sincronizar(origen, destino string) ([]string, error) {
	if origen == "" {
		if env := os.Getenv("MODAL_CONFIG_PATH"); env != "" {
			origen = env
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("no se pudo localizar el directorio del usuario: %w", err)
			}
			origen = filepath.Join(home, ".modal.toml")
		}
	}
	if destino == "" {
		local, err := RutaLocal()
		if err != nil {
			return nil, err
		}
		destino = local
	}
	if _, err := os.Stat(origen); err != nil {
		return []string{}, nil
	}
	absOrigen, _ := filepath.Abs(origen)
	absDestino, _ := filepath.Abs(destino)
	if absOrigen == absDestino {
		perfiles, _, err := Cargar(origen)
		if err != nil {
			return nil, err
		}
		return nombres(perfiles), nil
	}
	datos, err := os.ReadFile(origen)
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer %s: %w", origen, err)
	}
	if err := os.MkdirAll(filepath.Dir(destino), 0755); err != nil {
		return nil, fmt.Errorf("no se pudo crear %s: %w", filepath.Dir(destino), err)
	}
	if err := os.WriteFile(destino, datos, 0600); err != nil {
		return nil, fmt.Errorf("no se pudo escribir %s: %w", destino, err)
	}
	perfiles, _, err := Cargar(destino)
	if err != nil {
		return nil, err
	}
	return nombres(perfiles), nil
}

// nombres devuelve los nombres de los perfiles, ordenados.
func nombres(perfiles []Perfil) []string {
	salida := make([]string, 0, len(perfiles))
	for _, p := range perfiles {
		salida = append(salida, p.Nombre)
	}
	sort.Strings(salida)
	return salida
}

// ejecutable. No toca ningun otro archivo de cuentas. Si el perfil ya
// existe y no se pasa forzar, devuelve un error.
func Agregar(nombre, tokenID, tokenSecret string, activo, forzar bool) (string, error) {
	ruta, err := RutaLocal()
	if err != nil {
		return "", err
	}
	if err := GuardarPerfilEn(ruta, nombre, tokenID, tokenSecret, activo, forzar); err != nil {
		return "", err
	}
	return ruta, nil
}

// SanitizarNombrePerfil deja un nombre valido para perfil, como
// _sanitize_profile_name en Python: lo que no sea letra, numero,
// guion o guion bajo se cambia por "-", y se quitan los "-" y "_"
// de los extremos.
func SanitizarNombrePerfil(nombre string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(nombre) {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-_")
}

// GuardarPerfilEn escribe (o actualiza) un perfil en el archivo de
// cuentas `ruta`. Si el perfil ya existe y no se pasa forzar, devuelve
// un error. Solo toca ese archivo; los tokens quedan en el.
func GuardarPerfilEn(ruta, nombre, tokenID, tokenSecret string, activo, forzar bool) error {
	crudo := map[string]any{}
	if datos, err := os.ReadFile(ruta); err == nil {
		if err := toml.Unmarshal(datos, &crudo); err != nil {
			return fmt.Errorf("%s existe pero no es TOML valido: %w", ruta, err)
		}
	}
	if _, existe := crudo[nombre]; existe && !forzar {
		return fmt.Errorf("la cuenta %q ya existe; usa --forzar para sobrescribirla", nombre)
	}
	tabla := map[string]any{
		"token_id":     tokenID,
		"token_secret": tokenSecret,
	}
	if activo {
		tabla["active"] = true
	}
	crudo[nombre] = tabla
	salida, err := toml.Marshal(crudo)
	if err != nil {
		return fmt.Errorf("no se pudo generar %s: %w", ruta, err)
	}
	if err := os.WriteFile(ruta, salida, 0600); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return nil
}
