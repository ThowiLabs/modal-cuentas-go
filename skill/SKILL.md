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

Do not use it for training or inference jobs themselves, or for work that belongs to a desktop GUI.

## How it runs

- Run the binary with a command and its flags. The binary is static and portable: it needs no install and keeps its config next to itself.
- Always point it at the accounts file explicitly with `--config PATH`, so it reads the right accounts no matter where it runs from.
- Accounts and their tokens are read at runtime only. They are never written to the repo, logs, or reports.
- Default spending limit per account: $29 (usable = max(0, limit − spent)). Credit resets on the 1st of each month (UTC); unused credit does not roll over.

## Commands

```sh
modal-cuentas-go cuentas listar [--json]
modal-cuentas-go cuentas limite <cuenta> <monto> [--json]
modal-cuentas-go cuentas limite --todas <monto> [--json]
modal-cuentas-go cuentas activa <nombre> [--json]
modal-cuentas-go cuentas sin-uso [--json]
modal-cuentas-go credito [--total] [--json] [--alarma-cuenta N] [--alarma-total N]
modal-cuentas-go credito historial [--dias N] [--local] [--json]
modal-cuentas-go credito guardar [--json]
modal-cuentas-go precios [--actualizar] [--json]
modal-cuentas-go horas <gpu> [--cuenta NOMBRE] [--json]
modal-cuentas-go apps listar [--con-url] [--cuenta NOMBRE] [--json]
modal-cuentas-go apps buscar <texto> [--json]
modal-cuentas-go apps detener <app> --cuenta <nombre> --si [--json]
modal-cuentas-go apps iniciar <app> --cuenta <nombre> --si [--json]
modal-cuentas-go apps metricas <app> --cuenta <nombre> [--json]
modal-cuentas-go apps registros <app> --cuenta <nombre> [--json]
modal-cuentas-go apps url <app> --cuenta <nombre> [--copiar|--abrir] [--json]
modal-cuentas-go apps guardia crear --app <app> --libre-minimo 0.50 [--cuenta NOMBRE] [--hook RUTA] [--espera 30] [--espera-maxima 60]
modal-cuentas-go apps guardia start --config RUTA [--primer-plano]
modal-cuentas-go apps guardia estado --config RUTA
modal-cuentas-go apps guardia detener --config RUTA
modal-cuentas-go proyectos listar [--json]
modal-cuentas-go proyectos desplegar <ruta> --cuenta <nombre> [--cuentas a,b] [--seco] [--horas N] [--sin-verificacion-credito] [--json]
modal-cuentas-go proyectos estimar --gpu <gpu> --horas <n> [--json]
modal-cuentas-go proyectos volumenes [--con-tamano] [--json]
modal-cuentas-go reporte [--formato json|csv] [--salida RUTA]
```

## Rules

- **Read first, act second.** `credito`, `apps listar`, `apps buscar`, `precios`, and `horas` are read-only and safe to run any time.
- **Never stop, start, or deploy without the user's explicit order for that action.** Without `--si`, stop/start commands resolve the app and touch nothing.
- **Alarms:** `--alarma-cuenta N` warns when any account's usable credit falls below N; `--alarma-total N` warns when the total usable credit falls below N. The same limits can live in an `[alarmas]` section of the config file.
- **History:** `credito guardar` saves the current totals next to the binary; `credito historial --local` reads the saved history instead of the API.
- **App URL:** `apps url --copiar` copies the URL to the clipboard; `apps url --abrir` opens it in the browser.
- **Deploy flags:** `--seco` only prints the deploy plan and deploys nothing; `--horas N` estimates the cost for N hours before deploying; `--sin-verificacion-credito` skips the credit check (only when the user explicitly asks for it).
- **Starting an app is a rollover** (the Modal CLI has no `start`): it redeploys the same version. **Deleting is a permanent stop**; full removal only happens in the Modal web dashboard.
- **Deploy in a Modal Sandbox** (defining functions is Python-only in the Modal SDK, so there is no native Go deploy): `proyectos desplegar` runs the real `modal deploy` inside a Modal Sandbox with the Go SDK — no Python CLI on this machine. The sandbox bills runtime to the account.
- **Prices are not a live API and are not listed here.** Fetch the current GPU prices from Modal's official pricing page whenever they are needed, using whatever browsing or search tool is available, and state the source and date. Credit is always live from the Modal API and never cached.
- **JSON output:** every command accepts `--json`. With it, stdout is valid JSON only (errors go to stderr); exit 0 on success, 1 on error, 2 on bad usage. Use it whenever a script consumes the output.
- **Guard:** `apps guardia crear` writes a JSON config (app, optional account, free-credit threshold, check interval, optional pre-shutdown hook, grace wait and hard-stop wait). `apps guardia start --config RUTA` runs it in the background (or in the foreground with `--primer-plano` for debugging); `estado` reports whether it is running, the app it watches, the last free credit read and whether it already fired; `detener` stops the guard without touching the app. When free credit falls to the threshold the guard runs the hook (context in `MODAL_CUENTAS_APP_ID`, `MODAL_CUENTAS_APP_URL`, `MODAL_CUENTAS_CUENTA`, `MODAL_CUENTAS_CREDITO_LIBRE`, `MODAL_CUENTAS_UMBRAL`), waits the grace seconds, then force-stops the app through the Modal API if it is still up. The guard never restarts the app. If credit is already below the threshold at start, it warns and exits without stopping anything; if the app is already stopped, it warns and exits; a failed credit read never stops the app. **The guard does not survive restarts** — if the machine reboots, relaunch it with `apps guardia start`; whoever installs it handles persistence with their own service or scheduler. Never create scheduled tasks or services for the guard.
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
