package app

import (
	"context"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

// Rutas ejecuta los casos de uso del CRUD.
type Rutas struct {
	almacen   AlmacenRutas
	generador GeneradorTrazado
	ahora     func() time.Time
}

// Nuevo arma el servicio con sus puertos. El reloj se puede reemplazar en las
// pruebas para que las reglas de fecha sean deterministas.
func Nuevo(almacen AlmacenRutas, generador GeneradorTrazado) *Rutas {
	return &Rutas{almacen: almacen, generador: generador, ahora: time.Now}
}

// PublicarRuta valida la entrada, genera el trazado si hace falta y guarda la
// ruta. Cuando se pide generar el trazado, el cuerpo no debe traerlo.
func (s *Rutas) PublicarRuta(ctx context.Context, entrada domain.CrearRuta, generarTrazado bool) (domain.Ruta, error) {
	ahora := s.ahora()
	if generarTrazado {
		if entrada.Trazado.Type != "" || len(entrada.Trazado.Coordinates) > 0 {
			return domain.Ruta{}, &domain.ErrorValidacion{
				Campo:  "trazado",
				Motivo: "debe omitirse al solicitar generación automática",
			}
		}
		if err := entrada.ValidarSinTrazado(ahora); err != nil {
			return domain.Ruta{}, err
		}
		if s.generador == nil {
			return domain.Ruta{}, ErrDependenciaNoDisponible
		}
		trazado, err := s.generador.Generar(ctx, entrada.Origen.Punto, entrada.Destino.Punto)
		if err != nil {
			return domain.Ruta{}, err
		}
		entrada.Trazado = trazado
	}

	ruta, err := domain.Nueva(entrada, ahora)
	if err != nil {
		return domain.Ruta{}, err
	}
	if err := s.almacen.Crear(ctx, ruta); err != nil {
		return domain.Ruta{}, err
	}
	return ruta, nil
}

// ObtenerRuta devuelve el detalle de una ruta.
func (s *Rutas) ObtenerRuta(ctx context.Context, id string) (domain.Ruta, error) {
	return s.almacen.Obtener(ctx, id)
}

// ListarRutas normaliza y valida el filtro antes de consultar el almacén.
func (s *Rutas) ListarRutas(ctx context.Context, filtro domain.FiltroListado) (domain.Listado, error) {
	filtro = filtro.Normalizar()
	if err := filtro.Validar(); err != nil {
		return domain.Listado{}, err
	}
	return s.almacen.Listar(ctx, filtro)
}
