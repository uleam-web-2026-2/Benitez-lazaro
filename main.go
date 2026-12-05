package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"COMUNITARIO/internal/api"
	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/cola"
	"COMUNITARIO/internal/comentarios/handler"
	"COMUNITARIO/internal/comentarios/repositorio"
	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/herramientas"
	"COMUNITARIO/internal/modelos"
	"COMUNITARIO/internal/reportes"
	"COMUNITARIO/internal/reportes/fuente"
	"COMUNITARIO/internal/transporte"
	"github.com/go-chi/cors"

	"github.com/joho/godotenv"
)

func main() {
	// Registros en JSON (una línea por evento): así Render los guarda y se pueden buscar.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	reset := flag.Bool("reset", false, "Borra y recrea las tablas")
	migrar := flag.Bool("migrar", false, "Crea tablas, semilla y permisos con el usuario dueño, y termina")
	flag.Parse()

	// 1. Configuración fuera del código (.env). Nada de claves en el repositorio.
	godotenv.Load()
	secreto := os.Getenv("JWT_SECRET")
	if secreto == "" {
		log.Fatal("Falta JWT_SECRET en el archivo .env")
	}
	db := abrir(*migrar, *reset)

	// 3. Se arman las capas: repositorio → servicio → handler → router.
	repoGorm := repositorio.Nuevo(db)
	conexion, err := db.DB() // la conexión de database/sql que usa sqlc
	if err != nil {
		log.Fatal("no se pudo obtener la conexión: ", err)
	}
	// Taller 10: el servicio recibe el adaptador sqlc (hereda de GORM lo demás).
	// Para volver a GORM puro basta cambiar a: servicio.Nuevo(repoGorm)
	repo := repositorio.NuevoSqlc(repoGorm, conexion)
	svc := servicio.Nuevo(repo)
	// Los avisos: el servicio avisa al dueño del comentario cuando cambia su estado.
	avisos := transporte.NuevosAvisos([]byte(secreto), api.OrigenFront, modelos.RolModerador)
	avisos.PermitirOrigenes(api.Origenes()...) // los mismos fronts que CORS
	svc.AvisarCon(avisos)
	// Pagos: la API pide el cobro por la cola y escucha la respuesta, sin llamar a pagos por HTTP.
	svc.PagarCon(repositorio.NuevoPagos(db))
	go cola.Escuchar(context.Background(), conexion, servicio.TemaCobroResuelto, 2*time.Second, handler.AtenderCobros(svc))
	h := &handler.Manejador{Servicio: svc}
	// IA: el proveedor sale de PROVEEDOR_IA; el negocio no sabe cuál es.
	ia, err := montarIA(os.Getenv)
	if err != nil {
		log.Fatal("configuración de la IA: ", err)
	}
	h.IA = ia
	a := &auth.Manejador{Cuentas: repoGorm, Registros: repositorio.NuevoRegistros(db), Secreto: []byte(secreto), Vida: time.Hour}

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080"
	}
	fmt.Println("Servidor comunitario corriendo en http://localhost:" + puerto)
	// Hito 3 · MCP: otra puerta al mismo servicio, con el mismo token y en el mismo programa
	// (así lo que hace la IA dispara el mismo aviso por WebSocket). Va fuera del router de
	// la API: el guardia de /mcp es el del SDK y no cuenta contra el límite de la API.
	raiz := http.NewServeMux()
	raiz.Handle("/mcp", herramientas.Manejador(herramientas.Nuevo(svc), []byte(secreto)))

	// GraphQL: reportes del moderador. El token se revisa en el manejador y el rol en
	// el servicio de reportes. Lleva su propio CORS porque cuelga de la raíz, no del
	// router de la API.
	esquemaGQL, err := reportes.Esquema(reportes.Nuevo(fuente.Nueva(db)))
	if err != nil {
		log.Fatal(err)
	}
	raiz.Handle("/graphql", cors.Handler(cors.Options{
		AllowedOrigins: api.Origenes(),
		AllowedMethods: []string{http.MethodPost, http.MethodOptions},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	})(reportes.Manejador(esquemaGQL, reportes.VerificarCon([]byte(secreto)))))
	raiz.Handle("/", api.Router(h, a, []byte(secreto), avisos.Conectar))
	log.Fatal(http.ListenAndServe(":"+puerto, raiz))
}
