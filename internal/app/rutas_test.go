package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

var ahoraFijo = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

type almacenFalso struct {
	crear      func(context.Context, domain.Ruta) error
	obtener    func(context.Context, string) (domain.Ruta, error)
	listar     func(context.Context, domain.FiltroListado) (domain.Listado, error)
	actualizar func(context.Context, string, domain.ActualizarRuta, string) (domain.Ruta, error)
	cerrar     func(context.Context, string, string) error
	ajustar    func(context.Context, string, int) (domain.Ruta, error)
}

func (a *almacenFalso) Crear(ctx context.Context, ruta domain.Ruta) error {
	if a.crear == nil {
		return nil
	}
	return a.crear(ctx, ruta)
}

func (a *almacenFalso) Obtener(ctx context.Context, id string) (domain.Ruta, error) {
	if a.obtener == nil {
		return domain.Ruta{}, domain.ErrNoEncontrada
	}
	return a.obtener(ctx, id)
}

func (a *almacenFalso) Listar(ctx context.Context, filtro domain.FiltroListado) (domain.Listado, error) {
	if a.listar == nil {
		return domain.Listado{}, nil
	}
	return a.listar(ctx, filtro)
}

func (a *almacenFalso) Actualizar(ctx context.Context, id string, cambios domain.ActualizarRuta, identidad string) (domain.Ruta, error) {
	if a.actualizar == nil {
		return domain.Ruta{}, domain.ErrNoEncontrada
	}
	return a.actualizar(ctx, id, cambios, identidad)
}

func (a *almacenFalso) Cerrar(ctx context.Context, id, identidad string) error {
	if a.cerrar == nil {
		return nil
	}
	return a.cerrar(ctx, id, identidad)
}

func (a *almacenFalso) AjustarCupos(ctx context.Context, id string, delta int) (domain.Ruta, error) {
	if a.ajustar == nil {
		return domain.Ruta{}, domain.ErrSinCupos
	}
	return a.ajustar(ctx, id, delta)
}

type generadorFalso struct {
	generar func(context.Context, domain.Punto, domain.Punto) (domain.LineString, error)
}

func (g generadorFalso) Generar(ctx context.Context, origen, destino domain.Punto) (domain.LineString, error) {
	return g.generar(ctx, origen, destino)
}

func crearValida(ahora time.Time) domain.CrearRuta {
	return domain.CrearRuta{
		ConductorID: "usr-12",
		Origen: domain.Lugar{
			Nombre: "Chapinero",
			Punto:  domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0645, 4.6486}},
		},
		Destino: domain.Lugar{
			Nombre: "Universidad",
			Punto:  domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0415, 4.7012}},
		},
		Trazado: domain.LineString{
			Type: domain.TipoLineString,
			Coordinates: [][]float64{
				{-74.0645, 4.6486},
				{-74.0600, 4.6650},
				{-74.0415, 4.7012},
			},
		},
		Salida:       ahora.Add(24 * time.Hour),
		CuposTotales: 3,
		PrecioTotal:  12000,
	}
}

func rutaDePrueba() domain.Ruta {
	return domain.Ruta{
		ID:          "ruta-1a2b3c4d5e6f7a8b",
		ConductorID: "usr-12",
		Origen: domain.Lugar{
			Nombre: "Chapinero",
			Punto:  domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0645, 4.6486}},
		},
		Destino: domain.Lugar{
			Nombre: "Universidad",
			Punto:  domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0415, 4.7012}},
		},
		Trazado: domain.LineString{
			Type:        domain.TipoLineString,
			Coordinates: [][]float64{{-74.0645, 4.6486}, {-74.0415, 4.7012}},
		},
		Salida:           ahoraFijo.Add(24 * time.Hour),
		CuposTotales:     3,
		CuposDisponibles: 3,
		PrecioTotal:      12000,
		Estado:           domain.Abierta,
	}
}

func nuevoServicio(almacen AlmacenRutas, generador GeneradorTrazado) *Rutas {
	servicio := Nuevo(almacen, generador)
	servicio.ahora = func() time.Time { return ahoraFijo }
	return servicio
}

func TestPublicarRutaGuardaLaRuta(t *testing.T) {
	var guardada domain.Ruta
	almacen := &almacenFalso{crear: func(_ context.Context, ruta domain.Ruta) error {
		guardada = ruta
		return nil
	}}
	servicio := nuevoServicio(almacen, nil)

	ruta, err := servicio.PublicarRuta(context.Background(), crearValida(ahoraFijo), false)
	if err != nil {
		t.Fatalf("PublicarRuta() devolvió error: %v", err)
	}
	if ruta.ID == "" || ruta.ID[:5] != "ruta-" {
		t.Fatalf("id = %q", ruta.ID)
	}
	if guardada.ID != ruta.ID {
		t.Fatalf("no se guardó la ruta construida: %+v", guardada)
	}
	if ruta.CuposDisponibles != ruta.CuposTotales || ruta.Estado != domain.Abierta {
		t.Fatalf("estado inicial inesperado: %+v", ruta)
	}
	if ruta.Salida.Location() != time.UTC {
		t.Fatalf("la salida no está en UTC: %v", ruta.Salida)
	}
}

func TestPublicarRutaPideElTrazadoAlGenerador(t *testing.T) {
	entrada := crearValida(ahoraFijo)
	entrada.Trazado = domain.LineString{}
	generado := domain.LineString{
		Type:        domain.TipoLineString,
		Coordinates: [][]float64{{-74.0645, 4.6486}, {-74.0415, 4.7012}},
	}
	var llamadas int
	generador := generadorFalso{generar: func(ctx context.Context, origen, destino domain.Punto) (domain.LineString, error) {
		llamadas++
		if RequestIDDe(ctx) != "solicitud-123" {
			t.Fatalf("el generador no recibió el request id: %q", RequestIDDe(ctx))
		}
		if origen.Coordinates[0] != -74.0645 || destino.Coordinates[1] != 4.7012 {
			t.Fatalf("coordenadas inesperadas: %v -> %v", origen, destino)
		}
		return generado, nil
	}}
	var guardada domain.Ruta
	almacen := &almacenFalso{crear: func(_ context.Context, ruta domain.Ruta) error {
		guardada = ruta
		return nil
	}}
	servicio := nuevoServicio(almacen, generador)
	ctx := ConRequestID(context.Background(), "solicitud-123")

	ruta, err := servicio.PublicarRuta(ctx, entrada, true)
	if err != nil {
		t.Fatalf("PublicarRuta() devolvió error: %v", err)
	}
	if llamadas != 1 {
		t.Fatalf("llamadas al generador = %d", llamadas)
	}
	if len(guardada.Trazado.Coordinates) != 2 || len(ruta.Trazado.Coordinates) != 2 {
		t.Fatalf("no se guardó el trazado generado: %+v", guardada.Trazado)
	}
}

func TestPublicarRutaRechazaTrazadoCuandoLoGenera(t *testing.T) {
	entrada := crearValida(ahoraFijo)
	var llamadas int
	generador := generadorFalso{generar: func(context.Context, domain.Punto, domain.Punto) (domain.LineString, error) {
		llamadas++
		return domain.LineString{}, nil
	}}
	var guardadas int
	almacen := &almacenFalso{crear: func(context.Context, domain.Ruta) error {
		guardadas++
		return nil
	}}
	servicio := nuevoServicio(almacen, generador)

	_, err := servicio.PublicarRuta(context.Background(), entrada, true)
	var validacion *domain.ErrorValidacion
	if !errors.As(err, &validacion) || validacion.Campo != "trazado" {
		t.Fatalf("se esperaba un error de validación en trazado, se obtuvo %v", err)
	}
	if llamadas != 0 || guardadas != 0 {
		t.Fatalf("llamadas=%d guardadas=%d", llamadas, guardadas)
	}
}

func TestPublicarRutaSinGeneradorDevuelveDependenciaNoDisponible(t *testing.T) {
	entrada := crearValida(ahoraFijo)
	entrada.Trazado = domain.LineString{}
	servicio := nuevoServicio(&almacenFalso{}, nil)

	_, err := servicio.PublicarRuta(context.Background(), entrada, true)
	if !errors.Is(err, ErrDependenciaNoDisponible) {
		t.Fatalf("se esperaba ErrDependenciaNoDisponible, se obtuvo %v", err)
	}
}

func TestPublicarRutaValidaAntesDeLlamarAlGenerador(t *testing.T) {
	entrada := crearValida(ahoraFijo)
	entrada.Trazado = domain.LineString{}
	entrada.PrecioTotal = -1
	var llamadas int
	generador := generadorFalso{generar: func(context.Context, domain.Punto, domain.Punto) (domain.LineString, error) {
		llamadas++
		return domain.LineString{}, nil
	}}
	servicio := nuevoServicio(&almacenFalso{}, generador)

	_, err := servicio.PublicarRuta(context.Background(), entrada, true)
	var validacion *domain.ErrorValidacion
	if !errors.As(err, &validacion) || validacion.Campo != "precioTotal" {
		t.Fatalf("se esperaba validación de precioTotal, se obtuvo %v", err)
	}
	if llamadas != 0 {
		t.Fatalf("el generador se llamó %d veces", llamadas)
	}
}

func TestPublicarRutaPropagaElFalloDelGenerador(t *testing.T) {
	entrada := crearValida(ahoraFijo)
	entrada.Trazado = domain.LineString{}
	generador := generadorFalso{generar: func(context.Context, domain.Punto, domain.Punto) (domain.LineString, error) {
		return domain.LineString{}, ErrSinRutaVial
	}}
	var guardadas int
	almacen := &almacenFalso{crear: func(context.Context, domain.Ruta) error {
		guardadas++
		return nil
	}}
	servicio := nuevoServicio(almacen, generador)

	_, err := servicio.PublicarRuta(context.Background(), entrada, true)
	if !errors.Is(err, ErrSinRutaVial) {
		t.Fatalf("se esperaba ErrSinRutaVial, se obtuvo %v", err)
	}
	if guardadas != 0 {
		t.Fatalf("no se debía guardar, se guardaron %d", guardadas)
	}
}

func TestPublicarRutaNoGuardaSiLaValidacionFalla(t *testing.T) {
	entrada := crearValida(ahoraFijo)
	entrada.CuposTotales = 0
	var guardadas int
	almacen := &almacenFalso{crear: func(context.Context, domain.Ruta) error {
		guardadas++
		return nil
	}}
	servicio := nuevoServicio(almacen, nil)

	_, err := servicio.PublicarRuta(context.Background(), entrada, false)
	var validacion *domain.ErrorValidacion
	if !errors.As(err, &validacion) || validacion.Campo != "cuposTotales" {
		t.Fatalf("se esperaba validación de cuposTotales, se obtuvo %v", err)
	}
	if guardadas != 0 {
		t.Fatalf("no se debía guardar, se guardaron %d", guardadas)
	}
}

func TestObtenerRuta(t *testing.T) {
	esperada := rutaDePrueba()
	almacen := &almacenFalso{obtener: func(_ context.Context, id string) (domain.Ruta, error) {
		if id != esperada.ID {
			t.Fatalf("id = %q", id)
		}
		return esperada, nil
	}}
	servicio := nuevoServicio(almacen, nil)

	obtenida, err := servicio.ObtenerRuta(context.Background(), esperada.ID)
	if err != nil {
		t.Fatalf("ObtenerRuta() devolvió error: %v", err)
	}
	if obtenida.ID != esperada.ID || obtenida.ConductorID != esperada.ConductorID {
		t.Fatalf("ruta inesperada: %+v", obtenida)
	}
}

func TestObtenerRutaPropagaNoEncontrada(t *testing.T) {
	servicio := nuevoServicio(&almacenFalso{}, nil)
	_, err := servicio.ObtenerRuta(context.Background(), "ruta-0000000000000000")
	if !errors.Is(err, domain.ErrNoEncontrada) {
		t.Fatalf("se esperaba ErrNoEncontrada, se obtuvo %v", err)
	}
}

func TestListarRutasNormalizaYValida(t *testing.T) {
	zona := time.FixedZone("COT", -5*60*60)
	desde := time.Date(2030, 1, 15, 0, 0, 0, 0, zona)
	var recibido domain.FiltroListado
	almacen := &almacenFalso{listar: func(_ context.Context, filtro domain.FiltroListado) (domain.Listado, error) {
		recibido = filtro
		return domain.Listado{Total: 1}, nil
	}}
	servicio := nuevoServicio(almacen, nil)

	filtro := domain.FiltroListado{
		ConductorID: "  usr-12  ",
		Desde:       desde,
		Limit:       domain.LimitPorDefecto,
	}
	if _, err := servicio.ListarRutas(context.Background(), filtro); err != nil {
		t.Fatalf("ListarRutas() devolvió error: %v", err)
	}
	if recibido.ConductorID != "usr-12" {
		t.Fatalf("conductorId = %q", recibido.ConductorID)
	}
	if recibido.Desde.Location() != time.UTC {
		t.Fatalf("la fecha no se normalizó a UTC: %v", recibido.Desde)
	}
	if recibido.Limit != domain.LimitPorDefecto {
		t.Fatalf("limit = %d", recibido.Limit)
	}
}

func TestListarRutasRechazaFiltroInvalido(t *testing.T) {
	var llamadas int
	almacen := &almacenFalso{listar: func(context.Context, domain.FiltroListado) (domain.Listado, error) {
		llamadas++
		return domain.Listado{}, nil
	}}
	servicio := nuevoServicio(almacen, nil)

	_, err := servicio.ListarRutas(context.Background(), domain.FiltroListado{Limit: 0})
	var validacion *domain.ErrorValidacion
	if !errors.As(err, &validacion) || validacion.Campo != "limit" {
		t.Fatalf("se esperaba validación de limit, se obtuvo %v", err)
	}
	if llamadas != 0 {
		t.Fatalf("el almacén se llamó %d veces", llamadas)
	}
}
