package cmd

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ThowiLabs/modal-cuentas-go/cuentas"
	"github.com/ThowiLabs/modal-cuentas-go/internal/navegador"
	"github.com/ThowiLabs/modal-cuentas-go/internal/terminal"
	"github.com/ThowiLabs/modal-cuentas-go/modalapi"
)

// parseMonto convierte un texto a importe en dolares. Sale con error si
// no es un numero valido mayor que cero.
func parseMonto(texto string) float64 {
	monto, err := strconv.ParseFloat(texto, 64)
	if err != nil || monto <= 0 {
		fmt.Fprintf(os.Stderr, "error: el monto %q no es un importe valido mayor que cero\n", texto)
		os.Exit(2)
	}
	return monto
}

// cuentaListaJSON es un item de `cuentas listar --json`.
type cuentaListaJSON struct {
	Cuenta string  `json:"cuenta"`
	Token  string  `json:"token"`
	Limite float64 `json:"limite"`
	Origen string  `json:"origen"`
	Activa bool    `json:"activa"`
}

// cuentaGuardadaJSON es la salida de `cuentas agregar --json`.
type cuentaGuardadaJSON struct {
	Cuenta  string `json:"cuenta"`
	Archivo string `json:"archivo"`
}

// cuentaActivaJSON es la salida de `cuentas activa --json`.
type cuentaActivaJSON struct {
	Cuenta  string `json:"cuenta"`
	Activa  bool   `json:"activa"`
	Archivo string `json:"archivo"`
}

// cuentaVerificadaJSON es un item de `cuentas verificar --json`.
type cuentaVerificadaJSON struct {
	Cuenta      string `json:"cuenta"`
	Token       string `json:"token"`
	Workspace   string `json:"workspace,omitempty"`
	Usuario     string `json:"usuario,omitempty"`
	NombreToken string `json:"nombre_token,omitempty"`
	Creado      string `json:"creado,omitempty"`
	Expira      string `json:"expira,omitempty"`
	Estado      string `json:"estado"`
	Error       string `json:"error,omitempty"`
}

// cuentaSinUsoJSON es un item de `cuentas sin-uso --json`.
type cuentaSinUsoJSON struct {
	Cuenta  string  `json:"cuenta"`
	Gastado float64 `json:"gastado"`
	Libre   float64 `json:"libre"`
	Estado  string  `json:"estado"`
	Error   string  `json:"error,omitempty"`
}

// limiteJSON es un item del listado de `cuentas limite --json`.
type limiteJSON struct {
	Cuenta string  `json:"cuenta"`
	Limite float64 `json:"limite"`
	Origen string  `json:"origen"`
}

// limitesListaJSON es la salida de `cuentas limite --json` sin argumentos.
type limitesListaJSON struct {
	PorDefecto float64      `json:"por_defecto"`
	Limites    []limiteJSON `json:"limites"`
}

// limiteFijadoJSON es la salida de `cuentas limite <cuenta> <monto>
// --json` y de `cuentas limite --todas <monto> --json`.
type limiteFijadoJSON struct {
	Cuenta  string  `json:"cuenta,omitempty"`
	Todas   bool    `json:"todas,omitempty"`
	Limite  float64 `json:"limite"`
	Cuentas int     `json:"cuentas,omitempty"`
	Archivo string  `json:"archivo"`
}

// cuentaEliminadaJSON es la salida de `cuentas eliminar --json`.
type cuentaEliminadaJSON struct {
	Cuenta    string `json:"cuenta"`
	Archivo   string `json:"archivo"`
	Respaldo  string `json:"respaldo,omitempty"`
	Ejecutado bool   `json:"ejecutado"`
}

// cuentaRenombradaJSON es la salida de `cuentas renombrar --json`.
type cuentaRenombradaJSON struct {
	Cuenta   string `json:"cuenta"`
	Nueva    string `json:"nueva"`
	Archivo  string `json:"archivo"`
	Respaldo string `json:"respaldo,omitempty"`
}

// Cuentas ejecuta el subcomando cuentas: listar, agregar, activa, usar,
// modo, sin-uso, limite, eliminar y renombrar.
func Cuentas(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas <listar|agregar|activa|usar|modo|sin-uso|limite|eliminar|renombrar|verificar|terminal>")
		os.Exit(2)
	}
	switch args[0] {
	case "listar":
		cuentasListar(args[1:])
	case "agregar":
		cuentasAgregar(args[1:])
	case "activa", "usar":
		cuentasActiva(args[1:])
	case "modo":
		cuentasModo(args[1:])
	case "sin-uso":
		cuentasSinUso(args[1:])
	case "limite":
		cuentasLimite(args[1:])
	case "verificar":
		cuentasVerificar(args[1:])
	case "terminal":
		cuentasTerminal(args[1:])
	case "sincronizar":
		cuentasSincronizar(args[1:])
	case "eliminar":
		cuentasEliminar(args[1:])
	case "renombrar":
		cuentasRenombrar(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido: cuentas %s\n", args[0])
		os.Exit(2)
	}
}

func cuentasListar(args []string) {
	fs := flag.NewFlagSet("cuentas listar", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer (por defecto: MODAL_CONFIG_PATH, cuentas.toml junto al ejecutable o ~/.modal.toml)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas listar [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Lista las cuentas del archivo de cuentas. Solo muestra nombres; nunca tokens.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	limites, err := cuentas.LeerLimites(ruta)
	if err != nil {
		limites = cuentas.Limites{PorDefecto: cuentas.LimitePorDefecto, PorCuenta: map[string]float64{}}
	}
	if *enJSON {
		salida := make([]cuentaListaJSON, 0, len(lista))
		for _, p := range lista {
			salida = append(salida, cuentaListaJSON{Cuenta: p.Nombre, Token: cuentas.MascararToken(p.TokenID), Limite: limites.Para(p.Nombre), Origen: limites.Origen(p.Nombre), Activa: p.Activo})
		}
		imprimirJSON(salida)
		return
	}
	fmt.Printf("Cuentas (%d) en %s:\n", len(lista), ruta)
	fmt.Printf("%-28s %-16s %10s %s\n", "CUENTA", "TOKEN", "LIMITE", "ACTIVA")
	for _, p := range lista {
		activa := ""
		if p.Activo {
			activa = "si"
		}
		fmt.Printf("%-28s %-16s %10s %s\n", p.Nombre, cuentas.MascararToken(p.TokenID), dinero(limites.Para(p.Nombre)), activa)
	}
}

func cuentasAgregar(args []string) {
	fs := flag.NewFlagSet("cuentas agregar", flag.ExitOnError)
	tokenID := fs.String("token-id", "", "token id de Modal (obligatorio, salvo --navegador)")
	tokenSecret := fs.String("token-secret", "", "token secret de Modal (obligatorio, salvo --navegador)")
	config := fs.String("config", "", "ruta del archivo .modal.toml a usar (con --navegador)")
	navegador := fs.Bool("navegador", false, "crear la cuenta en el navegador (modal token new en Go, sin CLI de Python)")
	nombre := fs.String("nombre", "", "nombre del perfil (con --navegador; por defecto: el nombre del workspace)")
	expira := fs.String("expira", "", "caducidad del token con --navegador (por ejemplo 7d; por defecto: la maxima del workspace)")
	sinVerificar := fs.Bool("sin-verificar", false, "no verificar el token nuevo contra la API antes de guardarlo")
	activo := fs.Bool("activo", false, "marcar la cuenta como activa")
	forzar := fs.Bool("forzar", false, "sobrescribir la cuenta si ya existe")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--activo] [--forzar] [--json]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go cuentas agregar --navegador [--nombre NOMBRE] [--expira 7d] [--activo] [--json]")
		fmt.Fprintln(os.Stderr, "Guarda la cuenta en cuentas.toml junto al ejecutable (permiso 0600), como hace modal con ~/.modal.toml.")
		fmt.Fprintln(os.Stderr, "El token solo se guarda en ese archivo local; nunca se escribe en el repositorio ni en los registros.")
		fmt.Fprintln(os.Stderr, "Con --navegador abre el navegador para autorizar con Modal (flujo token new en Go puro) y guarda el token nuevo; sin --nombre usa el nombre del workspace.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if *navegador {
		cuentasAgregarNavegador(fs, *config, *nombre, *expira, *activo, *forzar, *sinVerificar, *enJSON)
		return
	}
	if fs.NArg() != 1 || *tokenID == "" || *tokenSecret == "" {
		fs.Usage()
		os.Exit(2)
	}
	ruta, err := cuentas.Agregar(fs.Arg(0), *tokenID, *tokenSecret, *activo, *forzar)
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(cuentaGuardadaJSON{Cuenta: fs.Arg(0), Archivo: ruta})
		return
	}
	fmt.Printf("Cuenta %q guardada en %s\n", fs.Arg(0), ruta)
}

// cuentaNavegadorJSON es la salida de `cuentas agregar --navegador --json`.
type cuentaNavegadorJSON struct {
	Cuenta    string `json:"cuenta"`
	Archivo   string `json:"archivo"`
	Workspace string `json:"workspace,omitempty"`
}

// cuentasAgregarNavegador crea una cuenta con el flujo `token new` en
// Go puro: abre el navegador para autorizar con Modal y guarda el
// token nuevo en el archivo de cuentas resuelto. Sin --nombre usa el
// nombre del workspace (sanitizado; si ya existe, -2, -3...).
func cuentasAgregarNavegador(fs *flag.FlagSet, config, nombre, expira string, activo, forzar, sinVerificar, enJSON bool) {
	if fs.NArg() != 0 {
		fs.Usage()
		os.Exit(2)
	}
	if nombre != "" {
		if err := cuentas.ValidarNombrePerfil(nombre); err != nil {
			salirError(err)
		}
	}
	segundos, err := modalapi.ParseExpiracion(expira)
	if err != nil {
		salirError(err)
	}
	// Archivo de cuentas destino: el resuelto (--config, MODAL_CONFIG_PATH,
	// cuentas.toml local o ~/.modal.toml). Si no existe ninguno, se crea
	// cuentas.toml junto al ejecutable.
	ruta, err := rutaCuentasDestino(config)
	if err != nil {
		salirError(err)
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancelar()
	stub, conn, err := modalapi.DialAnonimo(ctx)
	if err != nil {
		salirError(err)
	}
	defer conn.Close()
	flujo, webURL, codigo, err := modalapi.IniciarFlujo(ctx, stub, segundos, func(url string) bool {
		if navegador.Abrir(url) {
			fmt.Println("El navegador deberia haberse abierto para autorizar con Modal.")
			return true
		}
		fmt.Println("No se pudo abrir el navegador.")
		return false
	})
	if err != nil {
		salirError(err)
	}
	fmt.Println("Autoriza en el navegador para crear el token:")
	fmt.Println(webURL)
	if codigo != "" {
		fmt.Printf("Codigo: %s\n", codigo)
	}
	fmt.Println("Esperando a que autorices en el navegador (Ctrl+C para cancelar)...")
	resultado, err := flujo.Esperar(ctx)
	if err != nil {
		salirError(err)
	}
	fmt.Println("Autenticacion completada.")
	if resultado.WorkspaceUsername != "" {
		fmt.Printf("Token del workspace %q.\n", resultado.WorkspaceUsername)
	}

	// Nombre del perfil.
	nombreFinal := nombre
	if nombreFinal == "" {
		nombreFinal = cuentas.SanitizarNombrePerfil(resultado.WorkspaceUsername)
	}
	if nombreFinal == "" {
		salirError(fmt.Errorf("no se pudo saber el nombre del workspace; indica uno con --nombre"))
	}
	// Verificar el token (salvo --sin-verificar) y resolver el workspace.
	espacio := resultado.WorkspaceUsername
	if !sinVerificar {
		perfil := cuentas.Perfil{Nombre: nombreFinal, TokenID: resultado.TokenID, TokenSecret: resultado.TokenSecret}
		cliente, err := modalapi.Nuevo(ctx, perfil)
		if err != nil {
			salirError(fmt.Errorf("el token nuevo no se pudo verificar: %w", err))
		}
		espacio = cliente.Espacio
		cliente.Cerrar()
		if nombre == "" {
			if saneado := cuentas.SanitizarNombrePerfil(espacio); saneado != "" {
				nombreFinal = saneado
			}
		}
		fmt.Println("Token verificado.")
	}
	// Nombre unico si ya existe.
	listaExistente, _, _ := cuentas.Cargar(ruta)
	tomados := map[string]bool{}
	for _, p := range listaExistente {
		tomados[p.Nombre] = true
	}
	base := nombreFinal
	for i := 2; tomados[nombreFinal] && !forzar; i++ {
		nombreFinal = fmt.Sprintf("%s-%d", base, i)
	}
	if tomados[nombreFinal] && forzar {
		// Se sobrescribe el existente.
	} else if tomados[nombreFinal] {
		salirError(fmt.Errorf("la cuenta %q ya existe; usa --forzar para sobrescribirla", nombreFinal))
	}
	activoFinal := activo || len(listaExistente) == 0
	if err := cuentas.GuardarPerfilEn(ruta, nombreFinal, resultado.TokenID, resultado.TokenSecret, activoFinal, forzar); err != nil {
		salirError(err)
	}
	avisarVariablesCredenciales()
	if enJSON {
		imprimirJSON(cuentaNavegadorJSON{Cuenta: nombreFinal, Archivo: ruta, Workspace: espacio})
		return
	}
	fmt.Printf("Cuenta %q guardada en %s (nombre del workspace de Modal).\n", nombreFinal, ruta)
}

// rutaCuentasDestino resuelve el archivo de cuentas donde guardar un
// token nuevo: el resuelto por MODAL_CONFIG_PATH / local /
// ~/.modal.toml, o cuentas.toml junto al ejecutable si no existe ninguno.
func rutaCuentasDestino(config string) (string, error) {
	if config != "" {
		return config, nil
	}
	if ruta, _, err := cuentas.ResolverToml(""); err == nil {
		return ruta, nil
	}
	return cuentas.RutaLocal()
}

// avisarVariablesCredenciales avisa si hay variables de entorno que
// sobreescribirian el token nuevo, como hace el cliente de Python.
func avisarVariablesCredenciales() {
	vars := []string{"MODAL_TOKEN_ID", "MODAL_TOKEN_SECRET", "MODAL_ACCESS_TOKEN", "MODAL_OIDC_TOKEN_FILE", "MODAL_OIDC_TRUST_ID", "MODAL_OAUTH_REFRESH_TOKEN", "MODAL_OAUTH_CLIENT_ID", "MODAL_OAUTH_JWT_KEY"}
	var puestas []string
	for _, v := range vars {
		if os.Getenv(v) != "" {
			puestas = append(puestas, v)
		}
	}
	if len(puestas) > 0 {
		fmt.Fprintf(os.Stderr, "aviso: las variables %s estan puestas y sobreescribirian estas credenciales.\n", strings.Join(puestas, ", "))
	}
}

// cuentasActiva cambia la cuenta activa en el archivo de cuentas
// resuelto (--config, MODAL_CONFIG_PATH, cuentas.toml junto al ejecutable
// o ~/.modal.toml). Solo toca el campo active; los tokens quedan igual.
// `cuentas usar` es un alias con el mismo comportamiento.
func cuentasActiva(args []string) {
	fs := flag.NewFlagSet("cuentas activa", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a modificar")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas activa <nombre> [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go cuentas usar <nombre> [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Marca una cuenta como activa y quita la marca a las demas, en el archivo de cuentas resuelto.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	nombre := fs.Arg(0)
	_, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	if err := cuentas.EstablecerActiva(ruta, nombre); err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(cuentaActivaJSON{Cuenta: nombre, Activa: true, Archivo: ruta})
		return
	}
	fmt.Printf("Cuenta activa: %q (en %s)\n", nombre, ruta)
}

// cuentaModoJSON es la salida de `cuentas modo --json`.
type cuentaModoJSON struct {
	Auto    bool   `json:"auto"`
	Modo    string `json:"modo"`
	Archivo string `json:"archivo"`
}

// cuentasModo consulta o fija el modo automatico de eleccion de cuenta
// (tabla [modo] del archivo de cuentas). Sin argumento muestra el modo
// actual; `auto` lo activa y `manual` lo apaga. El modo auto hace que
// los comandos sin --cuenta elijan solos la cuenta con menos credito
// usable que alcance.
func cuentasModo(args []string) {
	fs := flag.NewFlagSet("cuentas modo", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a modificar")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas modo [auto|manual] [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Sin argumento muestra el modo actual; auto lo activa y manual lo apaga.")
		fmt.Fprintln(os.Stderr, "Con el modo auto, los comandos sin --cuenta eligen solos la cuenta con menos crédito usable que alcance.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() > 1 {
		fs.Usage()
		os.Exit(2)
	}
	_, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	if fs.NArg() == 0 {
		modo, err := cuentas.LeerModo(ruta)
		if err != nil {
			salirError(err)
		}
		nombre := "manual"
		if modo.Auto {
			nombre = "auto"
		}
		if *enJSON {
			imprimirJSON(cuentaModoJSON{Auto: modo.Auto, Modo: nombre, Archivo: ruta})
			return
		}
		fmt.Printf("Modo: %s (en %s)\n", nombre, ruta)
		return
	}
	var auto bool
	switch fs.Arg(0) {
	case "auto":
		auto = true
	case "manual":
		auto = false
	default:
		fs.Usage()
		os.Exit(2)
	}
	if err := cuentas.EstablecerModo(ruta, auto); err != nil {
		salirError(err)
	}
	nombre := "manual"
	if auto {
		nombre = "auto"
	}
	if *enJSON {
		imprimirJSON(cuentaModoJSON{Auto: auto, Modo: nombre, Archivo: ruta})
		return
	}
	fmt.Printf("Modo: %s (en %s)\n", nombre, ruta)
}

// cuentasSinUso lista las cuentas sin gasto este mes (sin uso) o con el
// credito intacto (libre igual al presupuesto). Solo lectura contra la
// API real.
// cuentasEliminar borra una cuenta del archivo de cuentas, con copia
// .bak. Sin --si solo muestra lo que haria, sin tocar nada. Borrar
// solo quita la credencial de esta PC; para revocar el token en el
// servidor hay que borrarlo en el dashboard de Modal.
func cuentasEliminar(args []string) {
	fs := flag.NewFlagSet("cuentas eliminar", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a modificar")
	si := fs.Bool("si", false, "confirmar la eliminacion")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas eliminar <nombre> [--config RUTA] [--si] [--json]")
		fmt.Fprintln(os.Stderr, "Borra la cuenta del archivo de cuentas (con copia .bak). Sin --si solo muestra lo que haria.")
		fmt.Fprintln(os.Stderr, "Esto solo quita la credencial de esta PC; el token sigue valido hasta revocarlo en el dashboard de Modal.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	nombre := fs.Arg(0)
	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	if _, err := cuentas.Buscar(lista, nombre); err != nil {
		salirError(err)
	}
	if !*si {
		if *enJSON {
			imprimirJSON(cuentaEliminadaJSON{Cuenta: nombre, Archivo: ruta, Ejecutado: false})
			return
		}
		fmt.Printf("Se eliminaria la cuenta %q de %s (con copia .bak).\n", nombre, ruta)
		fmt.Println("No se elimino nada. Anade --si para eliminarla de verdad.")
		return
	}
	if err := cuentas.Eliminar(ruta, nombre); err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(cuentaEliminadaJSON{Cuenta: nombre, Archivo: ruta, Respaldo: ruta + ".bak", Ejecutado: true})
		return
	}
	fmt.Printf("Cuenta %q eliminada de %s (copia en %s.bak).\n", nombre, ruta, ruta)
}

// cuentasRenombrar cambia el nombre de una cuenta en el archivo de
// cuentas, con copia .bak. Tambien renombra su limite propio en
// [limites] si lo tiene.
func cuentasRenombrar(args []string) {
	fs := flag.NewFlagSet("cuentas renombrar", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a modificar")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas renombrar <viejo> <nuevo> [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Cambia el nombre de una cuenta (letras, numeros, guion y guion bajo). Guarda copia .bak.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	if fs.NArg() != 2 {
		fs.Usage()
		os.Exit(2)
	}
	viejo, nuevo := fs.Arg(0), fs.Arg(1)
	_, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	if err := cuentas.Renombrar(ruta, viejo, nuevo); err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(cuentaRenombradaJSON{Cuenta: viejo, Nueva: nuevo, Archivo: ruta, Respaldo: ruta + ".bak"})
		return
	}
	fmt.Printf("Cuenta %q renombrada a %q en %s (copia en %s.bak).\n", viejo, nuevo, ruta, ruta)
}

// cuentasVerificar comprueba cada cuenta contra la API de Modal
// (RPC TokenInfoGet, el `modal token info` del cliente de Python) y
// muestra a que workspace pertenece, quien es su dueno y cuando caduca
// el token. Una cuenta que falla se marca con su error, sin romper el
// resto. Sale con codigo 1 si alguna cuenta fallo.
func cuentasVerificar(args []string) {
	fs := flag.NewFlagSet("cuentas verificar", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "verificar solo esta cuenta")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas verificar [--cuenta NOMBRE] [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Verifica cada cuenta contra la API de Modal y muestra su workspace, dueno y caducidad del token.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, _, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	lista, err = filtrarPerfiles(lista, *cuenta)
	if err != nil {
		salirError(err)
	}

	resultados := enParalelo(lista, func(ctx context.Context, p cuentas.Perfil) (cuentaVerificadaJSON, error) {
		cliente, err := cliente(ctx, p)
		if err != nil {
			return cuentaVerificadaJSON{}, err
		}
		defer cliente.Cerrar()
		info, err := cliente.InfoToken(ctx)
		if err != nil {
			return cuentaVerificadaJSON{}, err
		}
		salida := cuentaVerificadaJSON{
			Cuenta:      p.Nombre,
			Token:       cuentas.MascararToken(p.TokenID),
			Workspace:   info.Workspace,
			Usuario:     info.Usuario,
			NombreToken: info.NombreToken,
			Estado:      "ok",
		}
		if !info.Creado.IsZero() {
			salida.Creado = info.Creado.Format("2006-01-02")
		}
		if !info.Expira.IsZero() {
			salida.Expira = info.Expira.Format("2006-01-02")
		}
		return salida, nil
	})

	fallos := 0
	salida := make([]cuentaVerificadaJSON, 0, len(resultados))
	for _, r := range resultados {
		item := r.Valor
		if r.Error != nil {
			fallos++
			item = cuentaVerificadaJSON{Cuenta: r.Perfil.Nombre, Token: cuentas.MascararToken(r.Perfil.TokenID), Estado: "error", Error: r.Error.Error()}
		}
		salida = append(salida, item)
	}
	if *enJSON {
		imprimirJSON(salida)
		if fallos > 0 {
			os.Exit(1)
		}
		return
	}
	fmt.Printf("%-28s %-16s %-24s %-20s %-12s %s\n", "CUENTA", "TOKEN", "WORKSPACE", "USUARIO", "EXPIRA", "ESTADO")
	for _, item := range salida {
		expira := item.Expira
		if expira == "" {
			expira = "sin caducidad"
		}
		estado := item.Estado
		if item.Error != "" {
			estado = "error: " + item.Error
		}
		fmt.Printf("%-28s %-16s %-24s %-20s %-12s %s\n", item.Cuenta, item.Token, item.Workspace, item.Usuario, expira, estado)
	}
	if fallos > 0 {
		fmt.Fprintf(os.Stderr, "%d cuenta(s) fallaron la verificacion.\n", fallos)
		os.Exit(1)
	}
}

// cuentaTerminalJSON es la salida de `cuentas terminal --json`.
type cuentaTerminalJSON struct {
	Cuenta string `json:"cuenta"`
	PID    int    `json:"pid"`
}

// cuentasTerminal abre una terminal del sistema con la cuenta pedida
// (o la activa, si no se pasa --cuenta) en el entorno (MODAL_PROFILE),
// en la carpeta indicada o en la actual. Port de open_terminal de
// modal-cuentas (Python): solo el shell del sistema con variables de
// entorno, sin tocar el CLI de Modal.
func cuentasTerminal(args []string) {
	fs := flag.NewFlagSet("cuentas terminal", flag.ExitOnError)
	cuenta := fs.String("cuenta", "", "cuenta para la terminal (por defecto: la activa)")
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	carpeta := fs.String("carpeta", "", "carpeta de trabajo de la terminal (por defecto: la actual)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas terminal [--cuenta NOMBRE] [--config RUTA] [--carpeta RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Abre una terminal con MODAL_PROFILE=<cuenta> en el entorno. En Windows, cmd.exe en ventana nueva.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	nombre := *cuenta
	if nombre == "" {
		for _, p := range lista {
			if p.Activo {
				nombre = p.Nombre
				break
			}
		}
		if nombre == "" {
			salirError(fmt.Errorf("no hay ninguna cuenta activa; indica una con --cuenta"))
		}
	}
	if _, err := cuentas.Buscar(lista, nombre); err != nil {
		salirError(err)
	}
	proc, err := terminal.Abrir(nombre, ruta, *carpeta)
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(cuentaTerminalJSON{Cuenta: nombre, PID: proc.Pid})
		return
	}
	fmt.Printf("Terminal abierta para la cuenta %q (PID %d).\n", nombre, proc.Pid)
}

// cuentaSincronizadaJSON es la salida de `cuentas sincronizar --json`.
type cuentaSincronizadaJSON struct {
	Cuentas []string `json:"cuentas"`
	Archivo string   `json:"archivo"`
}

// cuentasSincronizar copia las cuentas de este PC (~/.modal.toml o
// MODAL_CONFIG_PATH) al archivo portable junto al ejecutable. Port de
// sync_local_accounts de modal-cuentas (Python).
func cuentasSincronizar(args []string) {
	fs := flag.NewFlagSet("cuentas sincronizar", flag.ExitOnError)
	origen := fs.String("origen", "", "archivo de cuentas a copiar (por defecto: MODAL_CONFIG_PATH o ~/.modal.toml)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas sincronizar [--origen RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Copia las cuentas de este PC al archivo portable junto al ejecutable.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))
	nombres, err := cuentas.Sincronizar(*origen, "")
	if err != nil {
		salirError(err)
	}
	ruta, err := cuentas.RutaLocal()
	if err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(cuentaSincronizadaJSON{Cuentas: nombres, Archivo: ruta})
		return
	}
	if len(nombres) == 0 {
		fmt.Println("No hay cuentas que copiar (el archivo de origen no existe o no tiene perfiles).")
		return
	}
	fmt.Printf("Cuentas sincronizadas en %s (%d): %s\n", ruta, len(nombres), strings.Join(nombres, ", "))
}

func cuentasSinUso(args []string) {
	fs := flag.NewFlagSet("cuentas sin-uso", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a leer")
	presupuestoFlag := fs.Float64("presupuesto", 0, "presupuesto mensual por cuenta en dolares (por defecto: 30 o el de [presupuesto] del archivo de cuentas)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas sin-uso [--config RUTA] [--presupuesto USD] [--json]")
		fmt.Fprintln(os.Stderr, "Cuentas sin gasto este mes o con el credito intacto.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, presupuestoArchivo, _, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}
	presupuesto := presupuestoArchivo
	if *presupuestoFlag > 0 {
		presupuesto = *presupuestoFlag
	}
	resultados := resumenes(lista)
	encontradas := []cuentaSinUsoJSON{}
	for _, r := range resultados {
		if r.Error != nil {
			encontradas = append(encontradas, cuentaSinUsoJSON{Cuenta: r.Perfil.Nombre, Error: r.Error.Error()})
			continue
		}
		libre := presupuesto - r.Valor.Gastado
		estado := ""
		switch {
		case r.Valor.Gastado == 0:
			estado = "sin uso (gasto cero)"
		case libre >= presupuesto:
			estado = "credito intacto"
		default:
			continue
		}
		encontradas = append(encontradas, cuentaSinUsoJSON{Cuenta: r.Perfil.Nombre, Gastado: r.Valor.Gastado, Libre: libre, Estado: estado})
	}
	sinUso := 0
	for _, e := range encontradas {
		if e.Estado != "" {
			sinUso++
		}
	}
	if *enJSON {
		imprimirJSON(encontradas)
		return
	}
	fmt.Printf("%-28s %10s %10s  %s\n", "CUENTA", "GASTADO", "LIBRE", "ESTADO")
	for _, e := range encontradas {
		if e.Error != "" {
			fmt.Printf("%-28s error: %v\n", e.Cuenta, e.Error)
			continue
		}
		if e.Estado == "" {
			continue
		}
		fmt.Printf("%-28s %10s %10s  %s\n", e.Cuenta, dinero(e.Gastado), dinero(e.Libre), e.Estado)
	}
	if sinUso == 0 {
		fmt.Println("Ninguna cuenta esta sin uso ni con el credito intacto.")
	}
}

// cuentasLimite gestiona el limite de gasto por cuenta, guardado en la
// tabla [limites] del archivo de cuentas:
//
//	cuentas limite <cuenta> <monto>   limite propio para una cuenta
//	cuentas limite --todas <monto>    el mismo limite para todas
//	                                (los limites propios pasan a
//	                                valer ese monto)
//	cuentas limite                    lista los limites actuales
//	                                con su origen (global o
//	                                especifico)
//
// El limite es un tope de gasto: lo usable de una cuenta es
// max(0, limite - gastado). El limite por defecto es $29. Sin
// argumentos solo lista; nunca toca los tokens.
func cuentasLimite(args []string) {
	fs := flag.NewFlagSet("cuentas limite", flag.ExitOnError)
	config := fs.String("config", "", "ruta del archivo .modal.toml a modificar")
	todas := fs.Bool("todas", false, "poner el mismo limite para todas las cuentas (los limites propios pasan a valer ese monto)")
	enJSON := fs.Bool("json", false, "salida en JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go cuentas limite <cuenta> <monto> [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go cuentas limite --todas <monto> [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "     modal-cuentas-go cuentas limite [--config RUTA] [--json]")
		fmt.Fprintln(os.Stderr, "Limite de gasto por cuenta (tope: usable = limite - gastado, nunca negativo). Por defecto $29.")
	}
	_ = fs.Parse(reordenarFlags(fs, args))

	lista, _, ruta, err := perfiles(*config)
	if err != nil {
		salirError(err)
	}

	// Sin argumentos: listar los limites actuales.
	if fs.NArg() == 0 && !*todas {
		limites, err := cuentas.LeerLimites(ruta)
		if err != nil {
			salirError(err)
		}
		if *enJSON {
			salida := limitesListaJSON{PorDefecto: limites.PorDefecto, Limites: []limiteJSON{}}
			for _, p := range lista {
				salida.Limites = append(salida.Limites, limiteJSON{Cuenta: p.Nombre, Limite: limites.Para(p.Nombre), Origen: limites.Origen(p.Nombre)})
			}
			imprimirJSON(salida)
			return
		}
		fmt.Printf("Limites de gasto en %s (por defecto %s):\n", ruta, dinero(limites.PorDefecto))
		fmt.Printf("%-28s %10s %s\n", "CUENTA", "LIMITE", "ORIGEN")
		for _, p := range lista {
			fmt.Printf("%-28s %10s %s\n", p.Nombre, dinero(limites.Para(p.Nombre)), limites.Origen(p.Nombre))
		}
		return
	}

	var monto float64
	if *todas {
		if fs.NArg() != 1 {
			fs.Usage()
			os.Exit(2)
		}
		monto = parseMonto(fs.Arg(0))
		if err := cuentas.EstablecerLimiteTodas(ruta, monto); err != nil {
			salirError(err)
		}
		if *enJSON {
			imprimirJSON(limiteFijadoJSON{Todas: true, Limite: monto, Cuentas: len(lista), Archivo: ruta})
			return
		}
		fmt.Printf("Limite de %s para todas las cuentas (%d) en %s.\n", dinero(monto), len(lista), ruta)
		return
	}

	if fs.NArg() != 2 {
		fs.Usage()
		os.Exit(2)
	}
	nombre := fs.Arg(0)
	if _, err := cuentas.Buscar(lista, nombre); err != nil {
		salirError(err)
	}
	monto = parseMonto(fs.Arg(1))
	if err := cuentas.EstablecerLimite(ruta, nombre, monto); err != nil {
		salirError(err)
	}
	if *enJSON {
		imprimirJSON(limiteFijadoJSON{Cuenta: nombre, Limite: monto, Archivo: ruta})
		return
	}
	fmt.Printf("Limite de %s para la cuenta %q en %s.\n", dinero(monto), nombre, ruta)
}
