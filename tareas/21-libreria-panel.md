# Tarea 21: todo integrable como libreria (panel con DB)

Peticion (2026-12-20): revisar que todas las opciones sean 100%
integrables como libreria, incluyendo login y almacenamiento de
keys/tokens en texto plano en una DB desde un panel Go.

Auditoria: ya eran libreria credito, apps, despliegue, secretos,
proxy, volumenes, metricas, registros, precios/horas, escaneo de
proyectos y el flujo de token de bajo nivel. Atado al CLI o a
archivos quedaba:

- Resolver de cuenta y modo auto (cmd/resolver.go) -> cuentas.
- Evaluacion de alarmas -> cuentas (pura).
- Credito/verificacion/tareas de varias cuentas en paralelo,
  verificar un token suelto, esperar URL tras desplegar -> modalapi.
- Login con una llamada (dial + flujo + cierre) -> modalapi.
- Guardia en internal/ (no importable) -> paquete publico guardia.
- Doctor e informe como datos -> modalapi (el CLI los usa).
- Perfil con tags JSON y constructor validado para guardar en DB.

Docs de libreria con ejemplo de panel + DB en texto plano. Sin
cambios de comportamiento del CLI.
