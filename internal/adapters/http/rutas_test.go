package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

type servicioFalso struct {
	publicar func(context.Context, domain.CrearRuta, bool) (domain.Ruta, error)
	obtener  func(context.Context, string) (domain.Ruta, error)
	listar   func(context.Context, domain.FiltroListado) (domain.Listado, error)
	editar   func(context.Context, string, domain.ActualizarRuta, string) (domain.Ruta, error)
	cerrar   func(context.Context, string, string) error
	ajustar  func(context.Context, string, int) (domain.Ruta, error)
}

func (s *servicioFalso) PublicarRuta(ctx context.Context, entrada domain.CrearRuta, generarTrazado bool) (domain.Ruta, error) {
	if s.publicar != nil {
		return s.publicar(ctx, entrada, generarTrazado)
	}
	return rutaEjemplo(), nil
}

func (s *servicioFalso) ObtenerRuta(ctx context.Context, id string) (domain.Ruta, error) {
	if s.obtener != nil {
		return s.obtener(ctx, id)
	}
	return rutaEjemplo(), nil
}

func (s *servicioFalso) ListarRutas(ctx context.Context, filtro domain.FiltroListado) (domain.Listado, error) {
	if s.listar != nil {
		return s.listar(ctx, filtro)
	}
	return domain.Listado{}, nil
}

func (s *servicioFalso) EditarRuta(ctx context.Context, id string, cambios domain.ActualizarRuta, identidad string) (domain.Ruta, error) {
	if s.editar != nil {
		return s.editar(ctx, id, cambios, identidad)
	}
	return rutaEjemplo(), nil
}

func (s *servicioFalso) CerrarRuta(ctx context.Context, id, identidad string) error {
	if s.cerrar != nil {
		return s.cerrar(ctx, id, identidad)
	}
	return nil
}

func (s *servicioFalso) AjustarCupos(ctx context.Context, id string, delta int) (domain.Ruta, error) {
	if s.ajustar != nil {
		return s.ajustar(ctx, id, delta)
	}
	return rutaEjemplo(), nil
}

var puntoOrigen = domain.Lugar{
	Nombre: "Chapinero",
	Punto:  domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0645, 4.6486}},
}

var puntoDestino = domain.Lugar{
	Nombre: "Universidad",
	Punto:  domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0415, 4.7012}},
}

func rutaEjemplo() domain.Ruta {
	return domain.Ruta{
		ID:          "ruta-1a2b3c4d5e6f7a8b",
		ConductorID: "usr-12",
		Origen:      puntoOrigen,
		Destino:     puntoDestino,
		Trazado: domain.LineString{
			Type:        domain.TipoLineString,
			Coordinates: [][]float64{{-74.0645, 4.6486}, {-74.0415, 4.7012}},
		},
		Salida:           time.Date(2030, 1, 15, 6, 30, 0, 0, time.UTC),
		CuposTotales:     3,
		CuposDisponibles: 3,
		PrecioTotal:      12000,
		Estado:           domain.Abierta,
	}
}

func cuerpoCreacion() map[string]any {
	return map[string]any{
		"conductorId": "usr-12",
		"origen": map[string]any{
			"nombre": "Chapinero",
			"punto": map[string]any{
				"type":        "Point",
				"coordinates": []float64{-74.0645, 4.6486},
			},
		},
		"destino": map[string]any{
			"nombre": "Universidad",
			"punto": map[string]any{
				"type":        "Point",
				"coordinates": []float64{-74.0415, 4.7012},
			},
		},
		"trazado": map[string]any{
			"type": "LineString",
			"coordinates": [][]float64{
				{-74.0645, 4.6486},
				{-74.0600, 4.6650},
				{-74.0415, 4.7012},
			},
		},
		"salida":       "2030-01-15T06:30:00Z",
		"cuposTotales": 3,
		"precioTotal":  12000,
	}
}

func cuerpoActualizacion() map[string]any {
	cuerpo := cuerpoCreacion()
	delete(cuerpo, "conductorId")
	return cuerpo
}

func peticion(manejador http.Handler, metodo, ruta string, cuerpo any, cabeceras map[string]string) *httptest.ResponseRecorder {
	var lector io.Reader
	if cuerpo != nil {
		switch valor := cuerpo.(type) {
		case string:
			lector = strings.NewReader(valor)
		default:
			datos, _ := json.Marshal(valor)
			lector = bytes.NewReader(datos)
		}
	}
	peticion := httptest.NewRequest(metodo, ruta, lector)
	if cuerpo != nil {
		peticion.Header.Set("Content-Type", "application/json")
	}
	for nombre, valor := range cabeceras {
		peticion.Header.Set(nombre, valor)
	}
	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, peticion)
	return rec
}

func decodificarMapa(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var cuerpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("decodificar la respuesta: %v (%s)", err, rec.Body.String())
	}
	return cuerpo
}

func TestCrearRutaResponde201(t *testing.T) {
	var entrada domain.CrearRuta
	servicio := &servicioFalso{publicar: func(_ context.Context, e domain.CrearRuta, _ bool) (domain.Ruta, error) {
		entrada = e
		return rutaEjemplo(), nil
	}}
	manejador := Router(servicio, Opciones{})

	rec := peticion(manejador, http.MethodPost, "/rutas", cuerpoCreacion(), nil)

	if rec.Code != http.StatusCreated {
		t.Fatalf("estado = %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Location") != "/rutas/ruta-1a2b3c4d5e6f7a8b" {
		t.Fatalf("Location = %q", rec.Header().Get("Location"))
	}
	if entrada.ConductorID != "usr-12" || entrada.CuposTotales != 3 {
		t.Fatalf("entrada inesperada: %+v", entrada)
	}
	if cuerpo := decodificarMapa(t, rec); cuerpo["id"] != "ruta-1a2b3c4d5e6f7a8b" {
		t.Fatalf("cuerpo inesperado: %v", cuerpo)
	}
}

func TestCrearRutaPropagaRequestID(t *testing.T) {
	servicio := &servicioFalso{publicar: func(ctx context.Context, _ domain.CrearRuta, _ bool) (domain.Ruta, error) {
		if id := app.RequestIDDe(ctx); id != "solicitud-123" {
			t.Fatalf("request id = %q", id)
		}
		return rutaEjemplo(), nil
	}}
	manejador := Router(servicio, Opciones{})

	rec := peticion(manejador, http.MethodPost, "/rutas", cuerpoCreacion(), map[string]string{"X-Request-Id": "solicitud-123"})

	if rec.Code != http.StatusCreated {
		t.Fatalf("estado = %d", rec.Code)
	}
	if rec.Header().Get("X-Request-Id") != "solicitud-123" {
		t.Fatalf("X-Request-Id = %q", rec.Header().Get("X-Request-Id"))
	}
}

func TestCrearRutaRechazaEntradasInvalidas(t *testing.T) {
	casos := []struct {
		nombre    string
		modificar func(map[string]any)
		campo     string
	}{
		{"sin cuposTotales", func(c map[string]any) { delete(c, "cuposTotales") }, "cuposTotales"},
		{"sin precioTotal", func(c map[string]any) { delete(c, "precioTotal") }, "precioTotal"},
		{"salida vacía", func(c map[string]any) { c["salida"] = "" }, "salida"},
		{"salida inválida", func(c map[string]any) { c["salida"] = "mañana" }, "salida"},
		{"cupos con tipo inválido", func(c map[string]any) { c["cuposTotales"] = "tres" }, "cuposTotales"},
		{"campo desconocido", func(c map[string]any) { c["extra"] = true }, "cuerpo"},
		{"trazado con generación", func(c map[string]any) { c["generarTrazado"] = true }, "trazado"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			var llamadas int
			servicio := &servicioFalso{publicar: func(context.Context, domain.CrearRuta, bool) (domain.Ruta, error) {
				llamadas++
				return rutaEjemplo(), nil
			}}
			cuerpo := cuerpoCreacion()
			caso.modificar(cuerpo)

			rec := peticion(Router(servicio, Opciones{}), http.MethodPost, "/rutas", cuerpo, nil)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("estado = %d: %s", rec.Code, rec.Body.String())
			}
			respuesta := decodificarMapa(t, rec)
			detalle, _ := respuesta["detalle"].(map[string]any)
			if detalle["campo"] != caso.campo {
				t.Fatalf("detalle = %v, se esperaba campo %q", detalle, caso.campo)
			}
			if llamadas != 0 {
				t.Fatalf("el servicio se llamó %d veces", llamadas)
			}
		})
	}
}

func TestCrearRutaRechazaJSONBasura(t *testing.T) {
	servicio := &servicioFalso{}
	manejador := Router(servicio, Opciones{})

	casos := []struct {
		nombre   string
		cuerpo   string
		tipo     string
		contacto bool
	}{
		{"sin Content-Type", `{}`, "", true},
		{"JSON inválido", `{`, "application/json", false},
		{"datos después del objeto", `{"conductorId":"usr-12"}{}`, "application/json", false},
		{"cuerpo demasiado grande", `{"conductorId":"` + strings.Repeat("a", maxCuerpo) + `"}`, "application/json", false},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodPost, "/rutas", strings.NewReader(caso.cuerpo))
			if caso.tipo != "" {
				peticion.Header.Set("Content-Type", caso.tipo)
			}
			rec := httptest.NewRecorder()
			manejador.ServeHTTP(rec, peticion)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("estado = %d: %s", rec.Code, rec.Body.String())
			}
			respuesta := decodificarMapa(t, rec)
			if respuesta["codigo"] != "solicitud_invalida" {
				t.Fatalf("codigo = %v", respuesta["codigo"])
			}
			if caso.contacto {
				detalle, _ := respuesta["detalle"].(map[string]any)
				if detalle["campo"] != "Content-Type" {
					t.Fatalf("detalle = %v", detalle)
				}
			}
		})
	}
}

func TestCrearRutaConCabeceraAjena(t *testing.T) {
	var llamadas int
	servicio := &servicioFalso{publicar: func(context.Context, domain.CrearRuta, bool) (domain.Ruta, error) {
		llamadas++
		return rutaEjemplo(), nil
	}}
	manejador := Router(servicio, Opciones{})

	rec := peticion(manejador, http.MethodPost, "/rutas", cuerpoCreacion(), map[string]string{"X-Usuario-Id": "usr-01"})

	if rec.Code != http.StatusForbidden {
		t.Fatalf("estado = %d: %s", rec.Code, rec.Body.String())
	}
	if llamadas != 0 {
		t.Fatalf("el servicio se llamó %d veces", llamadas)
	}
}

func TestCrearRutaConGatewayActivo(t *testing.T) {
	servicio := &servicioFalso{}
	manejador := Router(servicio, Opciones{GatewaySecret: "secreto"})
	obligatorio := map[string]string{"X-Gateway-Secret": "secreto"}

	rec := peticion(manejador, http.MethodPost, "/rutas", cuerpoCreacion(), obligatorio)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("sin identidad: estado = %d", rec.Code)
	}

	cabeceras := map[string]string{"X-Gateway-Secret": "secreto", "X-Usuario-Id": "usr-12"}
	rec = peticion(manejador, http.MethodPost, "/rutas", cuerpoCreacion(), cabeceras)
	if rec.Code != http.StatusCreated {
		t.Fatalf("con identidad: estado = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestObtenerRuta(t *testing.T) {
	manejador := Router(&servicioFalso{}, Opciones{})

	rec := peticion(manejador, http.MethodGet, "/rutas/ruta-1a2b3c4d5e6f7a8b", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d", rec.Code)
	}

	noEncontrada := &servicioFalso{obtener: func(context.Context, string) (domain.Ruta, error) {
		return domain.Ruta{}, domain.ErrNoEncontrada
	}}
	rec = peticion(Router(noEncontrada, Opciones{}), http.MethodGet, "/rutas/ruta-x", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("estado = %d", rec.Code)
	}
	respuesta := decodificarMapa(t, rec)
	if respuesta["codigo"] != "no_encontrada" {
		t.Fatalf("codigo = %v", respuesta["codigo"])
	}
}

func TestListarRutas(t *testing.T) {
	var filtroRecibido domain.FiltroListado
	servicio := &servicioFalso{listar: func(_ context.Context, filtro domain.FiltroListado) (domain.Listado, error) {
		filtroRecibido = filtro
		return domain.Listado{Items: []domain.Ruta{rutaEjemplo()}, Total: 1}, nil
	}}
	manejador := Router(servicio, Opciones{})

	rec := peticion(manejador, http.MethodGet, "/rutas?conductorId=usr-12&estado=abierta&limit=5&offset=2", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d: %s", rec.Code, rec.Body.String())
	}
	if filtroRecibido.ConductorID != "usr-12" || filtroRecibido.Estado != domain.Abierta {
		t.Fatalf("filtro = %+v", filtroRecibido)
	}
	if filtroRecibido.Limit != 5 || filtroRecibido.Offset != 2 {
		t.Fatalf("paginación = %+v", filtroRecibido)
	}
	respuesta := decodificarMapa(t, rec)
	if respuesta["total"] != float64(1) || respuesta["limit"] != float64(5) || respuesta["offset"] != float64(2) {
		t.Fatalf("respuesta = %v", respuesta)
	}
}

func TestListarRutasPorDefecto(t *testing.T) {
	var filtroRecibido domain.FiltroListado
	servicio := &servicioFalso{listar: func(_ context.Context, filtro domain.FiltroListado) (domain.Listado, error) {
		filtroRecibido = filtro
		return domain.Listado{Items: []domain.Ruta{}}, nil
	}}
	manejador := Router(servicio, Opciones{})

	rec := peticion(manejador, http.MethodGet, "/rutas", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d", rec.Code)
	}
	if filtroRecibido.Limit != domain.LimitPorDefecto || filtroRecibido.Offset != 0 {
		t.Fatalf("filtro = %+v", filtroRecibido)
	}
}

func TestListarRutasRechazaConsultaInvalida(t *testing.T) {
	casos := []struct {
		consulta string
		campo    string
	}{
		{"?limit=0", "limit"},
		{"?limit=101", "limit"},
		{"?offset=-1", "offset"},
		{"?estado=pausada", "estado"},
		{"?desde=no-es-fecha", "desde"},
		{"?conductorId=", "conductorId"},
		{"?desde=2030-01-16T00:00:00Z&hasta=2030-01-15T00:00:00Z", "desde"},
	}

	for _, caso := range casos {
		t.Run(caso.consulta, func(t *testing.T) {
			var llamadas int
			servicio := &servicioFalso{listar: func(context.Context, domain.FiltroListado) (domain.Listado, error) {
				llamadas++
				return domain.Listado{}, nil
			}}
			rec := peticion(Router(servicio, Opciones{}), http.MethodGet, "/rutas"+caso.consulta, nil, nil)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("estado = %d: %s", rec.Code, rec.Body.String())
			}
			respuesta := decodificarMapa(t, rec)
			detalle, _ := respuesta["detalle"].(map[string]any)
			if detalle["campo"] != caso.campo {
				t.Fatalf("detalle = %v, se esperaba %q", detalle, caso.campo)
			}
			if llamadas != 0 {
				t.Fatalf("el servicio se llamó %d veces", llamadas)
			}
		})
	}
}

func TestActualizarRuta(t *testing.T) {
	var identidadRecibida string
	servicio := &servicioFalso{editar: func(_ context.Context, id string, cambios domain.ActualizarRuta, identidad string) (domain.Ruta, error) {
		identidadRecibida = identidad
		if id != "ruta-1a2b3c4d5e6f7a8b" || cambios.CuposTotales != 3 {
			t.Fatalf("llamada inesperada: id=%s cambios=%+v", id, cambios)
		}
		return rutaEjemplo(), nil
	}}
	manejador := Router(servicio, Opciones{})

	rec := peticion(manejador, http.MethodPut, "/rutas/ruta-1a2b3c4d5e6f7a8b", cuerpoActualizacion(), map[string]string{"X-Usuario-Id": "usr-12"})
	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d: %s", rec.Code, rec.Body.String())
	}
	if identidadRecibida != "usr-12" {
		t.Fatalf("identidad = %q", identidadRecibida)
	}
}

func TestActualizarRutaSinIdentidadLoDecideElCasoDeUso(t *testing.T) {
	// Sin cabecera de identidad el handler no decide: pasa la identidad vacía y el caso de uso
	// responde 404 si la ruta no existe y 403 si existe.
	casos := []struct {
		nombre   string
		error    error
		esperado int
	}{
		{"ruta existente", domain.ErrNoAutorizado, http.StatusForbidden},
		{"ruta inexistente", domain.ErrNoEncontrada, http.StatusNotFound},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			var identidadRecibida = "sin llamar"
			servicio := &servicioFalso{editar: func(_ context.Context, _ string, _ domain.ActualizarRuta, identidad string) (domain.Ruta, error) {
				identidadRecibida = identidad
				return domain.Ruta{}, caso.error
			}}
			rec := peticion(Router(servicio, Opciones{}), http.MethodPut, "/rutas/ruta-1a2b3c4d5e6f7a8b", cuerpoActualizacion(), nil)
			if rec.Code != caso.esperado {
				t.Fatalf("estado = %d, se esperaba %d", rec.Code, caso.esperado)
			}
			if identidadRecibida != "" {
				t.Fatalf("identidad recibida = %q, se esperaba vacía", identidadRecibida)
			}
		})
	}
}

func TestActualizarRutaClasificaFallos(t *testing.T) {
	casos := []struct {
		nombre string
		err    error
		estado int
		codigo string
	}{
		{"no encontrada", domain.ErrNoEncontrada, http.StatusNotFound, "no_encontrada"},
		{"no autorizado", domain.ErrNoAutorizado, http.StatusForbidden, "no_autorizado"},
		{"ruta cerrada", domain.ErrRutaCerrada, http.StatusConflict, "ruta_cerrada"},
		{"reservas activas", domain.ErrReservasActivas, http.StatusConflict, "reservas_activas"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servicio := &servicioFalso{editar: func(context.Context, string, domain.ActualizarRuta, string) (domain.Ruta, error) {
				return domain.Ruta{}, caso.err
			}}
			rec := peticion(Router(servicio, Opciones{}), http.MethodPut, "/rutas/ruta-x", cuerpoActualizacion(), map[string]string{"X-Usuario-Id": "usr-12"})
			if rec.Code != caso.estado {
				t.Fatalf("estado = %d, se esperaba %d", rec.Code, caso.estado)
			}
			if respuesta := decodificarMapa(t, rec); respuesta["codigo"] != caso.codigo {
				t.Fatalf("codigo = %v", respuesta["codigo"])
			}
		})
	}
}

func TestCerrarRutaResponde204(t *testing.T) {
	var cerrada string
	servicio := &servicioFalso{cerrar: func(_ context.Context, id, identidad string) error {
		cerrada = id + "/" + identidad
		return nil
	}}
	rec := peticion(Router(servicio, Opciones{}), http.MethodDelete, "/rutas/ruta-1a2b3c4d5e6f7a8b", nil, map[string]string{"X-Usuario-Id": "usr-12"})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("estado = %d", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("cuerpo = %q", rec.Body.String())
	}
	if cerrada != "ruta-1a2b3c4d5e6f7a8b/usr-12" {
		t.Fatalf("cierre = %q", cerrada)
	}
}

func TestCerrarRutaSinIdentidadLoDecideElCasoDeUso(t *testing.T) {
	for nombre, caso := range map[string]struct {
		error    error
		esperado int
	}{
		"ruta existente":   {domain.ErrNoAutorizado, http.StatusForbidden},
		"ruta inexistente": {domain.ErrNoEncontrada, http.StatusNotFound},
	} {
		t.Run(nombre, func(t *testing.T) {
			servicio := &servicioFalso{cerrar: func(_ context.Context, _, identidad string) error {
				if identidad != "" {
					t.Errorf("identidad recibida = %q, se esperaba vacía", identidad)
				}
				return caso.error
			}}
			rec := peticion(Router(servicio, Opciones{}), http.MethodDelete, "/rutas/ruta-x", nil, nil)
			if rec.Code != caso.esperado {
				t.Fatalf("estado = %d, se esperaba %d", rec.Code, caso.esperado)
			}
		})
	}
}

func TestCerrarRutaClasificaFallos(t *testing.T) {
	servicio := &servicioFalso{cerrar: func(context.Context, string, string) error {
		return domain.ErrReservasActivas
	}}
	rec := peticion(Router(servicio, Opciones{}), http.MethodDelete, "/rutas/ruta-x", nil, map[string]string{"X-Usuario-Id": "usr-12"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("estado = %d", rec.Code)
	}
	if respuesta := decodificarMapa(t, rec); respuesta["codigo"] != "reservas_activas" {
		t.Fatalf("codigo = %v", respuesta["codigo"])
	}
}

func TestAjustarCupos(t *testing.T) {
	var deltaRecibido int
	servicio := &servicioFalso{ajustar: func(_ context.Context, id string, delta int) (domain.Ruta, error) {
		deltaRecibido = delta
		if id != "ruta-1a2b3c4d5e6f7a8b" {
			t.Fatalf("id = %q", id)
		}
		return rutaEjemplo(), nil
	}}
	rec := peticion(Router(servicio, Opciones{}), http.MethodPatch, "/rutas/ruta-1a2b3c4d5e6f7a8b/cupos", map[string]any{"delta": -1}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d: %s", rec.Code, rec.Body.String())
	}
	if deltaRecibido != -1 {
		t.Fatalf("delta = %d", deltaRecibido)
	}
}

func TestAjustarCuposLimites(t *testing.T) {
	for _, delta := range []int{-6, -1, 1, 6} {
		t.Run("válido", func(t *testing.T) {
			var llamadas int
			servicio := &servicioFalso{ajustar: func(context.Context, string, int) (domain.Ruta, error) {
				llamadas++
				return rutaEjemplo(), nil
			}}
			rec := peticion(Router(servicio, Opciones{}), http.MethodPatch, "/rutas/ruta-x/cupos", map[string]any{"delta": delta}, nil)
			if rec.Code != http.StatusOK || llamadas != 1 {
				t.Fatalf("delta %d: estado=%d llamadas=%d", delta, rec.Code, llamadas)
			}
		})
	}
	for _, delta := range []int{0, -7, 7} {
		t.Run("inválido", func(t *testing.T) {
			var llamadas int
			servicio := &servicioFalso{ajustar: func(context.Context, string, int) (domain.Ruta, error) {
				llamadas++
				return rutaEjemplo(), nil
			}}
			rec := peticion(Router(servicio, Opciones{}), http.MethodPatch, "/rutas/ruta-x/cupos", map[string]any{"delta": delta}, nil)
			if rec.Code != http.StatusBadRequest || llamadas != 0 {
				t.Fatalf("delta %d: estado=%d llamadas=%d", delta, rec.Code, llamadas)
			}
		})
	}
}

func TestErrorDeValidacionConservaFormato(t *testing.T) {
	servicio := &servicioFalso{obtener: func(context.Context, string) (domain.Ruta, error) {
		return domain.Ruta{}, &domain.ErrorValidacion{Campo: "id", Motivo: "no es válido"}
	}}
	rec := peticion(Router(servicio, Opciones{}), http.MethodGet, "/rutas/ruta-x", nil, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("estado = %d", rec.Code)
	}
	respuesta := decodificarMapa(t, rec)
	detalle, _ := respuesta["detalle"].(map[string]any)
	if respuesta["codigo"] != "solicitud_invalida" || detalle["campo"] != "id" || detalle["motivo"] != "no es válido" {
		t.Fatalf("respuesta = %v", respuesta)
	}
}

func TestRutaConYSinBarraFinal(t *testing.T) {
	manejador := Router(&servicioFalso{}, Opciones{})
	for _, ruta := range []string{"/rutas", "/rutas/"} {
		rec := peticion(manejador, http.MethodGet, ruta, nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", ruta, rec.Code)
		}
	}
	for _, ruta := range []string{"/rutas", "/rutas/"} {
		rec := peticion(manejador, http.MethodPost, ruta, cuerpoCreacion(), nil)
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST %s = %d: %s", ruta, rec.Code, rec.Body.String())
		}
	}
}

func TestRecuperarPanico(t *testing.T) {
	servicio := &servicioFalso{obtener: func(context.Context, string) (domain.Ruta, error) {
		panic("fallo inesperado")
	}}
	rec := peticion(Router(servicio, Opciones{}), http.MethodGet, "/rutas/ruta-x", nil, nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("estado = %d", rec.Code)
	}
	if respuesta := decodificarMapa(t, rec); respuesta["codigo"] != "error_interno" {
		t.Fatalf("codigo = %v", respuesta["codigo"])
	}
}

func TestRutasDesconocidasMantienenFormato(t *testing.T) {
	manejador := Router(&servicioFalso{}, Opciones{})

	rec := peticion(manejador, http.MethodGet, "/nada", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("estado = %d", rec.Code)
	}
	if respuesta := decodificarMapa(t, rec); respuesta["codigo"] != "no_encontrada" {
		t.Fatalf("codigo = %v", respuesta["codigo"])
	}

	rec = peticion(manejador, http.MethodPut, "/health", nil, nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("estado = %d", rec.Code)
	}
	if respuesta := decodificarMapa(t, rec); respuesta["codigo"] != "solicitud_invalida" {
		t.Fatalf("codigo = %v", respuesta["codigo"])
	}
}

func TestSecretoGatewayProtegeElRouter(t *testing.T) {
	manejador := Router(&servicioFalso{}, Opciones{GatewaySecret: "secreto"})

	if rec := peticion(manejador, http.MethodGet, "/health", nil, nil); rec.Code != http.StatusOK {
		t.Fatalf("health sin secreto = %d", rec.Code)
	}
	if rec := peticion(manejador, http.MethodGet, "/rutas", nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("rutas sin secreto = %d", rec.Code)
	}
	if rec := peticion(manejador, http.MethodGet, "/rutas", nil, map[string]string{"X-Gateway-Secret": "otro"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("rutas con secreto incorrecto = %d", rec.Code)
	}
	if rec := peticion(manejador, http.MethodGet, "/rutas", nil, map[string]string{"X-Gateway-Secret": "secreto"}); rec.Code != http.StatusOK {
		t.Fatalf("rutas con secreto = %d", rec.Code)
	}

	preflight := httptest.NewRequest(http.MethodOptions, "/rutas", nil)
	preflight.Header.Set("Origin", "http://127.0.0.1:8090")
	preflight.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, preflight)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight sin secreto = %d", rec.Code)
	}
}

func TestSanitizarParaLog(t *testing.T) {
	if obtenido := sanitizarParaLog("linea\ncon\tcontrol"); strings.ContainsAny(obtenido, "\n\t") {
		t.Fatalf("quedaron controles: %q", obtenido)
	}
	if obtenido := sanitizarParaLog(strings.Repeat("a", 300)); len(obtenido) != 259 {
		t.Fatalf("largo = %d", len(obtenido))
	}
}

func TestServicioFalsoCumpleElPuerto(t *testing.T) {
	var _ app.ServicioRutas = (*servicioFalso)(nil)
}

func TestMapearErrorDependenciasDelGenerador(t *testing.T) {
	if estado, cuerpo := mapearError(app.ErrSinRutaVial, ""); estado != http.StatusUnprocessableEntity || cuerpo.Codigo != "ruta_vial_no_encontrada" {
		t.Fatalf("sin ruta vial: %d %+v", estado, cuerpo)
	}
	if estado, cuerpo := mapearError(app.ErrDependenciaNoDisponible, ""); estado != http.StatusServiceUnavailable || cuerpo.Codigo != "dependencia_no_disponible" {
		t.Fatalf("dependencia: %d %+v", estado, cuerpo)
	}
	if estado, _ := mapearError(errors.New("otro"), ""); estado != http.StatusInternalServerError {
		t.Fatalf("error interno: %d", estado)
	}
}
