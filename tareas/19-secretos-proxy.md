# Tarea 19: secretos desde .env y tokens proxy

La app modal-gpu-workspace necesita dos pasos que el CLI de Go no
tenia: crear un Modal Secret importando un `.env`
(`modal secret create gpu-workspace --from-dotenv .env` en el CLI de
Python) y crear un Proxy Token para el endpoint MCP. Orden del
usuario (2026-12-20): "implementa todo lo que hace falta".

Superficie nueva, en dos commits verificados:

1. Secretos:
   - Libreria: `CrearSecreto`, `ListarSecretos`, `EliminarSecreto`,
     `ActualizarSecreto`, `LeerDotenv`.
   - CLI: `secretos crear <nombre> [--desde-env RUTA] [CLAVE=VALOR...]`,
     `secretos listar`, `secretos actualizar <nombre>`,
     `secretos eliminar <nombre>` (sin `--si` no toca nada).
   - Crear sin `--sobrescribir` falla si el secreto ya existe.
2. Tokens proxy (webhook tokens sin alcance):
   - Libreria: `CrearTokenProxy`, `ListarTokensProxy`,
     `EliminarTokenProxy`.
   - CLI: `proxy crear [nombre]`, `proxy listar`,
     `proxy eliminar <id|nombre>` (sin `--si` no toca nada).
   - El secreto del token se muestra una sola vez, al crearlo.

Cada commit actualiza ayuda, completion, README, skill, docs de
libreria y CHANGELOG en el mismo trabajo. Verificacion en vivo con
una cuenta real: crear/listar/eliminar secreto de prueba desde un
.env temporal y token proxy de prueba, borrados al final.
