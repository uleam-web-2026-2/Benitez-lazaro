# Cliente de AyudaComún

Aplicación web (HTML, CSS y JavaScript) para la comunidad que pregunta y recibe ayuda. Habla con la API en Go del proyecto.

## Dónde está publicado
- Cliente: https://comunitario-web.onrender.com
- API: https://comunitario-api.onrender.com
- Pagos: https://comunitario-pagos.onrender.com

Los servicios gratuitos de Render se duermen tras un rato sin uso: la primera carga puede tardar cerca de un minuto.

## Cómo se usa
1. Abrir la dirección del cliente.
2. Crear una cuenta (nombre, correo, usuario y clave de al menos 8 caracteres) o entrar con una existente.
3. Escribir un comentario en «Escribir». El botón «Sugerir tema con IA» propone un tema y una versión más clara.
4. Ver el estado en «Mis comentarios». Cuando un moderador lo aprueba, llega un aviso sin recargar.
5. En un comentario aprobado, «Pagar para destacar» lleva al pago simulado (nunca se cobra dinero real).
6. El rol de moderación ve además «Moderación» y «Reportes».

Si se llega con un enlace que lleva `?ref=...`, se guarda el origen y se muestra un cupón de bienvenida.

## Archivos
- `index.html`: página de entrada, etiquetas Open Graph y analítica.
- `privacidad.html`: aviso de privacidad.
- `app.js`: pantallas y llamadas a la API.
- `reportes.js`: pantalla de reportes (consultas GraphQL).
- `config.js`: configuración del cliente (por ejemplo, el cupón de bienvenida y la dirección de la API).
- `estilos.css` e `img/`: estilos e imágenes.

## Cómo probarlo en local
Servir esta carpeta con cualquier servidor de archivos estáticos (por ejemplo, `npx serve cliente`) y apuntar `config.js` a la API que corresponda.