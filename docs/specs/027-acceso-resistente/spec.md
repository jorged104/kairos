# Spec 027 — Acceso resistente a abusos

**Estado:** En revisión (2026-12-29). Escrita para corregir los bloqueos del análisis previo a producción, a petición del usuario.

## Contexto y objetivo
El análisis previo a producción encontró tres problemas:
- El límite de 5 intentos de login (spec 003, RF-9) no contaba los intentos simultáneos, y cada uno reservaba 64 MB: sin tener cuenta se podía agotar la memoria del servidor.
- El registro abierto no tenía límite ni comprobaba el correo, y quien se registrara primero con el correo del administrador inicial se quedaba con la instalación.
- El proxy rechazaba los archivos de más de 1 MB, aunque Kairos admite 10 MB (spec 005, RF-16).

## Requisitos funcionales

### Intentos de login
- RF-1: EL SISTEMA contará los intentos de login en curso para el límite de la spec 003 (RF-9): 5 fallos por email o por IP bloquean también a los que llegaron a la vez.
- RF-2: MIENTRAS haya tantos intentos en curso como fallos quedan antes del bloqueo, EL SISTEMA hará esperar a los siguientes, sin rechazarlos por ello.
- RF-3: EL SISTEMA calculará como máximo 2 hashes de contraseña a la vez, vengan de donde vengan; los demás esperan su turno.
- RF-4: SI el enlace para poner una contraseña no es válido, ENTONCES EL SISTEMA lo rechazará sin calcular el hash.

### Registro abierto
- RF-5: SI desde una misma IP llegan más de 10 registros en una hora, ENTONCES EL SISTEMA rechazará los siguientes durante una hora.
- RF-6: DONDE el correo esté configurado, CUANDO alguien se registre, EL SISTEMA no pedirá contraseña ni abrirá sesión: creará la cuenta sin contraseña y enviará a esa dirección un enlace para crearla, con las reglas de las invitaciones (spec 019).
- RF-7: DONDE el correo esté configurado, SI se registra un email cuya cuenta sigue sin contraseña y con la invitación pendiente o caducada, ENTONCES EL SISTEMA enviará un enlace nuevo, como máximo 3 por hora, en lugar de responder con conflicto.
- RF-8: DONDE el correo no esté configurado, EL SISTEMA mantendrá el registro con contraseña de la spec 003, con el límite de RF-5.

### Administrador inicial
- RF-9: DONDE el correo no esté configurado, SI alguien se registra con el email del administrador inicial, ENTONCES EL SISTEMA rechazará el registro, salvo que la dirección pública de Kairos sea `localhost` o una dirección de bucle local.
- RF-10: EL SISTEMA ofrecerá en el servidor la orden `admin-link`, que crea la cuenta del administrador inicial si no existe y muestra un enlace de un solo uso, válido 1 hora, para poner su contraseña.
- RF-11: El rol de administrador se sigue asignando al entrar, según la spec 003 (RF-55 y RF-56).

### Archivos
- RF-12: EL SISTEMA aceptará a través del proxy archivos de hasta 10 MB (spec 005, RF-16).

## Qué cambia de otras specs
- **003, RF-54:** el alta por registro ya no da el rol de administrador fuera de `localhost` (RF-9).
- **003, RF-11, y 019 («Registro abierto» y «Fuera de alcance»):** con correo configurado, el registro comprueba la dirección (RF-6).

## Casos límite
- **Oficina con una sola IP:** entrar a la vez no bloquea a nadie; solo cuentan los fallos.
- **Instalaciones que ya tienen administrador:** no cambia nada.
- **El correo falla al registrarse:** la persona puede repetir el registro (RF-7) o un administrador le reenvía la invitación.

## Fuera de alcance
- Cerrar sesiones al cambiar la contraseña.
- Contadores compartidos entre varias instancias de la API.
- CAPTCHA.
