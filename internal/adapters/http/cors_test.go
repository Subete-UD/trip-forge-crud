package http

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestCORSPreflightPermitido(t *testing.T) {
	manejador := cors([]string{"http://a:1"})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("el preflight no debe llegar al siguiente manejador")
	}))

	peticion := httptest.NewRequest(http.MethodOptions, "/rutas", nil)
	peticion.Header.Set("Origin", "http://a:1")
	peticion.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, peticion)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("estado = %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://a:1" {
		t.Fatalf("Allow-Origin = %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "PATCH") {
		t.Fatalf("Allow-Methods = %q", rec.Header().Get("Access-Control-Allow-Methods"))
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "X-Gateway-Secret") {
		t.Fatalf("Allow-Headers = %q", rec.Header().Get("Access-Control-Allow-Headers"))
	}
}

func TestCORSSolicitudPermitidaExponeCabeceras(t *testing.T) {
	manejador := cors([]string{"http://a:1"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "/rutas/ruta-1")
		w.WriteHeader(http.StatusCreated)
	}))

	peticion := httptest.NewRequest(http.MethodPost, "/rutas", nil)
	peticion.Header.Set("Origin", "http://a:1")
	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, peticion)

	if rec.Code != http.StatusCreated {
		t.Fatalf("estado = %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://a:1" {
		t.Fatalf("Allow-Origin = %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if exposicion := rec.Header().Get("Access-Control-Expose-Headers"); !strings.Contains(exposicion, "Location") || !strings.Contains(exposicion, "X-Request-Id") {
		t.Fatalf("Expose-Headers = %q", exposicion)
	}
}

func TestCORSRechazaPreflightDeOrigenDesconocido(t *testing.T) {
	manejador := cors([]string{"http://a:1"})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("el preflight rechazado no debe continuar")
	}))

	peticion := httptest.NewRequest(http.MethodOptions, "/rutas", nil)
	peticion.Header.Set("Origin", "http://otro:1")
	peticion.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, peticion)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("estado = %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("no debe autorizar: %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCORSSolicitudDeOrigenDesconocidoNoSeBloquea(t *testing.T) {
	manejador := cors([]string{"http://a:1"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	peticion := httptest.NewRequest(http.MethodGet, "/rutas", nil)
	peticion.Header.Set("Origin", "http://otro:1")
	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, peticion)

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("no debe autorizar: %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCORSSinOrigenMantieneVarySinAutorizacion(t *testing.T) {
	manejador := cors(nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/rutas", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Vary"), "Origin") {
		t.Fatalf("Vary = %q", rec.Header().Get("Vary"))
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("no debe autorizar sin Origin")
	}
}

func TestCORSComodinNoSeAcepta(t *testing.T) {
	permitidos := normalizarOrigenes([]string{"*", " http://a:1/ "})
	esperados := []string{"http://a:1"}
	if !reflect.DeepEqual(permitidos, esperados) {
		t.Fatalf("orígenes = %v", permitidos)
	}

	manejador := cors([]string{"*"})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("el comodín no debe autorizar")
	}))
	peticion := httptest.NewRequest(http.MethodOptions, "/rutas", nil)
	peticion.Header.Set("Origin", "*")
	peticion.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, peticion)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("estado = %d", rec.Code)
	}
}

func TestOrigenesCORSPorDefecto(t *testing.T) {
	permitidos := normalizarOrigenes(nil)
	esperados := []string{"http://127.0.0.1:8090", "http://localhost:8090"}
	if !reflect.DeepEqual(permitidos, esperados) {
		t.Fatalf("orígenes = %v", permitidos)
	}
}

func TestOrigenesCORSNormalizaLista(t *testing.T) {
	permitidos := normalizarOrigenes([]string{" http://a:1/ ", "", "http://b:2"})
	esperados := []string{"http://a:1", "http://b:2"}
	if !reflect.DeepEqual(permitidos, esperados) {
		t.Fatalf("orígenes = %v", permitidos)
	}
}

func TestRouterRutasPermiteSwagger(t *testing.T) {
	manejador := Router(&servicioFalso{}, Opciones{})
	peticion := httptest.NewRequest(http.MethodOptions, "/rutas", nil)
	peticion.Header.Set("Origin", "http://127.0.0.1:8090")
	peticion.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	manejador.ServeHTTP(rec, peticion)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("estado = %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://127.0.0.1:8090" {
		t.Fatalf("Allow-Origin = %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
