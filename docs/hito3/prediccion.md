# Predicción · criterios 8 y 9

Escrita el domingo 6 de diciembre de 2026, después de las 08:00 y antes de escribir código.

## Cómo leemos el pedido

- «Registro» es el comentario; «pagado» es el estado `destacado`; el «rol del negocio» es el moderador.
- «Cancelar» es borrar el comentario (borrado lógico), porque el producto no tiene un estado «cancelado».
- El cobro en efectivo vive en la API principal. El microservicio `pagos/` no se toca.

## Archivos que creemos tocar

| Archivo | Por qué |
|---|---|
| internal/modelos/pago.go | Estados nuevos (vencido, anulado), el medio de pago (tarjeta o efectivo) y la hora en que vence cada pago. |
| internal/comentarios/servicio/pago.go | `PagarCon` recibe también el repositorio nuevo, y `Pagar` deja de contar como «en curso» un pago pendiente ya vencido. |
| internal/comentarios/servicio/efectivo.go (nuevo) | Pagar en efectivo con vencimiento de 2 horas, y confirmarlo solo el moderador, sin comprobante. |
| internal/comentarios/servicio/servicio.go | El servicio guarda el repositorio nuevo, y borrar un comentario anula su pago pendiente. |
| internal/comentarios/repositorio/pagos.go | Consultas nuevas: vencer los pagos pasados de hora y anular los pendientes de un comentario. |
| internal/comentarios/handler/efectivo.go (nuevo) | Rutas del pago en efectivo y de su confirmación, con los códigos 403 y 409. |
| internal/api/router.go | Registrar las rutas nuevas; la de confirmar, solo para moderador. |
| internal/comentarios/servicio/efectivo_test.go (nuevo) | TestCriterio8 y TestCriterio9, con el reloj adelantado para no esperar 2 horas. |

También cambia docs/openapi.yaml (el contrato), que no cuenta en la comparación.

## Lo que no vamos a tocar

- `pagos/` completo.
- Ningún `_test.go` que ya exista.
- `main.go`: el vencimiento se calcula al usar el pago, sin proceso en segundo plano.
- Las interfaces `Repositorio` y `RepositorioPagos`: si cambian, se rompen las pruebas existentes.
