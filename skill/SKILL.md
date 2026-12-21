---
name: modal-cuentas-go
description: Manage multiple Modal accounts with the modal-cuentas-go CLI (static Go binary, no Python Modal CLI): live credit across accounts, list/filter apps (active, running tasks, state, per-account summary), start/stop/delete apps, deploy projects, GPU price and hours estimates, per-account spending limits and alarms, guard that stops an app when free credit runs low, Modal Secrets imported from .env, Proxy Tokens for Proxy Auth endpoints, doctor diagnostics, JSON/CSV reports, and shell completion. Load it whenever the user mentions Modal accounts, credit, apps, deploys, secrets, or proxy tokens.
---

# modal-cuentas-go CLI

Manage multiple Modal accounts from one static, portable Go binary: list accounts, check live credit across all of them, list and control apps, deploy projects, and estimate GPU hours — without the Python Modal CLI.

## When to use

Use this skill when the user asks to:
- Check Modal credit or billing across several accounts at once.
- List, start, stop, or find apps across all accounts.
- Deploy a Modal project to a specific account (or several).
- Estimate how many GPU hours a credit balance covers.
- Set a per-account spending limit or a price alert.
- Export a credit/apps report as JSON or CSV.
- Export any command's output as JSON for scripts and automation.
- Watch an app and stop it automatically when its account's free credit falls below a threshold (guard).
- Diagnose everything at once (`doctor`): config file, permissions, live tokens, credit, running containers, connectivity.
- Let the CLI pick the account itself (auto mode): the account with the least usable credit that covers the cost.
- Deploy and wait until the app's URL answers, instead of testing it by hand.
- Generate shell completion for bash, zsh, fish, or PowerShell.
- Create Modal Secrets by importing a `.env` file, and manage them across accounts.
- Create Proxy Tokens for web endpoints protected with Modal Proxy Auth.

Do not use it for training or inference jobs themselves, or for work that belongs to a desktop GUI.

## How it runs

- Run the binary with a command and its flags. The binary is static and portable: it needs no install and keeps its config next to itself.
- Always point it at the accounts file explicitly with `--config PATH`, so it reads the right accounts no matter where it runs from.
- Accounts and their tokens are read at runtime only. They are never written to the repo, logs, or reports.
- Default spending limit per account: $29 (usable = max(0, limit − spent)). Credit resets on the 1st of each month (UTC); unused credit does not roll over.

## Commands (v0.7.1)

```sh
modal-cuentas-go doctor [--config RUTA] [--json]
modal-cuentas-go completion <bash|zsh|fish|powershell>
modal-cuentas-go cuentas listar [--config RUTA] [--json]
modal-cuentas-go cuentas agregar <nombre> --token-id ID --token-secret SECRETO [--config RUTA] [--sin-verificar] [--activo] [--forzar] [--json]
modal-cuentas-go cuentas agregar --navegador [--nombre NOMBRE] [--expira 7d] [--config RUTA] [--activo] [--json]
modal-cuentas-go cuentas activa <nombre> [--config RUTA] [--json]
modal-cuentas-go cuentas usar <nombre> [--config RUTA] [--json]
modal-cuentas-go cuentas modo [auto|manual] [--config RUTA] [--json]
modal-cuentas-go cuentas eliminar <nombre> [--config RUTA] [--si] [--json]
modal-cuentas-go cuentas renombrar <viejo> <nuevo> [--config RUTA] [--json]
modal-cuentas-go cuentas verificar [--cuenta NOMBRE] [--config RUTA] [--json]
modal-cuentas-go cuentas terminal [--cuenta NOMBRE] [--config RUTA] [--carpeta RUTA] [--json]
modal-cuentas-go cuentas sincronizar [--origen RUTA] [--json]
modal-cuentas-go cuentas sin-uso [--config RUTA] [--presupuesto USD] [--json]
modal-cuentas-go cuentas limite <cuenta> <monto> [--config RUTA] [--json]
modal-cuentas-go cuentas limite --todas <monto> [--config RUTA] [--json]
modal-cuentas-go cuentas limite [--config RUTA] [--json]
modal-cuentas-go credito [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--total] [--alarma-cuenta USD] [--alarma-total USD] [--guardar] [--json]
modal-cuentas-go credito historial [--cuenta NOMBRE] [--auto] [--config RUTA] [--dias N] [--local] [--json]
modal-cuentas-go credito guardar [--cuenta NOMBRE] [--auto] [--config RUTA] [--presupuesto USD] [--json]
modal-cuentas-go precios [--actualizar] [--json]
modal-cuentas-go horas <gpu> [--cuenta NOMBRE] [--config RUTA] [--json]
modal-cuentas-go apps listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--activas] [--con-tareas] [--estado ESTADO] [--resumen] [--con-url] [--json]
modal-cuentas-go apps buscar <texto> [--cuenta NOMBRE] [--auto] [--config RUTA] [--activas] [--con-tareas] [--estado ESTADO] [--con-url] [--json]
modal-cuentas-go apps detener <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps detener --todas [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps eliminar <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps eliminar --todas [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps iniciar <id|nombre>... [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go apps metricas <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--horas N] [--json]
modal-cuentas-go apps registros <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--funcion NOMBRE] [--limite N] [--horas N] [--seguir] [--json]
modal-cuentas-go apps url <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--copiar] [--abrir] [--json]
modal-cuentas-go apps abrir <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
modal-cuentas-go apps guardia crear --app <nombre-o-id> --libre-minimo 0.50 [--cuenta NOMBRE] [--intervalo 60] [--hook RUTA] [--espera 30] [--espera-maxima 60] [--hook-timeout 120] [--abortar-si-hook-falla] [--salida RUTA] [--json]
modal-cuentas-go apps guardia start --config RUTA [--config-cuentas RUTA] [--cuenta NOMBRE] [--primer-plano] [--json]
modal-cuentas-go apps guardia estado --config RUTA [--json]
modal-cuentas-go apps guardia detener --config RUTA [--json]
modal-cuentas-go proyectos desplegar <archivo.py|carpeta> [--cuenta NOMBRE | --cuentas A,B | --auto] [--config RUTA] [--gpu GPU] [--horas N] [--sin-verificacion-credito] [--seco] [--solo-uno] [--sin-guardian] [--sin-esperar] [--espera-segundos N] [--json]
modal-cuentas-go proyectos estimar <archivo.py|carpeta> [--cuenta NOMBRE] [--auto] [--config RUTA] [--gpu GPU] [--horas N] [--presupuesto USD] [--json]
modal-cuentas-go proyectos listar [--json]
modal-cuentas-go proyectos listar --escanear <carpeta> [--profundidad N] [--json]
modal-cuentas-go proyectos volumenes [--cuenta NOMBRE] [--auto] [--config RUTA] [--con-tamano] [--json]
modal-cuentas-go secretos crear <nombre> [--desde-env RUTA] [--sobrescribir] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json] [CLAVE=VALOR...]
modal-cuentas-go secretos listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
modal-cuentas-go secretos actualizar <nombre> [--desde-env RUTA] [--borrar CLAVE] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json] [CLAVE=VALOR...]
modal-cuentas-go secretos eliminar <nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go proxy crear [nombre] [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
modal-cuentas-go proxy listar [--cuenta NOMBRE] [--auto] [--config RUTA] [--json]
modal-cuentas-go proxy eliminar <id|nombre> [--cuenta NOMBRE] [--auto] [--config RUTA] [--si] [--json]
modal-cuentas-go reporte [--config RUTA] [--formato json|csv] [--salida RUTA] [--presupuesto USD] [--con-url]
```

## Rules

- **Read first, act second.** `credito`, `apps listar`, `apps buscar`, `precios`, and `horas` are read-only and safe to run any time. To check whether anything is running anywhere: `apps listar --con-tareas` (containers running right now) or `apps listar --activas` (deployed/detached, even with 0 tasks); `apps listar --resumen` gives per-account counts (total, activas, con_tareas, detenidas). `--estado <estado>` filters by exact state; filters combine with AND and also work on `apps buscar`.
- **Never stop, start, or deploy without the user's explicit order for that action.** Without `--si`, stop/start commands resolve the app and touch nothing.
- **Adding accounts:** `cuentas agregar <nombre> --token-id ... --token-secret ...` verifies the new token against the API before saving (`--sin-verificar` skips that; `--forzar` overwrites an existing account, `--activo` makes it the active one). `cuentas agregar --navegador` runs the browser token flow instead (the authorization page identifies as the official Modal CLI); `--nombre` and `--expira 7d` control the created token. `cuentas limite` with no arguments lists the current per-account limits; `cuentas sin-uso` lists accounts with (almost) no spend, honoring `--presupuesto`.
- **Alarms:** `--alarma-cuenta N` warns when any account's usable credit falls below N; `--alarma-total N` warns when the total usable credit falls below N. The same limits can live in an `[alarmas]` section of the config file.
- **History:** `credito guardar` saves the current totals next to the binary; `credito historial --local` reads the saved history instead of the API.
- **App URL:** `apps url --copiar` copies the URL to the clipboard; `apps url --abrir` opens it in the browser.
- **Deploy flags:** `--seco` only prints the deploy plan and deploys nothing; `--horas N` estimates the cost for N hours before deploying; `--sin-verificacion-credito` skips the credit check (only when the user explicitly asks for it). `--gpu` is optional: when omitted, the GPU is detected from the project file (e.g. `gpu="T4"`); it only fails when no GPU is found in the code.
- **Account resolution (v0.6.0).** `--cuenta` is optional everywhere it appears: when omitted, the CLI resolves the account in this order: (1) explicit `--cuenta`, (2) one-shot `--auto`, (3) persistent auto mode (`[modo] auto = true` in the accounts file), (4) the active account, (5) the only account if there is just one, (6) an interactive arrow-key selector if there is a terminal, (7) a clear error otherwise. **Auto mode** picks, among the accounts whose usable credit covers the estimated cost, the one with the *least* usable credit (to keep draining it); ties break by active account, then alphabetically. Configure it once with `cuentas modo auto` (persists in a `[modo]` table in the accounts file); `cuentas modo manual` turns it off, `cuentas modo` shows the current mode. `cuentas usar <nombre>` is an alias of `cuentas activa`. `--cuenta` and `--auto` together is an error. When no account can cover the cost, the error lists each account's usable credit so the agent can suggest alternatives.
- **Pre-deploy guardian (v0.6.0).** Before deploying, the CLI scans all accounts for running tasks. If any are running: with a terminal it asks `s/N` whether to stop them and continue; `--solo-uno` stops them without asking; without a terminal and without `--solo-uno` it fails with the list; `--sin-guardian` skips the check. With `--seco` it only reports. A failed `modal deploy` leaves a running sandbox task behind (pre-existing Modal behavior), which is why the next deploy can hit this guardian.
- **Wait for the URL (v0.6.0).** After a deploy, the CLI polls the app's web URL until it answers and prints `Listo, tardó Xs — URL`. Timeout is 120 s by default (`--espera-segundos N` changes it); on timeout it warns that the deploy succeeded but the URL did not answer, and still exits 0. `--sin-esperar` skips the wait. Apps with no web URL skip the wait.
- **doctor (v0.6.0).** `doctor` checks the accounts file, its permissions (warns if not 600 on Unix; it only warns, never fixes), live tokens, credit per account, running containers, and connectivity, in one run. Exit 1 if any check errors. Use it first whenever something looks wrong.
- **Bulk and live commands (v0.6.0).** `apps detener --todas` and `apps eliminar --todas` act on every app (respecting `--cuenta` when given); without `--si` they only list what they would touch. `apps registros --seguir` polls every 2 s and prints only new log lines (Ctrl+C stops). `apps abrir <app>` opens the app's web URL in the browser (shortcut for `apps url --abrir`).
- **Completion (v0.6.0).** `completion <bash|zsh|fish|powershell>` prints a static completion script generated from the command tree, plus install instructions. Account names are not completed dynamically.
- **Secrets.** `secretos crear <nombre> --desde-env .env` imports a dotenv file (python-dotenv format: comments, `export`, quotes) into a Modal Secret, like `modal secret create --from-dotenv`; `CLAVE=VALOR` pairs can be added and win over the file. Without `--sobrescribir` it fails if the secret already exists. `secretos actualizar` sets/changes keys and deletes the ones named with `--borrar` (repeatable), leaving the rest untouched. `secretos listar` covers all accounts unless `--cuenta`/`--auto` narrows it; it shows key names only, never values. `secretos eliminar` without `--si` only shows what it would delete. Create/update/delete resolve one account with the usual precedence.
- **Proxy tokens.** `proxy crear [nombre]` creates an unscoped Proxy Token (the dashboard's Settings → Proxy Tokens credential for endpoints with Proxy Auth) and prints the `Modal-Key`/`Modal-Secret` pair exactly once — the secret cannot be retrieved later, so save it immediately and never paste it in chat or logs. `proxy listar` covers all accounts unless narrowed. `proxy eliminar <id|nombre>` without `--si` only shows the token; deleting revokes it immediately for anything using it. If several tokens share a name, delete by id.
- **Starting an app is a rollover** (the Modal CLI has no `start`): it redeploys the same version. **Deleting is a permanent stop**; full removal only happens in the Modal web dashboard.
- **Deploy in a Modal Sandbox** (defining functions is Python-only in the Modal SDK, so there is no native Go deploy): `proyectos desplegar` runs the real `modal deploy` inside a Modal Sandbox with the Go SDK — no Python CLI on this machine. The sandbox bills runtime to the account.
- **Prices are not a live API and are not listed here.** Fetch the current GPU prices from Modal's official pricing page whenever they are needed, using whatever browsing or search tool is available, and state the source and date. Credit is always live from the Modal API and never cached.
- **JSON output:** every command accepts `--json`. With it, stdout is valid JSON only (errors go to stderr); exit 0 on success, 1 on error, 2 on bad usage. Use it whenever a script consumes the output.
- **Guard:** `apps guardia crear` writes a JSON config (app, optional account, free-credit threshold, check interval, optional pre-shutdown hook, grace wait and hard-stop wait). `--hook-timeout N` caps the hook (default 120 s); if the hook fails or times out the app is stopped anyway, unless `--abortar-si-hook-falla` is set (then it retries next interval). `--salida RUTA` chooses where the config JSON is written. `apps guardia start --config RUTA` runs it in the background (or in the foreground with `--primer-plano` for debugging); `estado` reports whether it is running, the app it watches, the last free credit read and whether it already fired; `detener` stops the guard without touching the app. When free credit falls to the threshold the guard runs the hook (context in `MODAL_CUENTAS_APP_ID`, `MODAL_CUENTAS_APP_URL`, `MODAL_CUENTAS_CUENTA`, `MODAL_CUENTAS_CREDITO_LIBRE`, `MODAL_CUENTAS_UMBRAL`), waits the grace seconds, then force-stops the app through the Modal API if it is still up. The guard never restarts the app. If credit is already below the threshold at start, it warns and exits without stopping anything; if the app is already stopped, it warns and exits; a failed credit read never stops the app. **The guard does not survive restarts** — if the machine reboots, relaunch it with `apps guardia start`; whoever installs it handles persistence with their own service or scheduler. Never create scheduled tasks or services for the guard.
- **Verify after every write action** with `apps listar` (expect `stopped`, 0 tasks) or the deploy URL's `/health` endpoint (expect 200).
- **Never print, copy, or store a token.** If a command fails with 401, check the config path first, then re-link the account; do not paste credentials in chat.

## Reusable base image

This skill ships with the reusable Modal base image in `base/`, so new projects can copy it in and use it as their starting point:

- `base/modal_base_image.py` — Debian slim Python 3.12 image with the storage fix, CPU/GPU presets with hourly costs, and the nginx port proxy.
- `base/link_shim.c` — the `LD_PRELOAD` shim that fixes Volume mounts: Modal Volumes are network filesystems without hard-link support, so programs that snapshot with `link()` fail with EPERM; the shim intercepts `link()`/`linkat()` and copies the file when the filesystem rejects the hard link.
- `base/ejemplo.py` — minimal example of a project built on the base image.
- `base/README.md` — the base image's own documentation, including the port rules.

How to use it as the base of a project: copy the `base/` folder next to the app and import it (`import modal_base_image as base`), then build the app's image from it. Mount the Volume at the path the app expects and let the shim handle the links; do not copy files around the mount to work around it.

- **Port rule:** expose the app through the proxy on 8080 and keep the app itself on its own port. Modal does not read the app's port; declare it in the web server definition. If the app only listens on 127.0.0.1, put the nginx proxy on 0.0.0.0 in front of it.
- **Presets:** pick the CPU/GPU preset from the base image and show its hourly cost before deploying, so the credit check in `proyectos estimar` matches the real deploy.

## Verification checklist

1. `cuentas listar` shows the expected accounts.
2. `credito --total` matches `modal billing summary --json` for at least one account.
3. After a stop/start/deploy, `apps listar` shows the new state and the URL answers `/health` with 200.
4. `cuentas listar --json` parses as JSON and lists the same accounts as the text output.
5. `apps guardia crear --app <app> --libre-minimo 0.50` writes a valid config file; `apps guardia estado --config RUTA` reports it as not running before start.
