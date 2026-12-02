package mid

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

var (
	puntoOrigen  = domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0645, 4.6486}}
	puntoDestino = domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0415, 4.7012}}
)

const trazadoValido = `{"type":"LineString","coordinates":[[-74.0645,4.6486],[-74.0415,4.7012]]}`

func TestGenerarPorGatewayRenuevaTokenYReutilizaElNuevo(t *testing.T) {
	var emitidos, trazados atomic.Int32
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("X-Gateway-Secret") != "" {
			t.Errorf("petición incorrecta al gateway: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.URL.Path {
		case "/token":
			if err := r.ParseForm(); err != nil {
				t.Errorf("formulario inválido: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			for nombre, valor := range map[string]string{
				"grant_type": "client_credentials", "client_id": "rutas-crud",
				"client_secret": "credencial-de-prueba", "scope": "rutas:trazados",
			} {
				if r.Form.Get(nombre) != valor {
					t.Errorf("valor incorrecto de %s", nombre)
				}
			}
			fmt.Fprintf(w, `{"access_token":"token-%d","expires_in":300}`, emitidos.Add(1))
		case "/rutas-mid/interno/trazados":
			llamada := trazados.Add(1)
			esperado := "Bearer token-2"
			if llamada == 1 {
				esperado = "Bearer token-1"
			}
			if r.Header.Get("Authorization") != esperado || r.Header.Get(cabeceraRequestID) != "trazado-123" {
				t.Errorf("cabeceras incorrectas en la llamada %d", llamada)
			}
			var puntos map[string]domain.Punto
			if err := json.NewDecoder(r.Body).Decode(&puntos); err != nil || len(puntos) != 2 {
				t.Errorf("cuerpo incorrecto en la llamada %d: %v", llamada, err)
			}
			switch llamada {
			case 1:
				w.WriteHeader(http.StatusUnauthorized)
			case 2:
				fmt.Fprint(w, trazadoValido)
			default:
				w.WriteHeader(http.StatusUnprocessableEntity)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer gateway.Close()

	generador, err := NuevoConGateway(gateway.URL+"/", "rutas-crud", "credencial-de-prueba", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx := app.ConRequestID(context.Background(), "trazado-123")
	if _, err := generador.Generar(ctx, puntoOrigen, puntoDestino); err != nil {
		t.Fatal(err)
	}
	if _, err := generador.Generar(ctx, puntoOrigen, puntoDestino); !errors.Is(err, app.ErrSinRutaVial) {
		t.Fatalf("se esperaba ErrSinRutaVial, se obtuvo %v", err)
	}
	if emitidos.Load() != 2 || trazados.Load() != 3 {
		t.Fatalf("peticiones al gateway: token=%d, trazado=%d", emitidos.Load(), trazados.Load())
	}
}

func servidorGateway(t *testing.T, trazados http.Handler) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			fmt.Fprint(w, `{"access_token":"token-de-prueba","expires_in":300}`)
		case "/rutas-mid/interno/trazados":
			if r.Header.Get("Authorization") != "Bearer token-de-prueba" || r.Header.Get("X-Gateway-Secret") != "" {
				t.Error("la llamada al gateway debe usar el JWT de servicio")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			trazados.ServeHTTP(w, r)
		default:
			t.Errorf("ruta inesperada del gateway: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
}

func TestGenerarExitoso(t *testing.T) {
	var recibido struct {
		Origen  domain.Punto `json:"origen"`
		Destino domain.Punto `json:"destino"`
	}
	servidor := servidorGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/rutas-mid/interno/trazados" {
			t.Fatalf("petición inesperada: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Authorization") != "Bearer token-de-prueba" {
			t.Fatalf("falta el token del gateway")
		}
		if r.Header.Get(cabeceraRequestID) != "solicitud-123" {
			t.Fatalf("request id = %q", r.Header.Get(cabeceraRequestID))
		}
		if err := json.NewDecoder(r.Body).Decode(&recibido); err != nil {
			t.Fatalf("leer el cuerpo: %v", err)
		}
		fmt.Fprint(w, trazadoValido)
	}))
	defer servidor.Close()

	generador, err := NuevoConGateway(servidor.URL, "rutas-crud", "credencial-de-prueba", time.Second)
	if err != nil {
		t.Fatalf("NuevoConGateway() devolvió error: %v", err)
	}
	ctx := app.ConRequestID(context.Background(), "solicitud-123")

	trazado, err := generador.Generar(ctx, puntoOrigen, puntoDestino)
	if err != nil {
		t.Fatalf("Generar() devolvió error: %v", err)
	}
	if trazado.Type != domain.TipoLineString || len(trazado.Coordinates) != 2 {
		t.Fatalf("trazado inesperado: %+v", trazado)
	}
	if recibido.Origen.Coordinates[0] != -74.0645 || recibido.Destino.Coordinates[1] != 4.7012 {
		t.Fatalf("cuerpo inesperado: %+v", recibido)
	}
}

func TestGenerarSinSecretoNoEnviaCabecera(t *testing.T) {
	servidor := servidorGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Gateway-Secret") != "" {
			t.Fatalf("no debe enviar secreto: %q", r.Header.Get("X-Gateway-Secret"))
		}
		fmt.Fprint(w, trazadoValido)
	}))
	defer servidor.Close()

	generador, err := NuevoConGateway(servidor.URL, "rutas-crud", "credencial-de-prueba", time.Second)
	if err != nil {
		t.Fatalf("NuevoConGateway() devolvió error: %v", err)
	}
	if _, err := generador.Generar(context.Background(), puntoOrigen, puntoDestino); err != nil {
		t.Fatalf("Generar() devolvió error: %v", err)
	}
}

func TestGenerarSinRutaVial(t *testing.T) {
	servidor := servidorGateway(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}))
	defer servidor.Close()

	generador, _ := NuevoConGateway(servidor.URL, "rutas-crud", "credencial-de-prueba", time.Second)
	_, err := generador.Generar(context.Background(), puntoOrigen, puntoDestino)
	if !errors.Is(err, app.ErrSinRutaVial) {
		t.Fatalf("se esperaba ErrSinRutaVial, se obtuvo %v", err)
	}
}

func TestGenerarDependenciaNoDisponible(t *testing.T) {
	servidor := servidorGateway(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer servidor.Close()

	generador, _ := NuevoConGateway(servidor.URL, "rutas-crud", "credencial-de-prueba", time.Second)
	_, err := generador.Generar(context.Background(), puntoOrigen, puntoDestino)
	if !errors.Is(err, app.ErrDependenciaNoDisponible) {
		t.Fatalf("se esperaba ErrDependenciaNoDisponible, se obtuvo %v", err)
	}
}

func TestGenerarTimeout(t *testing.T) {
	servidor := servidorGateway(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		fmt.Fprint(w, trazadoValido)
	}))
	defer servidor.Close()

	generador, _ := NuevoConGateway(servidor.URL, "rutas-crud", "credencial-de-prueba", 20*time.Millisecond)
	_, err := generador.Generar(context.Background(), puntoOrigen, puntoDestino)
	if !errors.Is(err, app.ErrDependenciaNoDisponible) {
		t.Fatalf("se esperaba ErrDependenciaNoDisponible, se obtuvo %v", err)
	}
}

func TestGenerarTrazadoInvalido(t *testing.T) {
	casos := []string{
		`{"type":"LineString","coordinates":[[-74.0645,4.6486]]}`,
		`{"type":"Point","coordinates":[-74.0645,4.6486]}`,
		`{"type":"LineString","coordinates":[[-190,4.6486],[-74.0415,4.7012]]}`,
		`{"type":"LineString","coordinates":[[-74.0645,4.6486]}`,
	}
	for _, cuerpo := range casos {
		t.Run(cuerpo, func(t *testing.T) {
			servidor := servidorGateway(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, cuerpo)
			}))
			defer servidor.Close()

			generador, _ := NuevoConGateway(servidor.URL, "rutas-crud", "credencial-de-prueba", time.Second)
			_, err := generador.Generar(context.Background(), puntoOrigen, puntoDestino)
			if !errors.Is(err, app.ErrDependenciaNoDisponible) {
				t.Fatalf("se esperaba ErrDependenciaNoDisponible, se obtuvo %v", err)
			}
		})
	}
}

func TestGenerarRechazaRedirecciones(t *testing.T) {
	var llamadasDestino int
	destino := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		llamadasDestino++
		fmt.Fprint(w, trazadoValido)
	}))
	defer destino.Close()

	origen := servidorGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destino.URL, http.StatusTemporaryRedirect)
	}))
	defer origen.Close()

	generador, _ := NuevoConGateway(origen.URL, "rutas-crud", "credencial-de-prueba", time.Second)
	_, err := generador.Generar(context.Background(), puntoOrigen, puntoDestino)
	if !errors.Is(err, app.ErrDependenciaNoDisponible) {
		t.Fatalf("se esperaba ErrDependenciaNoDisponible, se obtuvo %v", err)
	}
	if llamadasDestino != 0 {
		t.Fatalf("siguió la redirección %d veces", llamadasDestino)
	}
}

func TestGenerarRespuestaDemasiadoGrande(t *testing.T) {
	servidor := servidorGateway(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, strings.Repeat("a", maxRespuesta+1))
	}))
	defer servidor.Close()

	generador, _ := NuevoConGateway(servidor.URL, "rutas-crud", "credencial-de-prueba", time.Second)
	_, err := generador.Generar(context.Background(), puntoOrigen, puntoDestino)
	if !errors.Is(err, app.ErrDependenciaNoDisponible) {
		t.Fatalf("se esperaba ErrDependenciaNoDisponible, se obtuvo %v", err)
	}
}

func TestNuevoValidaURLYPlazo(t *testing.T) {
	casos := []struct {
		nombre string
		url    string
		plazo  time.Duration
	}{
		{"esquema inválido", "ftp://mid", time.Second},
		{"sin esquema", "mid:8082", time.Second},
		{"sin host", "http://", time.Second},
		{"con consulta", "http://mid:8082?x=1", time.Second},
		{"con fragmento", "http://mid:8082#x", time.Second},
		{"plazo cero", "http://mid:8082", 0},
		{"plazo negativo", "http://mid:8082", -time.Second},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if _, err := NuevoConGateway(caso.url, "rutas-crud", "credencial-de-prueba", caso.plazo); err == nil {
				t.Fatalf("se esperaba error para %q", caso.url)
			}
		})
	}

	generador, err := NuevoConGateway("http://mid:8082/", "rutas-crud", "credencial-de-prueba", time.Second)
	if err != nil {
		t.Fatalf("NuevoConGateway() devolvió error: %v", err)
	}
	if generador.url != "http://mid:8082/rutas-mid/interno/trazados" {
		t.Fatalf("url = %q", generador.url)
	}
}
