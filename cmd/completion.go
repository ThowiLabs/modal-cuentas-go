// Completado de shell: genera el script de completado para bash, zsh,
// fish o PowerShell a partir del árbol de comandos del CLI (estático
// en v0.6.0: comandos y flags, sin nombres de cuenta).
//
// El árbol es la única fuente: hay que actualizarlo cuando cambien los
// comandos o sus flags. La salida va a stdout (para redirigirla a un
// archivo); las instrucciones de instalación van a stderr.
package cmd

import (
	"fmt"
	"os"
	"strings"
)

// comandoCompletado es un nodo del árbol de comandos.
type comandoCompletado struct {
	nombre string
	hijos  []comandoCompletado
	flags  []string
}

// arbolCompletado es el árbol de comandos del CLI.
func arbolCompletado() []comandoCompletado {
	return []comandoCompletado{
		{nombre: "cuentas", flags: []string{"--config", "--json"}, hijos: []comandoCompletado{
			{nombre: "listar", flags: []string{"--config", "--json"}},
			{nombre: "agregar", flags: []string{"--token-id", "--token-secret", "--config", "--navegador", "--nombre", "--expira", "--sin-verificar", "--activo", "--forzar", "--json"}},
			{nombre: "activa", flags: []string{"--config", "--json"}},
			{nombre: "usar", flags: []string{"--config", "--json"}},
			{nombre: "modo", flags: []string{"--config", "--json"}},
			{nombre: "sin-uso", flags: []string{"--config", "--presupuesto", "--json"}},
			{nombre: "limite", flags: []string{"--config", "--todas", "--json"}},
			{nombre: "eliminar", flags: []string{"--config", "--si", "--json"}},
			{nombre: "renombrar", flags: []string{"--config", "--json"}},
			{nombre: "verificar", flags: []string{"--cuenta", "--config", "--json"}},
			{nombre: "terminal", flags: []string{"--cuenta", "--config", "--carpeta", "--json"}},
			{nombre: "sincronizar", flags: []string{"--origen", "--json"}},
		}},
		{nombre: "credito", flags: []string{"--cuenta", "--auto", "--config", "--presupuesto", "--json", "--total", "--alarma-cuenta", "--alarma-total", "--guardar"}, hijos: []comandoCompletado{
			{nombre: "historial", flags: []string{"--cuenta", "--auto", "--config", "--dias", "--local", "--json"}},
			{nombre: "guardar", flags: []string{"--cuenta", "--auto", "--config", "--presupuesto", "--json"}},
		}},
		{nombre: "precios", flags: []string{"--actualizar", "--json"}},
		{nombre: "horas", flags: []string{"--cuenta", "--config", "--json"}},
		{nombre: "apps", flags: []string{"--cuenta", "--auto", "--config", "--json"}, hijos: []comandoCompletado{
			{nombre: "listar", flags: []string{"--cuenta", "--auto", "--config", "--activas", "--con-tareas", "--estado", "--resumen", "--con-url", "--json"}},
			{nombre: "buscar", flags: []string{"--cuenta", "--auto", "--config", "--activas", "--con-tareas", "--estado", "--con-url", "--json"}},
			{nombre: "detener", flags: []string{"--cuenta", "--auto", "--config", "--todas", "--si", "--json"}},
			{nombre: "eliminar", flags: []string{"--cuenta", "--auto", "--config", "--todas", "--si", "--json"}},
			{nombre: "iniciar", flags: []string{"--cuenta", "--auto", "--config", "--si", "--json"}},
			{nombre: "metricas", flags: []string{"--cuenta", "--auto", "--config", "--horas", "--json"}},
			{nombre: "registros", flags: []string{"--cuenta", "--auto", "--config", "--funcion", "--limite", "--horas", "--seguir", "--json"}},
			{nombre: "url", flags: []string{"--cuenta", "--auto", "--config", "--copiar", "--abrir", "--json"}},
			{nombre: "abrir", flags: []string{"--cuenta", "--auto", "--config", "--json"}},
			{nombre: "guardia", flags: []string{"--config", "--json"}, hijos: []comandoCompletado{
				{nombre: "crear", flags: []string{"--app", "--libre-minimo", "--cuenta", "--intervalo", "--hook", "--espera", "--espera-maxima", "--hook-timeout", "--abortar-si-hook-falla", "--salida", "--json"}},
				{nombre: "start", flags: []string{"--config", "--config-cuentas", "--cuenta", "--primer-plano", "--json"}},
				{nombre: "estado", flags: []string{"--config", "--json"}},
				{nombre: "detener", flags: []string{"--config", "--json"}},
			}},
		}},
		{nombre: "proyectos", flags: []string{"--config", "--json"}, hijos: []comandoCompletado{
			{nombre: "desplegar", flags: []string{"--cuenta", "--cuentas", "--auto", "--config", "--gpu", "--horas", "--sin-verificacion-credito", "--seco", "--solo-uno", "--sin-guardian", "--sin-esperar", "--espera-segundos", "--json"}},
			{nombre: "estimar", flags: []string{"--cuenta", "--auto", "--config", "--gpu", "--horas", "--presupuesto", "--json"}},
			{nombre: "listar", flags: []string{"--escanear", "--profundidad", "--json"}},
			{nombre: "volumenes", flags: []string{"--cuenta", "--auto", "--config", "--con-tamano", "--json"}},
		}},
		{nombre: "secretos", flags: []string{"--cuenta", "--auto", "--config", "--json"}, hijos: []comandoCompletado{
			{nombre: "crear", flags: []string{"--desde-env", "--sobrescribir", "--cuenta", "--auto", "--config", "--json"}},
			{nombre: "listar", flags: []string{"--cuenta", "--auto", "--config", "--json"}},
			{nombre: "actualizar", flags: []string{"--desde-env", "--borrar", "--cuenta", "--auto", "--config", "--json"}},
			{nombre: "eliminar", flags: []string{"--cuenta", "--auto", "--config", "--si", "--json"}},
		}},
		{nombre: "proxy", flags: []string{"--cuenta", "--auto", "--config", "--json"}, hijos: []comandoCompletado{
			{nombre: "crear", flags: []string{"--cuenta", "--auto", "--config", "--json"}},
			{nombre: "listar", flags: []string{"--cuenta", "--auto", "--config", "--json"}},
			{nombre: "eliminar", flags: []string{"--cuenta", "--auto", "--config", "--si", "--json"}},
		}},
		{nombre: "reporte", flags: []string{"--config", "--formato", "--salida", "--presupuesto", "--con-url"}},
		{nombre: "doctor", flags: []string{"--config", "--json"}},
		{nombre: "completion", flags: []string{}},
	}
}

// nombres devuelve los nombres de los nodos, separados por espacios.
func nombres(nodos []comandoCompletado) string {
	partes := make([]string, 0, len(nodos))
	for _, n := range nodos {
		partes = append(partes, n.nombre)
	}
	return strings.Join(partes, " ")
}

// buscarNodo devuelve el nodo con ese nombre, o nil.
func buscarNodo(nodos []comandoCompletado, nombre string) *comandoCompletado {
	for i := range nodos {
		if nodos[i].nombre == nombre {
			return &nodos[i]
		}
	}
	return nil
}

// completarBash genera el script de bash.
func completarBash() string {
	var b strings.Builder
	b.WriteString("# Completado de bash para modal-cuentas-go (generado por el propio CLI).\n")
	b.WriteString("_modal_cuentas_go() {\n")
	b.WriteString("    local cur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
	b.WriteString("    local sub1=\"${COMP_WORDS[1]}\"\n")
	b.WriteString("    local sub2=\"${COMP_WORDS[2]}\"\n")
	b.WriteString("    local sub3=\"${COMP_WORDS[3]}\"\n")
	b.WriteString("    local opts=\"\"\n")
	b.WriteString("    if [[ \"$cur\" == -* ]]; then\n")
	b.WriteString("        case \"$sub1\" in\n")
	arbol := arbolCompletado()
	for _, top := range arbol {
		fmt.Fprintf(&b, "            %s)\n", top.nombre)
		if len(top.hijos) == 0 {
			fmt.Fprintf(&b, "                opts=\"%s -h --help\" ;;\n", strings.Join(top.flags, " "))
			continue
		}
		b.WriteString("                case \"$sub2\" in\n")
		for _, hijo := range top.hijos {
			if len(hijo.hijos) == 0 {
				fmt.Fprintf(&b, "                    %s) opts=\"%s\" ;;\n", hijo.nombre, strings.Join(hijo.flags, " "))
				continue
			}
			fmt.Fprintf(&b, "                    %s)\n", hijo.nombre)
			b.WriteString("                        case \"$sub3\" in\n")
			for _, nieto := range hijo.hijos {
				fmt.Fprintf(&b, "                            %s) opts=\"%s\" ;;\n", nieto.nombre, strings.Join(nieto.flags, " "))
			}
			fmt.Fprintf(&b, "                            *) opts=\"%s\" ;;\n", nombres(hijo.hijos))
			b.WriteString("                        esac ;;\n")
		}
		fmt.Fprintf(&b, "                    *) opts=\"%s\" ;;\n", nombres(top.hijos))
		b.WriteString("                esac ;;\n")
	}
	b.WriteString("            *) opts=\"-h --help -v --version\" ;;\n")
	b.WriteString("        esac\n")
	b.WriteString("    else\n")
	b.WriteString("        case \"$COMP_CWORD\" in\n")
	fmt.Fprintf(&b, "            1) opts=\"%s\" ;;\n", nombres(arbol))
	b.WriteString("            2) case \"$sub1\" in\n")
	for _, top := range arbol {
		if len(top.hijos) == 0 {
			continue
		}
		fmt.Fprintf(&b, "                   %s) opts=\"%s\" ;;\n", top.nombre, nombres(top.hijos))
	}
	b.WriteString("               esac ;;\n")
	b.WriteString("            3) case \"$sub1\" in\n")
	b.WriteString("                   apps) case \"$sub2\" in\n")
	if apps := buscarNodo(arbol, "apps"); apps != nil {
		if guardia := buscarNodo(apps.hijos, "guardia"); guardia != nil {
			fmt.Fprintf(&b, "                             guardia) opts=\"%s\" ;;\n", nombres(guardia.hijos))
		}
	}
	b.WriteString("                         esac ;;\n")
	b.WriteString("               esac ;;\n")
	b.WriteString("        esac\n")
	b.WriteString("    fi\n")
	b.WriteString("    COMPREPLY=($(compgen -W \"$opts\" -- \"$cur\"))\n")
	b.WriteString("    return 0\n")
	b.WriteString("}\n")
	b.WriteString("complete -F _modal_cuentas_go modal-cuentas-go\n")
	return b.String()
}

// completarZsh genera el script de zsh.
func completarZsh() string {
	var b strings.Builder
	b.WriteString("#compdef modal-cuentas-go\n")
	b.WriteString("# Completado de zsh para modal-cuentas-go (generado por el propio CLI).\n")
	b.WriteString("_modal_cuentas_go() {\n")
	b.WriteString("    local -a top sub flags\n")
	arbol := arbolCompletado()
	fmt.Fprintf(&b, "    top=(%s)\n", nombres(arbol))
	b.WriteString("    if (( CURRENT == 2 )); then\n")
	b.WriteString("        _describe 'comando' top\n")
	b.WriteString("        return\n")
	b.WriteString("    fi\n")
	b.WriteString("    case \"$words[2]\" in\n")
	for _, top := range arbol {
		if len(top.hijos) == 0 {
			continue
		}
		fmt.Fprintf(&b, "        %s)\n", top.nombre)
		b.WriteString("            if (( CURRENT == 3 )); then\n")
		fmt.Fprintf(&b, "                sub=(%s)\n", nombres(top.hijos))
		b.WriteString("                _describe 'subcomando' sub\n")
		b.WriteString("                return\n")
		b.WriteString("            fi\n")
		b.WriteString("            case \"$words[3]\" in\n")
		for _, hijo := range top.hijos {
			fmt.Fprintf(&b, "                %s) _arguments '%s' ;;\n", hijo.nombre, zshFlags(hijo.flags))
		}
		b.WriteString("            esac ;;\n")
	}
	b.WriteString("    esac\n")
	b.WriteString("}\n")
	b.WriteString("_modal_cuentas_go \"$@\"\n")
	return b.String()
}

// zshFlags convierte ["--json", "--cuenta"] en '*--json[json] *--cuenta[cuenta]'.
func zshFlags(flags []string) string {
	partes := make([]string, 0, len(flags))
	for _, f := range flags {
		partes = append(partes, "'*"+f+"["+strings.TrimLeft(f, "-")+"]'")
	}
	return strings.Join(partes, " ")
}

// completarFish genera el script de fish.
func completarFish() string {
	var b strings.Builder
	b.WriteString("# Completado de fish para modal-cuentas-go (generado por el propio CLI).\n")
	arbol := arbolCompletado()
	fmt.Fprintf(&b, "complete -c modal-cuentas-go -f -n '__fish_use_subcommand' -a '%s'\n", nombres(arbol))
	for _, top := range arbol {
		if len(top.hijos) == 0 {
			for _, f := range top.flags {
				fmt.Fprintf(&b, "complete -c modal-cuentas-go -n '__fish_seen_subcommand_from %s' -l %s\n", top.nombre, strings.TrimLeft(f, "-"))
			}
			continue
		}
		fmt.Fprintf(&b, "complete -c modal-cuentas-go -f -n '__fish_seen_subcommand_from %s' -a '%s'\n", top.nombre, nombres(top.hijos))
		for _, hijo := range top.hijos {
			cond := fmt.Sprintf("__fish_seen_subcommand_from %s; and __fish_seen_subcommand_from %s", top.nombre, hijo.nombre)
			for _, f := range hijo.flags {
				fmt.Fprintf(&b, "complete -c modal-cuentas-go -n '%s' -l %s\n", cond, strings.TrimLeft(f, "-"))
			}
			for _, nieto := range hijo.hijos {
				fmt.Fprintf(&b, "complete -c modal-cuentas-go -f -n '%s' -a '%s'\n", cond, nieto.nombre)
				condNieto := cond + "; and __fish_seen_subcommand_from " + nieto.nombre
				for _, f := range nieto.flags {
					fmt.Fprintf(&b, "complete -c modal-cuentas-go -n '%s' -l %s\n", condNieto, strings.TrimLeft(f, "-"))
				}
			}
		}
	}
	return b.String()
}

// completarPowershell genera el script de PowerShell.
func completarPowershell() string {
	var b strings.Builder
	b.WriteString("# Completado de PowerShell para modal-cuentas-go (generado por el propio CLI).\n")
	b.WriteString("Register-ArgumentCompleter -CommandName 'modal-cuentas-go' -ScriptBlock {\n")
	b.WriteString("    param($wordToComplete, $commandAst, $cursorPosition)\n")
	b.WriteString("    $words = @($commandAst.CommandElements | ForEach-Object { $_.Extent.Text })\n")
	b.WriteString("    $nivel = $words.Count\n")
	arbol := arbolCompletado()
	fmt.Fprintf(&b, "    $top = @('%s')\n", strings.Join(strings.Split(nombres(arbol), " "), "', '"))
	b.WriteString("    $candidatos = @()\n")
	b.WriteString("    if ($wordToComplete -like '-*') {\n")
	b.WriteString("        $flags = @('-h', '--help', '-v', '--version')\n")
	b.WriteString("        if ($nivel -ge 3) {\n")
	b.WriteString("            switch ($words[1]) {\n")
	for _, top := range arbol {
		if len(top.hijos) == 0 {
			continue
		}
		fmt.Fprintf(&b, "                '%s' {\n", top.nombre)
		b.WriteString("                    switch ($words[2]) {\n")
		for _, hijo := range top.hijos {
			fmt.Fprintf(&b, "                        '%s' { $flags = @('%s') }\n", hijo.nombre, strings.Join(hijo.flags, "', '"))
		}
		b.WriteString("                        default { $flags = @() }\n")
		b.WriteString("                    }\n")
		b.WriteString("                }\n")
	}
	b.WriteString("            }\n")
	b.WriteString("        }\n")
	b.WriteString("        $candidatos = $flags\n")
	b.WriteString("    } elseif ($nivel -eq 2) {\n")
	b.WriteString("        $candidatos = $top\n")
	b.WriteString("    } elseif ($nivel -eq 3) {\n")
	b.WriteString("        switch ($words[1]) {\n")
	for _, top := range arbol {
		if len(top.hijos) == 0 {
			continue
		}
		fmt.Fprintf(&b, "            '%s' { $candidatos = @('%s') }\n", top.nombre, strings.Join(strings.Split(nombres(top.hijos), " "), "', '"))
	}
	b.WriteString("        }\n")
	b.WriteString("    }\n")
	b.WriteString("    $candidatos | Where-Object { $_ -like \"$wordToComplete*\" } | ForEach-Object {\n")
	b.WriteString("        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)\n")
	b.WriteString("    }\n")
	b.WriteString("}\n")
	return b.String()
}

// instruccionesInstalacion dice como instalar el script generado.
func instruccionesInstalacion(shell string) string {
	switch shell {
	case "bash":
		return "Instalación (bash): guarda la salida en ~/.bash_completion.d/modal-cuentas-go y recarga la terminal, o añade `source <(modal-cuentas-go completion bash)` a ~/.bashrc."
	case "zsh":
		return "Instalación (zsh): guarda la salida como ~/.zsh/completions/_modal-cuentas-go (con ese directorio en $fpath) y recarga la terminal."
	case "fish":
		return "Instalación (fish): guarda la salida en ~/.config/fish/completions/modal-cuentas-go.fish y recarga la terminal."
	case "powershell":
		return "Instalación (PowerShell): guarda la salida en un archivo .ps1 y añádelo a $PROFILE con `. <ruta>\\modal-cuentas-go.ps1`."
	default:
		return ""
	}
}

// Completion ejecuta el comando completion: genera el script de
// completado para el shell pedido. La salida (stdout) es el script;
// las instrucciones van a stderr.
func Completion(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go completion <bash|zsh|fish|powershell>")
		os.Exit(2)
	}
	shell := args[0]
	var script string
	switch shell {
	case "bash":
		script = completarBash()
	case "zsh":
		script = completarZsh()
	case "fish":
		script = completarFish()
	case "powershell":
		script = completarPowershell()
	default:
		fmt.Fprintln(os.Stderr, "uso: modal-cuentas-go completion <bash|zsh|fish|powershell>")
		os.Exit(2)
	}
	fmt.Print(script)
	fmt.Fprintln(os.Stderr, instruccionesInstalacion(shell))
}
