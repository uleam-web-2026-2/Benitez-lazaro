# Despliegue (hito 3)

- API: https://comunitario-api.onrender.com (Render, plan Free, rama hito3)
- Base: Neon PostgreSQL, región AWS US East 1 (N. Virginia)
- La API se conecta con el usuario `comunitario_api` (sin SUPERUSER, CREATEROLE ni CREATEDB): ver `rol_api_neon.txt`.
- Variables en Render: DB_HOST, DB_PORT, DB_NAME, DB_SSLMODE, APP_DB_USER, APP_DB_PASSWORD, JWT_SECRET, ORIGENES_PERMITIDOS, CABECERA_IP. Ninguna está en el repositorio.

## Comprobado desde afuera (salida real)

- `GET /salud`: 200 por HTTPS.
- `GET /comentarios` sin token: 401.
- Petición previa (OPTIONS) con `Origin: https://origen-ajeno.example`: la respuesta no trae `Access-Control-Allow-Origin`.
- Siete intentos de login con contraseña mala, cada uno con un `X-Forwarded-For` distinto: `401 401 401 401 401 429 429` (ver `rafaga_render.txt`).
