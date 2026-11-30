package http

import (
	"net/http"
	"strings"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
	"github.com/go-chi/chi/v5"
)

// Opciones es la configuración que el proceso entrega al adaptador HTTP.
type Opciones struct {
	GatewaySecret string
	CORSOrigins   []string
}

// Router arma el API HTTP del CRUD: salud, listado, publicación, detalle,
// edición, cierre y ajuste de cupos.
func Router(servicio app.ServicioRutas, opciones Opciones) http.Handler {
	gatewayActivo := strings.TrimSpace(opciones.GatewaySecret) != ""

	r := chi.NewRouter()
	// CORS va antes del recuperador y de chi para responder el preflight del
	// visor OpenAPI; requestID y el registro también cubren esa respuesta.
	r.Use(requestID)
	r.Use(registrarSolicitudes)
	r.Use(cors(opciones.CORSOrigins))
	r.Use(secretoGateway(opciones.GatewaySecret))
	r.Use(recuperar)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusNotFound, errorRespuesta{
			Codigo:  codigoNoEncontrada,
			Mensaje: "El recurso no existe",
			Detalle: map[string]any{},
		})
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusMethodNotAllowed, errorRespuesta{
			Codigo:  codigoSolicitudInvalida,
			Mensaje: "Método no permitido para este recurso",
			Detalle: map[string]any{"metodo": r.Method},
		})
	})

	r.Get("/health", salud)
	r.Route("/rutas", func(r chi.Router) {
		r.Get("/", listarRutas(servicio))
		r.Post("/", crearRuta(servicio, gatewayActivo))
		r.Get("/{id}", obtenerRuta(servicio))
		r.Put("/{id}", actualizarRuta(servicio))
		r.Delete("/{id}", cerrarRuta(servicio))
		r.Patch("/{id}/cupos", ajustarCupos(servicio))
	})
	return r
}
