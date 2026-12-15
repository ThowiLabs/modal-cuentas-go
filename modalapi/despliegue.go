// Despliegue remoto en un Sandbox de Modal (sin el CLI de Python).
//
// El SDK de Go no cubre el despliegue de funciones y definirlas
// seguira siendo exclusivo de Python (README del SDK oficial:
// "defining Modal Functions will likely remain exclusive to Python").
// Desplegar una app Python arbitraria exige ejecutar su codigo para
// construir la definicion, y eso solo lo hace el propio `modal deploy`.
//
// La via sin dependencias locales es correr ese `modal deploy` real
// DENTRO de un Sandbox de Modal con el SDK de Go: se crea un sandbox
// con una imagen Python, se instala el paquete `modal` con pip, se
// suben los archivos del proyecto y se ejecuta `modal deploy` ahi.
// Es el mismo despliegue que en local, asi que decoradores, imagenes,
// mounts, schedules y webhooks se comportan igual.
//
// Coste: el sandbox factura tiempo de ejecucion a la cuenta (el pip
// install y el despliegue). El token viaja como variable de entorno
// del sandbox, que pertenece a la misma cuenta; es el mismo mecanismo
// que usa `modal shell` en el cliente de Python.
package modalapi

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	modal "github.com/modal-labs/modal-client/go"
)

// imagenSandbox es la imagen base del sandbox de despliegue.
const imagenSandbox = "python:3.13-slim"

// appSandbox es la app de Modal donde viven los sandboxes de despliegue.
const appSandbox = "modal-cuentas-go-deploy"

// dirRemota es la carpeta del proyecto dentro del sandbox.
const dirRemota = "/root/proyecto"

// ArchivosProyecto lista los archivos del proyecto a subir al
// sandbox (rutas relativas a dir, ordenadas). Se saltan .git,
// __pycache__, .venv, node_modules y *.pyc. No ejecuta nada.
func ArchivosProyecto(dir string) ([]string, error) {
	var archivos []string
	err := filepath.WalkDir(dir, func(ruta string, entrada os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entrada.IsDir() {
			switch entrada.Name() {
			case ".git", "__pycache__", ".venv", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(entrada.Name(), ".pyc") {
			return nil
		}
		rel, err := filepath.Rel(dir, ruta)
		if err != nil {
			return nil
		}
		archivos = append(archivos, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(archivos)
	return archivos, nil
}

// ejecutar corre un comando en el sandbox, volcando su stdout y
// stderr a salida en vivo, y devuelve su codigo de salida.
func ejecutar(ctx context.Context, sandbox *modal.Sandbox, comando []string, salida io.Writer) (int, error) {
	proc, err := sandbox.Exec(ctx, comando, &modal.SandboxExecParams{
		Stdout:  modal.Pipe,
		Stderr:  modal.Pipe,
		Workdir: dirRemota,
	})
	if err != nil {
		return 0, fmt.Errorf("no se pudo ejecutar %v en el sandbox: %w", comando, err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(salida, proc.Stdout)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(salida, proc.Stderr)
	}()
	codigo, err := proc.Wait(ctx, nil)
	wg.Wait()
	if err != nil {
		return codigo, fmt.Errorf("esperando %v en el sandbox: %w", comando, err)
	}
	return codigo, nil
}

// DesplegarRemoto despliega el proyecto en un Sandbox de Modal con el
// SDK de Go, sin el CLI de Python en esta maquina. archivo es el .py
// de la app (resuelto antes); se sube su carpeta entera al sandbox.
// La salida del despliegue va a `salida` en vivo. Devuelve un error
// si el sandbox, la subida o el `modal deploy` fallan.
func (c *Cliente) DesplegarRemoto(ctx context.Context, archivo string, salida io.Writer) error {
	ctx, cancelar := context.WithTimeout(ctx, 60*time.Minute)
	defer cancelar()

	dir := filepath.Dir(archivo)
	base := filepath.Base(archivo)
	archivos, err := ArchivosProyecto(dir)
	if err != nil {
		return fmt.Errorf("no se pudo listar el proyecto %q: %w", dir, err)
	}
	if len(archivos) == 0 {
		return fmt.Errorf("el proyecto %q no tiene archivos que subir", dir)
	}

	app, err := c.SDK.Apps.FromName(ctx, appSandbox, &modal.AppFromNameParams{
		Environment:     c.Entorno,
		CreateIfMissing: true,
	})
	if err != nil {
		return fmt.Errorf("no se pudo abrir la app %q para el sandbox: %w", appSandbox, err)
	}
	imagen := c.SDK.Images.FromRegistry(imagenSandbox, nil)
	sandbox, err := c.SDK.Sandboxes.Create(ctx, app, imagen, &modal.SandboxCreateParams{
		Timeout: time.Hour,
		Env: map[string]string{
			"MODAL_TOKEN_ID":     c.Perfil.TokenID,
			"MODAL_TOKEN_SECRET": c.Perfil.TokenSecret,
			"MODAL_ENVIRONMENT":  c.Entorno,
		},
	})
	if err != nil {
		return fmt.Errorf("no se pudo crear el sandbox de despliegue: %w", err)
	}
	defer func() {
		ctxFin, cancelarFin := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelarFin()
		_, _ = sandbox.Terminate(ctxFin, nil)
	}()

	for _, rel := range archivos {
		remoto := dirRemota + "/" + filepath.ToSlash(rel)
		var err error
		// La subida puede fallar si el sandbox aun no tiene listo
		// su router de comandos justo tras crearse (el SDK traduce
		// ese fallo a "Sandbox is unavailable"): reintentar 3 veces.
		for intento := 0; intento < 3; intento++ {
			err = sandbox.Filesystem.CopyFromLocal(ctx, filepath.Join(dir, rel), remoto, nil)
			if err == nil {
				break
			}
			if intento < 2 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(5 * time.Second):
				}
			}
		}
		if err != nil {
			return fmt.Errorf("no se pudo subir %s al sandbox: %w", rel, err)
		}
	}

	if codigo, err := ejecutar(ctx, sandbox, []string{"pip", "install", "--quiet", "modal"}, salida); err != nil {
		return err
	} else if codigo != 0 {
		return fmt.Errorf("pip install modal fallo en el sandbox (codigo %d)", codigo)
	}

	codigo, err := ejecutar(ctx, sandbox, []string{"modal", "deploy", base}, salida)
	if err != nil {
		return err
	}
	if codigo != 0 {
		return fmt.Errorf("modal deploy fallo en el sandbox (codigo %d)", codigo)
	}
	return nil
}
