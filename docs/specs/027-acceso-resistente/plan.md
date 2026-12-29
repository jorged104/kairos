# Plan 027 — Acceso resistente a abusos

- **Límite (RF-1, RF-2, RF-5):** `auth.RateLimiter` reserva el intento antes de comprobar la contraseña (`Begin`) y lo cierra después. El registro usa otra instancia con sus propios valores.
- **Hashes (RF-3):** un semáforo de 2 dentro de `auth.Hasher`, por el que pasan todos los usos: unos 128 MB de trabajo con los valores por defecto.
- **Registro (RF-6 a RF-8):** se reutilizan los enlaces `invite` de la spec 019; sin migración. `/api/auth/config` añade `registration_by_mail` y `POST /api/auth/register` responde `202` cuando hay que abrir el correo.
- **Administrador inicial (RF-9, RF-10):** código `bootstrap_email_reserved` y la orden `/api admin-link` en el mismo binario.
- **Proxy (RF-12):** `client_max_body_size 11m` en `/api/`: 10 MB más las cabeceras del formulario. La API mantiene sus límites propios.
