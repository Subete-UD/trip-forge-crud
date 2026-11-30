package http

import (
	"net/http"
	"strings"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
	"github.com/Subete-UD/trip-forge-crud/internal/domain"
	"github.com/go-chi/chi/v5"
)

// listadoRespuesta es la forma paginada que declara el contrato.
type listadoRespuesta struct {
	Items  []domain.Ruta `json:"items"`
	Total  int64         `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}

func listarRutas(servicio app.ServicioRutas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filtro, err := leerFiltroListado(r)
		if err != nil {
			responderError(w, r, err, "")
			return
		}
		listado, err := servicio.ListarRutas(r.Context(), filtro)
		if err != nil {
			responderError(w, r, err, "")
			return
		}
		items := listado.Items
		if items == nil {
			items = []domain.Ruta{}
		}
		responderJSON(w, http.StatusOK, listadoRespuesta{
			Items:  items,
			Total:  listado.Total,
			Limit:  filtro.Limit,
			Offset: filtro.Offset,
		})
	}
}

func crearRuta(servicio app.ServicioRutas, gatewayActivo bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identidad := usuarioAutenticado(r)
		// Con el gateway activo la identidad es obligatoria antes de leer el
		// cuerpo. Sin secreto se conserva la compatibilidad local: la cabecera
		// es opcional, pero si llega debe ser la del conductor.
		if gatewayActivo && identidad == "" {
			responderError(w, r, domain.ErrNoAutorizado, "")
			return
		}
		var solicitud crearRutaSolicitud
		if err := decodificar(w, r, &solicitud); err != nil {
			responderError(w, r, err, "")
			return
		}
		entrada, err := solicitud.aDominio()
		if err != nil {
			responderError(w, r, err, "")
			return
		}
		if identidad != "" && identidad != strings.TrimSpace(entrada.ConductorID) {
			responderError(w, r, domain.ErrNoAutorizado, "")
			return
		}
		if solicitud.GenerarTrazado && solicitud.Trazado != nil {
			responderError(w, r, &domain.ErrorValidacion{
				Campo:  "trazado",
				Motivo: "debe omitirse al solicitar generación automática",
			}, "")
			return
		}
		ruta, err := servicio.PublicarRuta(r.Context(), entrada, solicitud.GenerarTrazado)
		if err != nil {
			responderError(w, r, err, "")
			return
		}
		w.Header().Set("Location", "/rutas/"+ruta.ID)
		responderJSON(w, http.StatusCreated, ruta)
	}
}

func obtenerRuta(servicio app.ServicioRutas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ruta, err := servicio.ObtenerRuta(r.Context(), id)
		if err != nil {
			responderError(w, r, err, id)
			return
		}
		responderJSON(w, http.StatusOK, ruta)
	}
}

func actualizarRuta(servicio app.ServicioRutas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		identidad := usuarioAutenticado(r)
		if identidad == "" {
			responderError(w, r, domain.ErrNoAutorizado, id)
			return
		}
		var solicitud actualizarRutaSolicitud
		if err := decodificar(w, r, &solicitud); err != nil {
			responderError(w, r, err, id)
			return
		}
		cambios, err := solicitud.aDominio()
		if err != nil {
			responderError(w, r, err, id)
			return
		}
		ruta, err := servicio.EditarRuta(r.Context(), id, cambios, identidad)
		if err != nil {
			responderError(w, r, err, id)
			return
		}
		responderJSON(w, http.StatusOK, ruta)
	}
}

func cerrarRuta(servicio app.ServicioRutas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		identidad := usuarioAutenticado(r)
		if identidad == "" {
			responderError(w, r, domain.ErrNoAutorizado, id)
			return
		}
		if err := servicio.CerrarRuta(r.Context(), id, identidad); err != nil {
			responderError(w, r, err, id)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func ajustarCupos(servicio app.ServicioRutas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var solicitud ajusteCuposSolicitud
		if err := decodificar(w, r, &solicitud); err != nil {
			responderError(w, r, err, id)
			return
		}
		if solicitud.Delta == nil {
			responderError(w, r, &domain.ErrorValidacion{Campo: "delta", Motivo: "es obligatorio"}, id)
			return
		}
		if err := domain.ValidarDelta(*solicitud.Delta); err != nil {
			responderError(w, r, err, id)
			return
		}
		ruta, err := servicio.AjustarCupos(r.Context(), id, *solicitud.Delta)
		if err != nil {
			responderError(w, r, err, id)
			return
		}
		responderJSON(w, http.StatusOK, ruta)
	}
}
