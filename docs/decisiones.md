## D1 · ¿Quién pone el estado al crear?

*Opciones:* 
Que el cliente envíe el estado al crear el comentario, o que el servidor lo asigne automáticamente por seguridad.

*Qué elegimos:* 
Que el servidor imponga el estado inicial de forma automática.

*Por qué, en nuestro negocio:* 
En nuestra plataforma de soporte comunitario, un usuario no debe tener la capacidad de autoasignarse un estado de moderación avanzado (como "aprobado" o "destacado") al momento de publicar. Por control de calidad y seguridad, el servidor fuerza obligatoriamente que todo nuevo comentario nazca como "pendiente".

*Qué pasaría con la otra opción:* 
Si dejáramos que el cliente envíe el estado desde el formulario, cualquier usuario malintencionado podría crear registros marcados directamente como "destacados" o "aprobados", evadiendo por completo el filtro de la comunidad y alterando el sistema de reputación y medallas.


## Semana 8 · estructura

**Estructura que elegimos:** una carpeta por responsabilidad, y dentro de la entidad principal (Comentario) una subcarpeta por capa.

```
internal/
├── modelos/                    los 8 structs de las tablas (sin reglas, sin HTTP)
├── auth/                       token firmado, login, claves, middleware de token y de rol
├── api/router.go               aquí se ve qué ruta pide token y qué rol la puede usar
├── semilla/                    datos iniciales (negocio, usuarios, cuentas, medallas...)
├── pruebas/                    base de datos falsa en memoria para probar sin PostgreSQL
└── comentarios/                entidad principal
    ├── handler/                recibe la petición HTTP, lee el JSON y devuelve el código. NO consulta la base.
    ├── servicio/               reglas del negocio (máquina de estados, puntos, medallas). NO sabe nada de HTTP.
    └── repositorio/            única capa que habla con PostgreSQL (GORM)
```

**Por qué esta estructura:**

- `handler` no tiene `gorm` ni `DB`: solo llama al servicio. Así la función que atiende la petición no consulta la base directamente.
- `servicio/reglas.go` y `servicio/servicio.go` no importan `net/http`: la regla «de destacado no se vuelve atrás» se puede probar sin servidor.
- El servicio pide la base de datos mediante una interfaz (`Repositorio`). Por eso las pruebas usan una base falsa en memoria y corren sin PostgreSQL.
- Si mañana cambiamos de base de datos, solo se toca `comentarios/repositorio/` (y `main.go` para conectar). Los handlers, el servicio, las reglas y el router no cambian.
- La decisión de «esta ruta pide token» está en una sola línea de `internal/api/router.go` (`r.Use(auth.Autenticar(secreto))`), y la de «solo moderador» en la siguiente (`r.Use(auth.RequiereRol(...))`).

**Transición prohibida:** responde **422** y no 409 ni 400 ni 403. El JSON está bien formado (no es 400), el usuario sí tiene permiso (no es 403), pero la petición pide algo que la regla del negocio no permite. Se valida en `servicio.CambiarEstado` con `TransicionPermitida`.


## Declaración de IA · Hito 2

Usamos Claude (Anthropic) para ayudarnos con el rediseño del modelo de datos (8 tablas), el código en capas (handler, servicio y repositorio), el inicio de sesión con token, el contrato openapi.yaml, la colección de Bruno y la hoja del hito. Nosotros revisamos el código, corrimos las pruebas y las seis peticiones, y podemos explicar cada decisión.

Revisado por Alexander Lazaro: probamos las seis peticiones en Bruno, el validador y go test ./....

## Semana 10 · transacciones

### D1 · El caso
El caso es destacar un comentario (`CambiarEstado` hacia `destacado`). Escribe en cuatro lugares: cambia el estado del comentario, registra una fila en `puntos`, suma la reputación del usuario y otorga la medalla que corresponda. Si fallara a mitad de camino, quedaría un comentario destacado sin puntos, o puntos sin reputación, o reputación sin medalla: el usuario vería una reputación que no coincide con su historial.

### D2 · Opciones que consideramos
1. **`EnTransaccion(fn)` en la interfaz del repositorio.** El servicio llama `Repo.EnTransaccion(func(tx Repositorio) error {...})` y adentro usa `tx`. Cada adaptador abre su propia transacción (GORM con `db.Transaction`, sqlc con `BeginTx` y `WithTx`). Cumple las cinco restricciones: el servicio no importa gorm ni database/sql, el repositorio falso solo ejecuta `fn`, los manejadores no cambian y cada adaptador resuelve la suya.
2. **Pasar un `*gorm.DB` o un `*sql.Tx` al servicio.** Es lo más corto, pero el servicio tendría que importar gorm o database/sql (rompe la restricción 1) y no funcionaría con el otro adaptador.
3. **Un método compuesto `DestacarComentario(...)` en el repositorio** que haga las cuatro escrituras. Cumple la atomicidad, pero las reglas (cuántos puntos, qué medalla toca) quedarían escritas dentro de cada adaptador, dos veces, y no se podrían probar con el repositorio falso.

### D3 · La que elegimos y por qué
La opción 1. En nuestro proyecto las reglas de puntos y medallas (`PuntosDestacado`, `MedallaMayor`) viven en el servicio y se prueban sin base de datos. Con `EnTransaccion` esas reglas se quedan donde están y la transacción es solo un detalle del adaptador. Además, desde el hito 2 la interfaz ya tenía `EnTransaccion` para GORM, así que el servicio no cambió.

### D4 · La que descartamos y por qué
La opción 2 (pasar `tx` al servicio). El servicio tendría que importar `gorm` y, al cambiar a sqlc, habría que reescribirlo para `database/sql`. Perderíamos las pruebas con repositorio falso, que son las que hacen que `go test ./...` corra sin PostgreSQL.

### D5 · Con sqlc
Hubo que implementar `EnTransaccion` en el adaptador sqlc: `Conexion.BeginTx`, crear una copia del adaptador con `q.WithTx(tx)` y hacer `Commit` o `Rollback` según el resultado de `fn`. También hubo que reemplazar en sqlc los cinco métodos que el servicio usa dentro de la transacción (guardar comentario, registrar punto, sumar reputación, listar medallas y otorgar medalla); si no, los métodos heredados de GORM habrían corrido fuera de la transacción. Límite que anotamos: dentro de `fn` solo deben usarse métodos reescritos por el adaptador. El diseño (interfaz y servicio) no cambió; se agregaron cuatro consultas más en `db/consultas.sql`.

### D6 · Archivos
Tocamos: `internal/comentarios/repositorio/sqlc.go` (adaptador y `EnTransaccion`), `db/consultas.sql`, `db/schema.sql`, `sqlc.yaml`, `internal/comentarios/repositorio/filas/` (generado por sqlc), `internal/comentarios/repositorio/transaccion_test.go` (prueba con fallo forzado contra PostgreSQL con los dos adaptadores) y `main.go` (se elige el adaptador). Quedaron igual: `servicio.go`, `reglas.go`, el repositorio falso, los manejadores y el router.

**Qué operación de más necesitaría esto si el proyecto creciera:** el pago mensual del negocio (`estado_pago` de `Negocio`) junto con un registro de pago; hoy se verifica a mano, pero al automatizarlo habría que actualizar dos tablas a la vez.


## Semana 11 · el contenedor

### D1 · Qué entra en la imagen
La imagen final (`comunitario:latest`) solo tiene el binario `/servidor` sobre distroless: pesa 38.7 MB (11.6 MB de contenido). Todo lo demás se quedó en la etapa de compilación (`comunitario:compilacion`), que pesa 1.63 GB porque trae Go, las herramientas y las librerías. Sin `.dockerignore`, el contexto de la primera construcción fue de 2.45 MB y con él bajó a 6.78 kB: la diferencia era el `.env` y la carpeta `.git`. Sin `.dockerignore`, el `.env` no llegaría a la imagen final, porque la segunda etapa solo copia `/servidor`; pero sí llegaría a la etapa de compilación (`COPY . .` lo dejaría en `/src/.env`) y quedaría guardado en las capas de `comunitario:compilacion` y en la caché de Docker. Si alguien publica o comparte esa imagen, se lleva la clave.

### D2 · Dónde está la base, vista desde el contenedor
Con `DB_HOST=localhost` falló con `127.0.0.1:5432 ... connection refused` (`2_local.txt`): dentro del contenedor `localhost` es el propio contenedor, y ahí no hay ninguna base. Pusimos `DB_HOST=host.docker.internal` y `DB_PORT=5433`, que es la máquina donde publicamos el contenedor `pg` de PostgreSQL. Usamos un contenedor porque el PostgreSQL de Windows rechaza las conexiones que vienen de Docker. Cuando la API corra en un servidor que no es nuestra máquina, `host.docker.internal` ya no sirve: habrá que poner la dirección real de la base (o el nombre de su servicio si están en la misma red).

### D3 · Los puertos
Usamos `-p 8080:8080`. El número de la izquierda es el de la máquina (el que usa Bruno, `localhost:8080`); el de la derecha es el del contenedor, donde escucha el servidor. El de la derecha tiene que coincidir con `PORT` de `.env.docker`, porque el servidor escucha en ese puerto. Si no coincide, el puerto publicado no tiene nada escuchando y la petición se corta (`Connection reset by peer`) o no recibe respuesta.

### D4 · La hora
Con `go run` nuestras fechas salen como `2026-11-11T19:45:40.796347-05:00` y en el contenedor como `2026-11-12T01:00:46.615151Z`. Es el mismo momento (UTC-5 frente a UTC), solo escrito distinto. Cambió porque la imagen distroless no trae la base de zonas horarias: dentro del contenedor la hora local es UTC. El código y la base son los mismos. Decidimos no cambiar el código y dejar que la API devuelva UTC (`Z`), que es una forma estándar y sin ambigüedad; el cliente la convierte a su zona. También los logs del contenedor salen en UTC.

### Nota sobre el código
Para que el log del contenedor mostrara una línea por petición (paso 2.4) agregamos `r.Use(middleware.Logger)` en `internal/api/router.go`. No cambia ninguna respuesta de la API.


## Semana 11 · reto: la API y la base, juntas

### D5 · Cómo encuentra la API a la base
La API usa `DB_HOST=db` y `DB_PORT=5432`. `db` es el nombre del servicio en `compose.yaml`: Compose crea una red interna y resuelve ese nombre a la dirección del contenedor de PostgreSQL. Usamos el 5432 y no el 5433 porque el 5433 era el puerto que habíamos publicado en nuestra máquina para el contenedor `pg` suelto; entre contenedores de la misma red se usa el puerto real de PostgreSQL, que es el 5432. Con Compose no necesitamos `host.docker.internal`.

### D6 · El orden de arranque
Con la base recién creada hay dos riesgos: que la API arranque antes de que PostgreSQL acepte conexiones, y que la base esté vacía. No llegamos a ver el primer fallo en nuestras pruebas porque lo previmos desde el principio: `depends_on` solo espera a que el contenedor arranque, no a que PostgreSQL esté listo, así que agregamos un `healthcheck` con `pg_isready` y `condition: service_healthy`, y la API arranca solo cuando la base está `healthy`. El `healthcheck` usa `-h 127.0.0.1` (TCP) porque en el primer arranque PostgreSQL crea la base con un servidor temporal que solo escucha por socket, y sin `-h` la prueba daría «listo» demasiado pronto. En cuanto a la base vacía, no es problema: la API ejecuta `AutoMigrate` y la semilla al arrancar y crea las tablas y los datos. Lo comprobamos tres veces seguidas con `docker compose down -v` y `docker compose up -d --build` (los tres intentos terminaron con `db` healthy, `api` Up y `401` sin token).

### D7 · Dónde quedan los datos
La base guarda sus archivos en el volumen `datos_pg` (montado en `/var/lib/postgresql/data`). `docker compose down` elimina los contenedores y la red, pero no el volumen, y por eso los registros siguen al volver a subir: comprobamos con `psql` que el comentario 4, aprobado antes del `down`, seguía `aprobado` después. Lo que borra los datos es `docker compose down -v`, que además elimina el volumen.

### D8 · Los secretos
`compose.yaml` no tiene ninguna contraseña. Usa `${DB_PASSWORD}` y `${JWT_SECRET}`, que Compose toma del archivo `.env` de la carpeta (el mismo de `go run .`, que Git ignora). Con `${DB_PASSWORD:?...}` Compose se detiene con un mensaje si falta alguno. En el repositorio solo está `.env.example`, sin valores reales: quien clone el proyecto copia ese archivo a `.env` y completa los valores. `.env.docker` es solo para el `docker run` suelto y Compose no lo usa.

### D9 · Lo que se publica en la máquina
Solo se publica el puerto de la API, `8080:8080` (el valor de `PORT`), que es al que llama Bruno. La base no se publica: así no choca con el PostgreSQL de Windows (5432) ni con el contenedor `pg` (5433), y no queda expuesta fuera de la red de Compose. Cuando necesitemos consultarla usamos `docker compose exec db psql -U postgres -d APP-COMUNITARIA`, y así revisamos los datos tras el `down`.

## Semana 12 · la seguridad de la API

### D1 · Lo que encontramos y cerramos
La búsqueda con `git grep` dio 31 líneas. Ninguna arma SQL pegando texto del cliente: GORM usa `?` y sqlc usa `$1`, y los valores van aparte. El único texto libre del cliente que llega a una consulta es el `usuario` del login (`Where("login = ?", login)`), que va como parámetro. `?estado=` además se valida con `EstadoValido`, y `page`/`limit`/`id` se convierten a número con `strconv.Atoi`. No cambiamos código. La prueba del paso 1.4 respondió: filtro normal 200 con 2 comentarios; `?estado=' OR 1=1 --` dio 400 «estado no permitido» sin registros de más; `/comentarios/1 OR 1=1` dio 404.

### D2 · El origen que puede leer nuestras respuestas
Pusimos `http://localhost:5173`, donde va a correr el front, y no `*`: solo ese origen puede leer las respuestas desde un navegador (mínimo privilegio). CORS va arriba de todo, en `router.go`, porque la petición previa (OPTIONS) no trae token ni tiene manejador: si pasara antes por el guardia recibiría 401. Con curl desde `http://malo.example` el cambio de estado se ejecutó igual (200, comentario en `aprobado`): CORS no protege la API, solo hace que el navegador no deje leer la respuesta; curl y Bruno no lo revisan. Cuando publiquemos el front habrá que cambiar el origen por el dominio real.

### D3 · El límite del login
5 intentos por minuto por IP, con ventana deslizante: alcanza para que una persona se equivoque un par de veces y frena a quien prueba claves en masa. Solo en `POST /login` (con `r.With`) porque es la ruta pública donde se adivinan contraseñas; en las demás ya hay token, y si lo ponemos en todo, las peticiones normales de Bruno chocarían con el tope. En la ráfaga del `rafaga.txt` el primer 429 llegó en el intento 6 y `Retry-After` decía 60 segundos.

### D4 · Detrás de un proxy
`ClientIPFromRemoteAddr` toma la IP de la conexión TCP (`RemoteAddr`). Si la API queda detrás de un proxy, todas las peticiones llegarían con la IP del proxy: todos los usuarios compartirían un solo contador y el sexto intento de cualquiera bloquearía a todos. La solución no es leer `X-Forwarded-For` sin más, porque esa cabecera la puede escribir el cliente: un atacante cambiaría la IP en cada petición y se saltaría el límite. Solo se debe confiar en esa cabecera cuando la pone un proxy nuestro y conocido.

## Semana 12 · reto: mínimo privilegio en la base

### D5 · Con qué usuario se conecta la API
Se llama `comunitario_api` (`NOSUPERUSER NOCREATEDB NOCREATEROLE`, no es dueño de ninguna tabla). Permisos, solo lo que el código usa: `SELECT` en `negocios`, `cuenta`, `categoria` y `medallas` (solo se leen); `SELECT, UPDATE` en `usuarios` (se lee y se cambia la reputación); `SELECT, INSERT, UPDATE, DELETE` en `comentarios` (se crean, se cambia el estado y los moderadores los borran); `SELECT, INSERT` en `puntos` y `usuario_medallas` (solo se agregan filas); y `USAGE` en las secuencias de `public` para que `INSERT` pueda usar el contador de id. Su contraseña es `APP_DB_PASSWORD`, solo en `.env` (no se sube); en `.env.example` hay un valor de ejemplo. Al intentar `drop table comentarios`, PostgreSQL respondió `ERROR: must be owner of table comentarios` (`reto_drop.txt`). Las seis peticiones dan 401, 200, 200, 403, 200 y 422 con este usuario.

### D6 · Quién crea y cambia las tablas
El usuario dueño (`DB_USER`, `postgres` en Compose), con `go run . -migrar` (o el servicio `migrar` de Compose, que corre una vez antes que la API). Ese comando ejecuta `AutoMigrate`, la semilla y los `GRANT`, y termina. La API normal ya no migra: arranca sin `-migrar` y en Compose ni siquiera recibe `DB_USER` ni `DB_PASSWORD`. Si cambian un modelo y arrancan la API con su usuario, no se cambia ninguna tabla (no es dueño): hay que correr otra vez `-migrar` con el dueño. Una tabla nueva también necesita su `GRANT` en `base.go`; si no, la API recibe `permission denied`.

### D7 · Lo que esto no frena
Si quedara una inyección, con `comunitario_api` alguien podría leer y escribir las tablas que la API ya usa (por ejemplo leer `cuenta` o borrar comentarios), porque la inyección corre con esos permisos. Ya no podría borrar ni cambiar tablas, crear usuarios ni leer otras bases. Esto no reemplaza las consultas con parámetros: limita el daño, no evita la inyección.

## Semana 13 · los avisos en tiempo real

### D1 · Por qué WebSocket y no SSE ni sondeo
Avisamos que un comentario cambió de estado (`estado_cambiado`) o, en el reto, que hay uno nuevo: el aviso va del servidor al cliente, en un solo sentido. Con sondeo, el cliente tendría que pedir `GET /comentarios` cada cierto tiempo: si lo pide cada 30 segundos, el aviso puede tardar hasta 30 segundos, y casi todas las peticiones traerían lo mismo (además cuentan en el registro y en los límites). SSE bastaría para un solo sentido, pero `EventSource` es del navegador y tampoco deja poner `Authorization`; el hito pide WebSocket, y WebSocket tiene bibliotecas en todas las plataformas (por ejemplo una app de Android que consuma esta API). Lo que nos cuesta: una conexión abierta por persona mientras esté en la página (una goroutine y un canal en `Avisos`, en `internal/transporte/avisos.go`), un mapa compartido que hay que proteger con mutex, revisar el token y el origen nosotros porque `/ws` no pasa por el guardia, y la reconexión se tendría que hacer del lado del cliente (no la hicimos).

### D2 · Quién recibe cada aviso
La llave del mapa es el id del usuario escrito como texto: `servicio.LlaveAviso(usuarioID)`. El dueño del comentario sale de `Comentario.UsuarioID`, que `handler.Crear` llena con `auth.ClaimsDe(r).UsuarioID` (el token, no el cuerpo). Y `Avisos.Conectar` abre la conexión con la misma llave, tomada de `Claims.UsuarioID` del token. Para que coincidan, los dos lados usan la misma función, `LlaveAviso`, y no escriben la llave a mano. `Servicio.CambiarEstado` avisa después de guardar, y solo a esa llave, así que `eva` no recibe nada de `jose`. Si la conexión está lenta, el canal de la persona tiene un búfer de 8 y `Enviar` usa `select` con `default`: si está lleno, ese aviso se pierde en vez de bloquear al servicio. Con dos copias de la API, cada una tiene su propio mapa en memoria: el aviso solo llegaría a quien esté conectado a la copia que atendió el `PATCH`. Compartirlos entre copias queda para la semana 14.

### D3 · El token en la dirección
`/ws` va fuera del guardia (`r.Get("/ws", ws)` en `internal/api/router.go`) porque `auth.Autenticar` lee la cabecera `Authorization`, y el navegador no deja ponerla en un WebSocket: dentro del guardia siempre respondería 401. Por eso el token va en la dirección (`?token=…`) y `Avisos.Conectar` lo revisa con `auth.Verificar` antes de `Accept`: sin sesión, la respuesta es un 401 normal y no se abre nada. El origen sirve aunque ya haya token porque impide que una página de otro sitio abra el WebSocket desde el navegador de una persona que tiene sesión: `Accept` responde 403 si el `Origin` no es `api.OrigenFront`, el mismo que usa CORS. (curl lo ignora, como en el taller 12.) Ese token se escribía en el registro del servidor, porque `middleware.Logger` imprime la dirección completa, con `?token=…`, en la línea `GET /ws` (así quedó en `logs_avisos.txt`, donde lo borramos con `sed` antes del commit, porque un token es una credencial). Lo corregimos en el Hito 3: `internal/api/registro.go` reemplaza ese registro por uno que anota solo método, ruta, estado y duración, sin la consulta, y `internal/api/registro_test.go` falla si el token reaparece. Los registros reales de Render, ya sin token, están en `docs/hito3/capturas/registro_sin_token.txt`. Si el token vence con la conexión abierta, la conexión sigue: solo se revisa al abrirla. El token dura una hora (`Vida: time.Hour`); pasado ese tiempo no se podría abrir otra conexión con él, pero la que ya está abierta se queda hasta que se cierre.

## Semana 13 · reto: lo nuevo, al negocio

### D4 · Cómo sabe a quién avisar
El rol de cada conexión sale del token: `Avisos.Conectar` verifica el token con `auth.Verificar` y guarda `Claims.Rol` junto al canal de esa conexión (`Suscribir(quien, c.Rol)` en `internal/transporte/avisos.go`). Ese rol lo firmó el servidor al iniciar sesión (viene de `cuenta.Persona.Rol`), así que el cliente no puede cambiarlo. Qué rol administra se decide en `Avisos`, no en el servicio: `main.go` lo escribe una vez, `transporte.NuevosAvisos(..., modelos.RolModerador)`, y `EnviarAAdministradores` solo escribe en las conexiones de ese rol. El servicio (`Servicio.Crear`) solo dice «avisa a quienes administran» y no menciona ni el rol ni el WebSocket, por eso sigue sin saber de ninguno de los dos y sus pruebas siguen con un avisador falso. Si a alguien le cambian el rol con la conexión abierta, la conexión conserva el rol con que se abrió (el del token de entonces) y sigue recibiendo, o no, lo que le tocaba hasta que la cierre; el rol nuevo vale desde su siguiente inicio de sesión, que trae un token nuevo. Habría que cerrar sus conexiones cuando se cambia un rol; no lo hicimos.

## Hito 3 · pagos, tiempo real, reportes, IA y agentes

### Q1 · Una cola en PostgreSQL y no un broker
**Qué elegimos:** la API no cobra: deja el pedido en la tabla `cola.mensajes` (tema `cobro_pedido`) y el servicio de pagos lo lee cada 2 segundos con `FOR UPDATE SKIP LOCKED`. La respuesta vuelve por la misma tabla (tema `cobro_resuelto`). El pedido se escribe en la misma transacción que la fila de `solicitudes_pago` (`internal/comentarios/repositorio/pagos.go`, `PedirCobro`), así que no puede quedar un pedido sin su solicitud ni una solicitud sin su pedido. La cola vive en el esquema `cola` de la base de la API; el servicio de pagos entra con un rol propio, `pagos_cola`, que solo toca ese esquema, y guarda sus cobros en su propia base, `pagos`.

**Qué descartamos:** un broker (RabbitMQ, Redis, Kafka) y una llamada HTTP directa de la API a pagos. El broker agrega un servicio más que desplegar y pagar en Render, y escribir «guardar en la base» y «publicar en el broker» como una sola operación exige un patrón más (la bandeja de salida) que aquí ya tenemos gratis porque la cola es una tabla. La llamada directa hace que la API dependa de que pagos esté despierto: si pagos está caído, el pago falla en la cara de la persona. Con la cola, la API responde 202 y el cobro se hace cuando pagos vuelva.

**Por qué, para nuestro negocio:** el volumen es de decenas de pagos al día, no de miles por segundo, y el plan gratuito no justifica otro servicio. Lo que cuesta: el aviso puede tardar hasta 2 segundos en salir de la cola (es un sondeo), y la entrega es «al menos una vez», así que el mismo mensaje puede llegar repetido. Esa segunda consecuencia es exactamente la que resuelve Q2.

### Q2 · Cómo evitamos cobrar dos veces
**Qué elegimos:** una clave de idempotencia por pedido. La API la guarda en `solicitudes_pago.clave` (índice único) y la manda en el mensaje. El servicio de pagos la usa como llave primaria de su tabla `cobros` y registra con `INSERT … ON CONFLICT (clave) DO NOTHING RETURNING clave`: si no devuelve fila, ese cobro ya existía y no se cobra otra vez; solo se vuelve a enviar el resultado que ya estaba guardado. En la API, el servicio rechaza con 409 un segundo pago de un comentario que ya tiene uno en curso o aprobado (`ErrPagoEnCurso`).

**Qué descartamos:** confiar en que la cola entrega una sola vez, o revisar «¿ya cobré?» con un `SELECT` antes de insertar. Lo primero no es cierto con un sondeo que puede reintentar; lo segundo tiene una carrera: dos copias del servicio leen «no existe» a la vez y las dos cobran. La llave primaria la decide la base, no el código, y no tiene esa carrera.

**Por qué:** cobrar dos veces a un cliente es el peor error posible en este módulo. Lo comprobamos en dos niveles: `TestMismoPagoDosVecesSeCobraUnaVez` (`pagos/internal/cobros`) y `TestLaClaveRepetidaNoSeInsertaDosVeces` (`pagos/internal/almacen`), que corre contra un PostgreSQL de verdad en la integración continua.

### Q3 · WebSocket para los avisos del pago
**Qué elegimos:** el mismo canal WebSocket de la semana 13 (`/ws`, `internal/transporte/avisos.go`). Cuando pagos responde, el servicio cambia el comentario a destacado y avisa solo al dueño, con el mismo `LlaveAviso`. El cliente, además, consulta `GET /comentarios/{id}/pago` cada 3 segundos mientras la pantalla de pago está abierta.

**Qué descartamos:** solo sondeo, y SSE. Las razones de fondo están en la decisión D1 de la semana 13 (el aviso es del servidor hacia el cliente, `EventSource` tampoco deja poner `Authorization`, y WebSocket funciona también para una app móvil).

**Por qué:** el aviso en vivo es lo que se ve bien en una demostración, pero un aviso se puede perder (el búfer de la conexión es de 8 y, si se llena, se descarta). El sondeo de 3 segundos es la red de seguridad: si el aviso no llega, la pantalla se entera igual. Lo que cuesta: dos caminos para lo mismo y una petición extra cada 3 segundos, pero solo mientras alguien espera su pago.

### Q4 · GraphQL para los reportes y REST para lo demás
**Qué elegimos:** un único `POST /graphql` con dos consultas de solo lectura, `resumenPorEstado` y `topAutores`, para la pantalla «Reportes» del moderador. Usamos `graph-gophers/graphql-go` con el esquema escrito primero (`internal/reportes/esquema.graphql`, copiado a `docs/esquema.graphql` y comparado en una prueba para que nunca difieran). Los resolvers (`internal/reportes/graphql.go`) no consultan la base: llaman a `reportes.Servicio`, y la base queda detrás de la interfaz `Fuente` (`internal/reportes/fuente`, con GORM). El manejador (`handler.go`) revisa el token y responde 401; el rol se revisa en el servicio.

**Dónde se revisa el rol:** en `reportes.Servicio`, en la función `Quien.exigir()`, que cada método llama antes de leer un dato. No en el resolver ni en el manejador: así un resolver nuevo no puede olvidarse de la regla, porque para obtener datos tiene que pasar por el servicio. Un miembro recibe 403 y `data: null`.

**Qué descartamos:** más endpoints REST (`/reportes/estados`, `/reportes/autores`, `/reportes/autores?con=ultimos`…). Un reporte pide formas distintas según la pantalla (con o sin el último comentario de cada persona) y GraphQL deja que el cliente pida solo los campos que usa, en un viaje.

**Por qué, y lo que cuesta:** para reportes de lectura que combinan datos anidados, escoger campos ahorra endpoints. A cambio, GraphQL permite consultas que el servidor no controla tan fácilmente como una ruta REST fija, y por eso existe el límite de Q5. Todo lo que escribe (comentarios, pagos, estado) se queda en REST.

### Q5 · El límite de las consultas
**Qué elegimos:** profundidad máxima de 6 niveles, escrita en el código: `LimiteProfundidad = 6` en `internal/reportes/graphql.go`, que se pasa a `graphql.MaxDepth(...)` al armar el esquema. Una consulta más profunda se rechaza antes de ejecutarse, con 400 y el mensaje `Field "autor" has depth 7 that exceeds max depth 6` (evidencia en `docs/hito3/capturas/graphql_render.txt`, caso 6). Además, el argumento `limite` de `topAutores` y de `recientes` va de 1 a 20 (si no, 422), y el cuerpo de la petición no puede pasar de 64 KB.

**Qué descartamos:** no poner ningún límite, y un límite alto (10 niveles o más). Sin límite, una sola consulta escrita a propósito multiplica las consultas a la base hasta tumbar el servicio. Con uno alto, la pantalla de reportes seguiría funcionando, pero quedaría espacio para cadenas largas que ninguna pantalla necesita.

**Por qué 6:** el esquema es recursivo a propósito (un autor tiene comentarios recientes, y cada comentario tiene su autor), y eso permite pedir `autor { recientes { autor { recientes … } } }` sin fin, cada nivel multiplicando las consultas a la base. La pantalla de reportes usa como máximo 3 niveles, y nuestra consulta más profunda de las pruebas, 4. Elegimos 6 para tener margen sin dejar espacio a las cadenas largas.

**Lo que no frena:** el límite mide la profundidad, no el ancho. Una consulta poco profunda con muchos alias sigue pasando. Lo acotan el tamaño máximo del cuerpo, el límite de 20 filas por lista y que solo un moderador con sesión puede llegar hasta aquí.

### Q6 · Lo que cambiamos por las pruebas con usuarios
**Qué cambiamos:** nada que podamos atribuir a una prueba con personas, porque no hicimos las cinco pruebas con usuarios reales que pide el hito. No inventamos resultados ni cambios para llenar la tabla: `docs/hito3/pruebas/resultados.md` dice que no se realizaron. Lo que sí hicimos fue recorrer nosotros mismos el producto publicado, en una ventana de incógnito, el 5 de diciembre: registro con sus validaciones (correo mal escrito, clave de 7 caracteres, nombre vacío), un comentario con la sugerencia de IA, «Mis comentarios», el aviso en vivo, el pago con cupón y el aviso de privacidad. No encontramos nada que obligara a cambiar el código a raíz de ese recorrido.

**Por qué:** una prueba con nosotros mismos no sustituye a una con personas que no conocen el producto: nosotros ya sabemos dónde tocar, así que no habríamos visto lo que ellas sí. Lo anotamos como una limitación del proyecto y no como un resultado.

### Q7 · La IA detrás de una interfaz, con proveedores intercambiables
**Qué elegimos:** `POST /comentarios/sugerir` devuelve un tema y una redacción más clara para un borrador, y no guarda nada: la persona acepta o ignora, y publica con el `POST /comentarios` de siempre. El asistente (`internal/asistente`) habla con una interfaz, `Modelo`, y los proveedores son adaptadores (`internal/proveedores`: Gemini y Groq), elegidos con la variable `PROVEEDOR_IA`. Las claves viven solo en variables de entorno.

**Qué protege al servicio de la IA:** si el proveedor tarda más de `TIEMPO_IA_SEGUNDOS` (4 por defecto) o falla, la API responde 503 con un mensaje que invita a escribir a mano. Cada persona tiene un límite por hora, `LIMITE_IA_POR_HORA` (de 1 a 20, 10 por defecto), y al pasarlo recibe 429. Si el modelo devuelve algo que no se entiende, la respuesta es 422. Cada llamada deja un registro en JSON con quién, cuánto tardó y cómo terminó, nunca la clave.

**Qué descartamos:** atar el código a un solo proveedor, y dejar que la IA publique o modere por sí sola. Lo primero nos dejaría sin función si el proveedor cambia sus condiciones o su cuota gratuita; lo segundo pondría una decisión de moderación en manos de un modelo que a veces se equivoca.

**Por qué:** la IA es un asistente de redacción, no una autoridad. Lo que cuesta: la sugerencia no es instantánea, depende de un tercero, y el nombre de la carpeta `internal/proveedores` puede confundirse con «proveedores» del negocio: aquí son los proveedores de IA.

### Q8 · Qué herramientas le damos a un agente por MCP
**Qué elegimos:** un servidor MCP (SDK oficial `modelcontextprotocol/go-sdk`, transporte Streamable HTTP sin sesiones guardadas) en `/mcp`, con cuatro herramientas: `mis_comentarios`, `ver_comentario`, `escribir_comentario` y `cambiar_estado`. Cada herramienta llama a los mismos métodos del servicio que la API (`ListarPara`, `VerPara`, `CrearPor`, `CambiarEstadoPor`, con una `Quien` que sale del token), así que los permisos son idénticos: un miembro que intenta cambiar un estado recibe un resultado con `isError: true` y el mensaje `403:`. El token se acepta en `Authorization: Bearer` o, para asistentes que no dejan poner cabeceras, en `/mcp?token=`.

**Qué descartamos (lo que dejamos fuera, a propósito):** borrar comentarios, pagar, y listar a todas las personas con su correo. Borrar no se puede deshacer, y un agente que se equivoca (o al que alguien engaña con un texto dentro de un comentario) no debe poder hacerlo. Pagar mueve dinero y necesita que una persona ponga su tarjeta. El listado de usuarios expone correos que un agente no necesita para ayudar a moderar.

**Por qué:** un agente es otro cliente de la API, solo que más fácil de engañar, así que le damos lo mínimo y lo hacemos pasar por las mismas reglas. Lo que cuesta: con `?token=`, el token queda en la dirección, pero nuestro registro ya no escribe la consulta de la dirección (el mismo arreglo del `/ws`, hecho en el Hito 3), así que no queda en nuestros registros. Lo que no controlamos es lo que guarde un servidor intermedio o el programa cliente, por eso conviene un token de vida corta y no reutilizarlo en otros sitios.


## Declaración de IA · Hito 3

Usamos Claude (Anthropic) para ayudarnos con la cola de mensajes en PostgreSQL y el servicio de pagos, las pruebas de esa cola, el WebSocket de avisos, el esquema GraphQL, los adaptadores de IA (Gemini y Groq), el servidor MCP, la corrección para que el token no se escriba en los registros, el flujo de integración continua (CI) y la documentación del hito. Nosotros revisamos el código, corrimos las pruebas y el CI, probamos cada pieza ya desplegada en Render, guardamos las evidencias en `docs/hito3/` y podemos explicar cada decisión.

Además, la propia aplicación usa un servicio de IA externo (Gemini, con Groq como alternativa) para sugerir el tema de un comentario y proponer una versión más clara. A ese servicio solo se envía el texto que la persona escribe en el formulario, hay un límite de uso por hora y, si el proveedor falla, la app responde con un aviso y no se cae.