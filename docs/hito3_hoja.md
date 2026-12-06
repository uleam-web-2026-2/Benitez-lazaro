# Hito 3 · Hoja del hito — AyudaComún

Pareja: Robinson Benitez · Alexander Lazaro — Aplicaciones Web II, paralelo A

## 1 · Direcciones y acceso

| Qué | Dirección |
|-----|-----------|
| API | https://comunitario-api.onrender.com |
| Pagos (microservicio) | https://comunitario-pagos.onrender.com |
| Cliente | https://comunitario-web.onrender.com |
| Servidor MCP | https://comunitario-api.onrender.com/mcp |
| Contrato publicado | https://comunitario-web.onrender.com/api.html |
| Registro | https://comunitario-web.onrender.com/#/registro |
| Aviso de privacidad | https://comunitario-web.onrender.com/privacidad.html |

`GET /salud` responde 200 en la API (https://comunitario-api.onrender.com/salud) y en pagos (https://comunitario-pagos.onrender.com/salud). El servidor MCP vive en la misma API, bajo `/mcp`.

Usuarios de ejemplo (contraseñas inventadas para la demostración, nunca reales):

| Usuario | Rol | Contraseña de ejemplo |
|---------|-----|-----------------------|
| `jose` | miembro | `jose-2026` |
| `carla` | miembro (segundo usuario del rol que solo ve lo suyo) | `carla-2026` |
| `luis` | moderador | `luis-2026` |

Petición que cambia el estado de un registro: `PATCH /comentarios/{id}/estado` con el cuerpo `{"estado":"aprobado"}`; la puede hacer el rol moderador (`luis`).

Ruta que un rol no puede usar (para el 403): la misma petición, `PATCH /comentarios/{id}/estado`, con el token de `jose` (miembro) responde 403. Para el 401: `GET /comentarios` sin token.

Palabras de la lista de «Datos creíbles» que son legítimas en nuestro negocio: «prueba», únicamente en el título «Pago de prueba» del formulario de pago. Ese título lo exige la guía de pagos (la pasarela es simulada y avisa que no se cobra dinero real). No aparece en ningún otro lugar a la vista.

## 2 · El cliente

Plataforma: aplicación web (HTML, CSS y JavaScript sin framework), una sola página con rutas por `#/...`, en la carpeta `cliente/` y publicada en Render como sitio estático. Se abre en https://comunitario-web.onrender.com. Cómo se usa y dónde está publicado: `cliente/LEEME.md`.

Mientras tengan sesión, todas las pantallas reciben los avisos en vivo por WebSocket (`/ws`).

| Pantalla (ruta) | Rol | Rutas de la API que llama | Mensaje de carga | Mensaje de «no hay datos» | Mensaje de error |
|-----------------|-----|---------------------------|------------------|---------------------------|------------------|
| `#/` Inicio | todos | ninguna (muestra el cupón si llegó con `?ref=`) | no aplica | no aplica | no aplica |
| `#/registro` | sin sesión | `POST /registro` | Un momento… | no aplica | No pudimos conectar con el servidor. Revisa tu conexión e inténtalo de nuevo. |
| `#/entrar` | sin sesión | `POST /login` | Un momento… | no aplica | No pudimos conectar con el servidor. Revisa tu conexión e inténtalo de nuevo. |
| `#/comunidad` | miembro, moderador | `GET /comentarios` | Cargando comentarios… | Todavía no hay comentarios publicados. Vuelve en un rato. | No pudimos cargar los comentarios. Revisa tu conexión e inténtalo de nuevo. |
| `#/mis` | miembro, moderador | `GET /comentarios` | Cargando comentarios… | Aún no has escrito comentarios. Escribe el primero. | No pudimos cargar los comentarios. Revisa tu conexión e inténtalo de nuevo. |
| `#/nuevo` | miembro, moderador | `POST /comentarios`, `POST /comentarios/sugerir` | El asistente está leyendo tu comentario… | no aplica | No pudimos conectar con el servidor. Revisa tu conexión. |
| `#/pago/{id}` | miembro, moderador | `GET /comentarios/{id}`, `GET /comentarios/{id}/pago`, `POST /comentarios/{id}/pago` | Un momento… | no aplica | No pudimos conectar con el servidor. Revisa tu conexión e inténtalo de nuevo. |
| `#/moderacion` | moderador | `GET /comentarios`, `GET /usuarios`, `PATCH /comentarios/{id}/estado`, `DELETE /comentarios/{id}` | Cargando comentarios… | No hay comentarios por revisar. Todo está al día. | No pudimos cargar los comentarios. Revisa tu conexión e inténtalo de nuevo. |
| `#/reportes` | moderador | `POST /graphql` | Cargando reportes… | Todavía no hay comentarios para reportar. Cuando la comunidad participe, verás aquí los números. | No pudimos cargar los reportes. Revisa tu conexión e inténtalo de nuevo. |

Mientras un pago está en curso, la pantalla de pago dice: «Pago pendiente. Estamos procesando tu pago; te avisaremos en cuanto termine.»

## 3 · Matriz ruta × rol

Rutas que usan las pantallas. `/salud` y `/mcp` quedan fuera de la matriz porque no son pantallas: `/salud` es el chequeo de vida y `/mcp` es la puerta para asistentes de IA (sus permisos están en la parte 7).

| Ruta | Sin sesión | Miembro | Moderador |
|------|------------|---------|-----------|
| `POST /login` | Sí | Sí | Sí |
| `POST /registro` | Sí | Sí | Sí |
| `GET /comentarios` | No (401) | Sí | Sí |
| `POST /comentarios` | No (401) | Sí | Sí |
| `POST /comentarios/sugerir` | No (401) | Sí | Sí |
| `GET /comentarios/{id}` | No (401) | Sí | Sí |
| `PATCH /comentarios/{id}/estado` | No (401) | No (403) | Sí |
| `DELETE /comentarios/{id}` | No (401) | No (403) | Sí |
| `POST /comentarios/{id}/pago` | No (401) | Sí | Sí |
| `GET /comentarios/{id}/pago` | No (401) | Sí | Sí |
| `GET /usuarios` | No (401) | Sí | Sí |
| `POST /graphql` | No (401) | No (403) | Sí |
| `GET /ws` (WebSocket) | No (se rechaza) | Sí | Sí |

## 4 · Los mensajes de pagos

La cola es la tabla `cola.mensajes` (esquema `cola`, en la base de la API). La API y pagos la leen con `FOR UPDATE SKIP LOCKED`. La API nunca llama a pagos por HTTP.

| Mensaje (tema) | Lo publica | Lo consume | Campos |
|----------------|------------|------------|--------|
| `cobro_pedido` | la API | pagos | `comentario_id`, `clave`, `monto`, `cupon`, `tarjeta` |
| `cobro_resuelto` | pagos | la API | `comentario_id`, `clave`, `estado` (aprobado o rechazado), `monto_cobrado`, `motivo` |

Clave de idempotencia: `clave`. En pagos es la llave primaria de la tabla `cobros` (`pagos/db/esquema.sql`); en la API es un índice único de `solicitudes_pago.clave`.

Prueba que envía el mismo pago dos veces y comprueba un solo cobro: `TestMismoPagoDosVecesSeCobraUnaVez` (`pagos/internal/cobros/cobros_test.go`).

## 5 · Los avisos del WebSocket

Dirección: `wss://comunitario-api.onrender.com/ws?token=<token>`. Sin un token válido el servidor responde 401 y no abre la conexión. Cada aviso es un JSON con `tipo`, `id` (el comentario) y `estado`.

| `tipo` | Cuándo sale | Quién lo recibe |
|--------|-------------|-----------------|
| `estado_cambiado` | un moderador cambia el estado de un comentario (por la API o por MCP) | solo el dueño del comentario |
| `pago` | pagos responde al cobro de un comentario | solo el dueño del comentario |
| `comentario_nuevo` | alguien publica un comentario | los moderadores conectados |

Otro miembro, conectado a la vez, no recibe los avisos de comentarios ajenos.

## 6 · Los reportes de GraphQL

Dirección: `POST https://comunitario-api.onrender.com/graphql` con `Authorization: Bearer <token>`. Solo lo puede pedir el rol moderador: sin token responde 401 y con un miembro, 403. Esquema: `docs/esquema.graphql`.

Consulta 1, resumen por estado (rol moderador):

```
{ resumenPorEstado { estado total } }
```

Consulta 2, las personas con más comentarios (rol moderador):

```
{ topAutores(limite: 5) { nombre comentarios destacados recientes(limite: 1) { texto estado } } }
```

Consulta 3, los pagos por medio de pago: tarjeta, efectivo o deuna (rol moderador):

```
{ pagosPorMedio { medio total aprobados } }
```

Límite: profundidad máxima de 6 niveles, `LimiteProfundidad = 6` en `internal/reportes/graphql.go`. Nuestro esquema permite pasarlo, y esta consulta lo supera y se rechaza con 400:

```
{ topAutores { recientes { autor { recientes { autor { recientes { autor { nombre } } } } } } } }
```

## 7 · La IA y el servidor MCP

**Función con IA.** Sugerir el tema de un comentario y una redacción más clara para el borrador. Ruta: `POST /comentarios/sugerir`, con el cuerpo:

```
{"texto":"no se como pagar mi factura con la tarjeta ayuda"}
```

La llamada sale del servidor, con las claves en variables de entorno; el cliente nunca habla con el proveedor.

| Dato | Valor |
|------|-------|
| Proveedores | Google Gemini y Groq (adaptadores en `internal/proveedores`, detrás de la interfaz `Modelo`) |
| Variable que los cambia | `PROVEEDOR_IA` (`gemini` o `groq`) |
| Límite de uso | 10 llamadas por persona y por hora (`LIMITE_IA_POR_HORA`); la siguiente responde 429 |
| Si el proveedor falla o tarda | 503 con un mensaje para la persona; tiempo máximo `TIEMPO_IA_SEGUNDOS` (6 en producción, menos de 15 s) |

**Herramientas del servidor MCP** (`https://comunitario-api.onrender.com/mcp`, con `Authorization: Bearer <token>` o `?token=<token>`):

| Herramienta | Qué hace | Cambia algo | Argumentos de ejemplo | Rol que no la puede usar |
|-------------|----------|-------------|-----------------------|--------------------------|
| `mis_comentarios` | lista los comentarios de la persona | no | `{}` (opcional: `{"estado":"aprobado"}`) | ninguno |
| `ver_comentario` | muestra un comentario | no | `{"id":1}` | ninguno |
| `escribir_comentario` | publica un comentario a nombre de la persona; queda pendiente | sí | `{"texto":"Busco quien me ayude con mi factura","categoria_id":2}` | ninguno |
| `cambiar_estado` | aprueba o destaca un comentario | sí | `{"id":9,"estado":"aprobado"}` | miembro (responde error 403) |

Las herramientas llaman a la capa del negocio, no a la base: tienen los mismos permisos que la API.

## 8 · El embudo

Fecha de la publicación: 5 de diciembre de 2026, en Facebook (captura: `docs/hito3/red_social/publicacion.png`). El enlace lleva `?ref=facebook`. Analítica de un tercero: Umami Cloud (puesta en `cliente/index.html`).

Corte: 5 de diciembre de 2026, 13:48. Las tres fuentes, una al lado de la otra:

| Paso del embudo | Nuestra tabla (`eventos`) | Analítica (Umami) | Red social (Facebook) |
|-----------------|---------------------------|-------------------|-----------------------|
| Llegaron por el enlace | 0 (consulta sobre eventos con origen facebook) | 4 visitantes con referente Facebook (1 fue nuestro) | 2 reproducciones y 1 interacción (4 y 5 de dic); no muestra los clics en el enlace |
| Se registraron | 0 cuentas con `origen = 'facebook'` | no aplica | no aplica |
| Completaron la operación con el cupón | 0 | no aplica | no aplica |

Capturas: `docs/hito3/red_social/umami_referentes.png`, `docs/hito3/red_social/publicacion.png`. Detalle y consulta usada: `docs/hito3/red_social/llegada.md`.

## 9 · El cambio anunciado

Pull request: https://github.com/uleam-web-2026-2/Benitez-lazaro/pull/3 (rama `cambio-del-cliente`, abierta, sin fusionar).

El pedido: pagar con DeUna y en efectivo. Primero se hicieron los criterios 8 y 9. La predicción (`docs/hito3/prediccion.md`, commit `678a7b9`) es el primer commit de la rama y se subió sola, antes de cualquier código. El final de esa parte está marcado con `docs/hito3/listos-8-9.md` (commit `002aebb`). Después se hizo DeUna (criterios 1 a 7).

Cómo leímos el pedido en nuestro producto: «registro» es el comentario, «pagado» es el estado destacado, el rol del negocio es el moderador y «cancelar» es borrar el comentario (el producto no tiene un estado cancelado).

| Archivo | Predicho | Tocado de verdad |
|---------|----------|------------------|
| internal/modelos/pago.go | sí | sí |
| internal/comentarios/servicio/pago.go | sí | sí |
| internal/comentarios/servicio/efectivo.go (nuevo) | sí | sí |
| internal/comentarios/servicio/servicio.go | sí | sí |
| internal/comentarios/repositorio/pagos.go | sí | sí |
| internal/comentarios/handler/efectivo.go (nuevo) | sí | sí |
| internal/api/router.go | sí | sí |
| internal/comentarios/servicio/efectivo_test.go (nuevo) | sí | sí |

Los 8 archivos predichos se tocaron y los 8 tocados estaban predichos (sin contar `docs/`, `go.sum` ni la predicción). Hasta el commit de `listos-8-9.md`: 502 líneas agregadas y 16 borradas. Toda la PR al corte del commit `7752d98`: 19 archivos, 1036 líneas agregadas y 18 borradas. No se tocó nada de `pagos/` y ninguna prueba que ya existía se modificó ni se borró.

Pruebas del cambio: `TestCriterio8…` y `TestCriterio9…` (efectivo y cancelar), `TestCriterio2…`, `TestCriterio4…` y `TestCriterio5…` (DeUna) y `TestCriterio7…` (reporte por medio). Pasan en la integración continua de la PR. Los criterios «en vivo» se probaron en la copia local con `docker compose`: `docs/hito3/capturas/deuna_local.txt`.

## 10 · Recuadro de cumplimiento

☑ Todo publicado con HTTPS · ☑ Contrato sin «(plan)» · ☑ Cliente completo de los dos roles · ☐ Cinco pruebas con sus cambios (no se hicieron: ver `docs/hito3/pruebas/resultados.md`) · ☑ Embudo medido con analítica de un tercero · ☑ Pagos aparte, con su cola · ☑ Pendiente con pagos caído y cobro una sola vez · ☑ WebSocket con sesión · ☑ Reportes por GraphQL con límite · ☑ 401, 403, CORS y 429 · ☑ IA desde el servidor, con dos proveedores · ☑ Servidor MCP con los permisos del usuario · ☑ Pull request del cambio con su predicción (PR #3, abierta, sin fusionar) · ☑ Integración continua en verde
