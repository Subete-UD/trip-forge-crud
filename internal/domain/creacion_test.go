package domain

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"
)

func entradaValida(ahora time.Time) CrearRuta {
	return CrearRuta{
		ConductorID: "usr-12",
		Origen: Lugar{
			Nombre: "Chapinero",
			Punto: Punto{
				Type:        TipoPunto,
				Coordinates: []float64{-74.0645, 4.6486},
			},
		},
		Destino: Lugar{
			Nombre: "Universidad",
			Punto: Punto{
				Type:        TipoPunto,
				Coordinates: []float64{-74.0415, 4.7012},
			},
		},
		Trazado: LineString{
			Type: TipoLineString,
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

func TestValidarCreacion(t *testing.T) {
	ahora := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

	casos := []struct {
		nombre    string
		modificar func(*CrearRuta)
		campo     string
	}{
		{"válida", func(*CrearRuta) {}, ""},
		{"un cupo", func(c *CrearRuta) { c.CuposTotales = 1 }, ""},
		{"seis cupos", func(c *CrearRuta) { c.CuposTotales = 6 }, ""},
		{"precio cero", func(c *CrearRuta) { c.PrecioTotal = 0 }, ""},
		{"conductor vacío", func(c *CrearRuta) { c.ConductorID = "   " }, "conductorId"},
		{"cupos cero", func(c *CrearRuta) { c.CuposTotales = 0 }, "cuposTotales"},
		{"siete cupos", func(c *CrearRuta) { c.CuposTotales = 7 }, "cuposTotales"},
		{"precio negativo", func(c *CrearRuta) { c.PrecioTotal = -1 }, "precioTotal"},
		{"salida en el pasado", func(c *CrearRuta) { c.Salida = ahora.Add(-time.Minute) }, "salida"},
		{"salida igual al instante actual", func(c *CrearRuta) { c.Salida = ahora }, "salida"},
		{"salida cero", func(c *CrearRuta) { c.Salida = time.Time{} }, "salida"},
		{"trazado de un punto", func(c *CrearRuta) {
			c.Trazado.Coordinates = c.Trazado.Coordinates[:1]
		}, "trazado.coordinates"},
		{"trazado sin coordenadas", func(c *CrearRuta) { c.Trazado.Coordinates = nil }, "trazado.coordinates"},
		{"trazado con tipo equivocado", func(c *CrearRuta) { c.Trazado.Type = TipoPunto }, "trazado"},
		{"punto de origen con tipo equivocado", func(c *CrearRuta) {
			c.Origen.Punto.Type = TipoLineString
		}, "origen.punto.type"},
		{"origen sin nombre", func(c *CrearRuta) { c.Origen.Nombre = "" }, "origen.nombre"},
		{"destino sin nombre", func(c *CrearRuta) { c.Destino.Nombre = " " }, "destino.nombre"},
		{"longitud fuera de rango", func(c *CrearRuta) {
			c.Origen.Punto.Coordinates = []float64{180.5, 4.6486}
		}, "origen.punto.coordinates"},
		{"latitud fuera de rango", func(c *CrearRuta) {
			c.Destino.Punto.Coordinates = []float64{-74.0415, -90.1}
		}, "destino.punto.coordinates"},
		{"longitud NaN", func(c *CrearRuta) {
			c.Origen.Punto.Coordinates = []float64{math.NaN(), 4.6486}
		}, "origen.punto.coordinates"},
		{"latitud infinita", func(c *CrearRuta) {
			c.Destino.Punto.Coordinates = []float64{-74.0415, math.Inf(1)}
		}, "destino.punto.coordinates"},
		{"posición del trazado fuera de rango", func(c *CrearRuta) {
			c.Trazado.Coordinates[1] = []float64{-74.06, 91}
		}, "trazado.coordinates[1]"},
		{"coordenada NaN en el trazado", func(c *CrearRuta) {
			c.Trazado.Coordinates[1] = []float64{math.NaN(), 4.6650}
		}, "trazado.coordinates[1]"},
		{"coordenadas incompletas", func(c *CrearRuta) {
			c.Origen.Punto.Coordinates = []float64{-74.0645}
		}, "origen.punto.coordinates"},
		{"coordenadas con longitud extra", func(c *CrearRuta) {
			c.Destino.Punto.Coordinates = []float64{-74.0415, 4.7012, 0}
		}, "destino.punto.coordinates"},
		// MongoDB rechaza al indexar (2dsphere) un LineString cuyos vértices son todos iguales:
		// sin esta regla era un 500.
		{"trazado con dos vértices iguales", func(c *CrearRuta) {
			c.Trazado.Coordinates = [][]float64{{-74.06, 4.64}, {-74.06, 4.64}}
		}, "trazado.coordinates"},
		{"trazado con tres vértices iguales", func(c *CrearRuta) {
			c.Trazado.Coordinates = [][]float64{{-74.06, 4.64}, {-74.06, 4.64}, {-74.06, 4.64}}
		}, "trazado.coordinates"},
		{"trazado con un vértice repetido entre puntos distintos", func(c *CrearRuta) {
			c.Trazado.Coordinates = [][]float64{{-74.0645, 4.6486}, {-74.06, 4.665}, {-74.06, 4.665}, {-74.0415, 4.7012}}
		}, ""},
		{"trazado que vuelve a un punto anterior", func(c *CrearRuta) {
			c.Trazado.Coordinates = [][]float64{{-74.0645, 4.6486}, {-74.06, 4.665}, {-74.0645, 4.6486}}
		}, ""},
		{"nombre de origen de 200 caracteres", func(c *CrearRuta) { c.Origen.Nombre = strings.Repeat("ñ", NombreMaximo) }, ""},
		{"nombre de origen de 201 caracteres", func(c *CrearRuta) { c.Origen.Nombre = strings.Repeat("x", NombreMaximo+1) }, "origen.nombre"},
		{"nombre de destino enorme", func(c *CrearRuta) { c.Destino.Nombre = strings.Repeat("x", 200000) }, "destino.nombre"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			entrada := entradaValida(ahora)
			caso.modificar(&entrada)

			err := entrada.Validar(ahora)
			if caso.campo == "" {
				if err != nil {
					t.Fatalf("se esperaba una entrada válida, se obtuvo %v", err)
				}
				return
			}
			var validacion *ErrorValidacion
			if !errors.As(err, &validacion) {
				t.Fatalf("se esperaba *ErrorValidacion, se obtuvo %v", err)
			}
			if validacion.Campo != caso.campo {
				t.Fatalf("campo = %q, se esperaba %q (motivo %q)", validacion.Campo, caso.campo, validacion.Motivo)
			}
			if validacion.Motivo == "" {
				t.Fatal("el error de validación debe explicar el motivo")
			}
		})
	}
}

func TestNuevaAsignaIdentificadorYDisponibilidad(t *testing.T) {
	ahora := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	entrada := entradaValida(ahora)
	entrada.CuposTotales = 6

	ruta, err := Nueva(entrada, ahora)
	if err != nil {
		t.Fatalf("Nueva() devolvió error: %v", err)
	}

	if !regexp.MustCompile(`^ruta-[0-9a-f]{16}$`).MatchString(ruta.ID) {
		t.Fatalf("identificador fuera del contrato: %q", ruta.ID)
	}
	if ruta.CuposDisponibles != 6 || ruta.CuposTotales != 6 {
		t.Fatalf("cupos = %d/%d, se esperaba 6/6", ruta.CuposDisponibles, ruta.CuposTotales)
	}
	if ruta.Estado != Abierta {
		t.Fatalf("estado = %q, se esperaba %q", ruta.Estado, Abierta)
	}

	otra, err := Nueva(entrada, ahora)
	if err != nil {
		t.Fatalf("Nueva() devolvió error: %v", err)
	}
	if otra.ID == ruta.ID {
		t.Fatal("dos rutas no pueden compartir identificador")
	}
}

func TestNuevaNormalizaSalidaUTC(t *testing.T) {
	ahora := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	zona := time.FixedZone("COT", -5*60*60)
	salidaLocal := time.Date(2026, 11, 21, 6, 30, 0, 0, zona)

	entrada := entradaValida(ahora)
	entrada.Salida = salidaLocal
	entrada.ConductorID = "  usr-12  "

	ruta, err := Nueva(entrada, ahora)
	if err != nil {
		t.Fatalf("Nueva() devolvió error: %v", err)
	}
	if ruta.Salida.Location() != time.UTC {
		t.Fatalf("la salida quedó en %v, se esperaba UTC", ruta.Salida.Location())
	}
	if !ruta.Salida.Equal(salidaLocal) {
		t.Fatalf("la salida cambió de instante: %v != %v", ruta.Salida, salidaLocal)
	}
	if ruta.ConductorID != "usr-12" {
		t.Fatalf("conductorId = %q, se esperaba normalizado", ruta.ConductorID)
	}
}

func TestValidarPunto(t *testing.T) {
	valido := Punto{Type: TipoPunto, Coordinates: []float64{-74.0645, 4.6486}}
	if err := ValidarPunto("origen", valido); err != nil {
		t.Fatalf("punto válido: %v", err)
	}

	conTipoErroneo := Punto{Type: TipoLineString, Coordinates: []float64{-74.0645, 4.6486}}
	var validacion *ErrorValidacion
	if err := ValidarPunto("origen", conTipoErroneo); !errors.As(err, &validacion) || validacion.Campo != "origen.type" {
		t.Fatalf("tipo erróneo: %v", err)
	}

	conCoordenadaInvalida := Punto{Type: TipoPunto, Coordinates: []float64{-190, 4.6486}}
	if err := ValidarPunto("origen", conCoordenadaInvalida); !errors.As(err, &validacion) || validacion.Campo != "origen.coordinates" {
		t.Fatalf("coordenada inválida: %v", err)
	}
}
