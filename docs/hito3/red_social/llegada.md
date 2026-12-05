# Llegada desde la red social · Hito 3

## Qué hicimos
Publicamos AyudaComún en Facebook el 5 de diciembre de 2026. El enlace de la publicación lleva `?ref=facebook`. Al abrirlo, el cliente guarda ese origen y lo envía al crear la cuenta, donde queda en la columna `usuarios.origen`. Captura de la publicación: `publicacion.png`.

## Qué medimos (corte: 5 de diciembre de 2026, 13:48)
| Dato | Valor | Dónde se ve |
|---|---|---|
| Visitantes con referente `facebook.com` | 3 | Umami, Sources, Referrers |
| Visitantes con referente `l.facebook.com` | 1 | Umami, Sources, Referrers |
| Total con referente Facebook | 4 | `umami_referentes.png` |
| De ellos, clic propio (nuestro) | 1 | nuestro registro |
| Visitas probablemente externas | 3 | 4 menos 1 |
| Cuentas creadas con `origen = 'facebook'` | 0 | consulta en Neon (abajo) |

Consulta usada en Neon:

```sql
select id, nombre, origen, acepta_contacto, creado from usuarios where origen = 'facebook';
```
Resultado a esa hora: ninguna fila.

## Lo que dicen los datos
La publicación sí trajo visitas desde Facebook, pero hasta ahora **ninguna terminó en una cuenta**. No lo corregimos creando cuentas nuestras con `?ref=facebook`: eso falsearía el dato. Las cuentas y visitas de nuestras pruebas no se cuentan como llegada de la red social.

## Qué haremos
Volver a medir con la misma consulta y el mismo panel de Umami antes de la demo, y actualizar esta tabla con la fecha y hora del nuevo corte. Si alguien se registra desde Facebook y marca «¿Podemos escribirte para una pregunta corta sobre tu experiencia?», se le puede escribir de verdad; lo que responda se anota tal cual en `docs/hito3/pruebas/resultados.md`.
## Nota sobre la limpieza de datos
Al borrar nuestras cuentas de prueba (4, 5 y 6) quedaron sus filas en `eventos`. Dos de ellas tenían origen `facebook` y fechas del 3 de diciembre, anteriores a la publicación. El 5 de diciembre, a las 16:15, las borramos (`delete from eventos where usuario_id not in (select id from usuarios)`) para no contar datos de prueba como llegadas reales. Por eso nuestra tabla muestra 0 llegadas desde Facebook.
