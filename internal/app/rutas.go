package app

import (
	"context"
	"strings"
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

// EditarRuta comprueba la propiedad y las reglas de R-HU3 antes de escribir.
// El almacén repite la comprobación de forma atómica; esta lectura solo evita
// llegar a la escritura cuando el conflicto ya es evidente.
func (s *Rutas) EditarRuta(ctx context.Context, id string, cambios domain.ActualizarRuta, identidad string) (domain.Ruta, error) {
	identidad = strings.TrimSpace(identidad)
	// Se lee primero: una ruta que no existe es 404 con o sin identidad, y solo una ruta que
	// existe puede ser ajena (403).
	actual, err := s.almacen.Obtener(ctx, id)
	if err != nil {
		return domain.Ruta{}, err
	}
	if identidad == "" || actual.ConductorID != identidad {
		return domain.Ruta{}, domain.ErrNoAutorizado
	}
	if err := cambios.ValidarContra(actual, s.ahora()); err != nil {
		return domain.Ruta{}, err
	}
	return s.almacen.Actualizar(ctx, id, cambios, identidad)
}

// CerrarRuta comprueba la propiedad y que no haya cupos comprometidos. El
// cierre de una ruta ya cerrada sin reservas es idempotente.
func (s *Rutas) CerrarRuta(ctx context.Context, id, identidad string) error {
	identidad = strings.TrimSpace(identidad)
	actual, err := s.almacen.Obtener(ctx, id)
	if err != nil {
		return err
	}
	if identidad == "" || actual.ConductorID != identidad {
		return domain.ErrNoAutorizado
	}
	if err := domain.ValidarCierre(actual); err != nil {
		return err
	}
	return s.almacen.Cerrar(ctx, id, identidad)
}

// AjustarCupos valida el delta del contrato antes de delegar en el almacén, que
// aplica la escritura condicional atómica.
func (s *Rutas) AjustarCupos(ctx context.Context, id string, delta int) (domain.Ruta, error) {
	if err := domain.ValidarDelta(delta); err != nil {
		return domain.Ruta{}, err
	}
	return s.almacen.AjustarCupos(ctx, id, delta)
}

var _ ServicioRutas = (*Rutas)(nil)
