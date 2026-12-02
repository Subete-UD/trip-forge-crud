package app

import (
	"context"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

// AlmacenRutas es la persistencia que necesitan los casos de uso del CRUD.
type AlmacenRutas interface {
	Listar(ctx context.Context, filtro domain.FiltroListado) (domain.Listado, error)
	Publicar(ctx context.Context, ruta domain.Ruta) (domain.Ruta, error)
	Obtener(ctx context.Context, id string) (domain.Ruta, error)
	Actualizar(ctx context.Context, id string, cambios domain.ActualizarRuta, identidad string) (domain.Ruta, error)
	Cerrar(ctx context.Context, id, identidad string) error
	AjustarCupos(ctx context.Context, id string, delta int) (domain.Ruta, error)
}

// GeneradorTrazado produce la geometría de una ruta cuando el cliente no la
// envía y pide generarla.
type GeneradorTrazado interface {
	Generar(ctx context.Context, origen, destino domain.Punto) (domain.LineString, error)
}

// AlmacenSemilla es la persistencia que necesita la carga de demostración.
type AlmacenSemilla interface {
	Obtener(ctx context.Context, id string) (domain.Ruta, error)
	Crear(ctx context.Context, ruta domain.Ruta) error
	Reemplazar(ctx context.Context, ruta domain.Ruta) error
}

// ServicioRutas es el puerto de entrada que consumen los adaptadores HTTP.
type ServicioRutas interface {
	PublicarRuta(ctx context.Context, entrada domain.CrearRuta, generarTrazado bool) (domain.Ruta, error)
	ObtenerRuta(ctx context.Context, id string) (domain.Ruta, error)
	ListarRutas(ctx context.Context, filtro domain.FiltroListado) (domain.Listado, error)
	EditarRuta(ctx context.Context, id string, cambios domain.ActualizarRuta, identidad string) (domain.Ruta, error)
	CerrarRuta(ctx context.Context, id, identidad string) error
	AjustarCupos(ctx context.Context, id string, delta int) (domain.Ruta, error)
}
