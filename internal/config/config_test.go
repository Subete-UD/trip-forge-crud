package config

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func limpiarEntorno(t *testing.T) {
	t.Helper()
	for _, nombre := range []string{
		"HTTP_ADDR",
		"MONGODB_URI",
		"MONGODB_DB",
		"MID_URL",
		"MID_TIMEOUT_MS",
		"GATEWAY_SECRET",
		"CORS_ORIGINS",
	} {
		t.Setenv(nombre, "")
	}
}

func TestLeerUsaValoresPorDefecto(t *testing.T) {
	limpiarEntorno(t)

	cfg := Leer()

	if cfg.HTTPAddr != "127.0.0.1:8081" {
		t.Fatalf("HTTP_ADDR = %q", cfg.HTTPAddr)
	}
	if cfg.MongoDBURI != "mongodb://127.0.0.1:27017" {
		t.Fatalf("MONGODB_URI = %q", cfg.MongoDBURI)
	}
	if cfg.MongoDBDB != "trip_forge" {
		t.Fatalf("MONGODB_DB = %q", cfg.MongoDBDB)
	}
	if cfg.MIDURL != "http://127.0.0.1:8082" {
		t.Fatalf("MID_URL = %q", cfg.MIDURL)
	}
	if cfg.MIDTimeout != 5*time.Second {
		t.Fatalf("MID_TIMEOUT_MS = %v", cfg.MIDTimeout)
	}
	if cfg.GatewaySecret != "" {
		t.Fatalf("GATEWAY_SECRET = %q", cfg.GatewaySecret)
	}
	esperados := []string{"http://127.0.0.1:8090", "http://localhost:8090"}
	if !reflect.DeepEqual(cfg.CORSOrigins, esperados) {
		t.Fatalf("CORS_ORIGINS = %v", cfg.CORSOrigins)
	}
}

func TestLeerTomaElEntorno(t *testing.T) {
	limpiarEntorno(t)
	t.Setenv("HTTP_ADDR", "  :9000  ")
	t.Setenv("MONGODB_URI", "mongodb://mongo:27017")
	t.Setenv("MONGODB_DB", "rutas")
	t.Setenv("MID_URL", "http://mid:8082/")
	t.Setenv("MID_TIMEOUT_MS", "2500")
	t.Setenv("GATEWAY_SECRET", "  secreto  ")
	t.Setenv("CORS_ORIGINS", "http://a:1/, http://b:2")

	cfg := Leer()

	if cfg.HTTPAddr != ":9000" {
		t.Fatalf("HTTP_ADDR = %q", cfg.HTTPAddr)
	}
	if cfg.MongoDBURI != "mongodb://mongo:27017" || cfg.MongoDBDB != "rutas" {
		t.Fatalf("MongoDB = %q / %q", cfg.MongoDBURI, cfg.MongoDBDB)
	}
	if cfg.MIDURL != "http://mid:8082/" {
		t.Fatalf("MID_URL = %q", cfg.MIDURL)
	}
	if cfg.MIDTimeout != 2500*time.Millisecond {
		t.Fatalf("MID_TIMEOUT_MS = %v", cfg.MIDTimeout)
	}
	if cfg.GatewaySecret != "secreto" {
		t.Fatalf("GATEWAY_SECRET = %q", cfg.GatewaySecret)
	}
	if !reflect.DeepEqual(cfg.CORSOrigins, []string{"http://a:1", "http://b:2"}) {
		t.Fatalf("CORS_ORIGINS = %v", cfg.CORSOrigins)
	}
}

func TestPlazoMIDInvalidoVuelveAlDefecto(t *testing.T) {
	for _, crudo := range []string{"abc", "0", "-5", " ", "1.5"} {
		t.Run(crudo, func(t *testing.T) {
			limpiarEntorno(t)
			t.Setenv("MID_TIMEOUT_MS", crudo)
			if cfg := Leer(); cfg.MIDTimeout != 5*time.Second {
				t.Fatalf("MID_TIMEOUT_MS = %q produjo %v", crudo, cfg.MIDTimeout)
			}
		})
	}
}

func TestOrigenesCORSDescartaComodinYVacios(t *testing.T) {
	limpiarEntorno(t)
	t.Setenv("CORS_ORIGINS", " * , ,http://a:1/ , http://b:2 ")
	cfg := Leer()
	if !reflect.DeepEqual(cfg.CORSOrigins, []string{"http://a:1", "http://b:2"}) {
		t.Fatalf("CORS_ORIGINS = %v", cfg.CORSOrigins)
	}
}

func TestOrigenesCORSSoloComodinVuelveAlDefecto(t *testing.T) {
	limpiarEntorno(t)
	t.Setenv("CORS_ORIGINS", "*,,")
	cfg := Leer()
	esperados := []string{"http://127.0.0.1:8090", "http://localhost:8090"}
	if !reflect.DeepEqual(cfg.CORSOrigins, esperados) {
		t.Fatalf("CORS_ORIGINS = %v", cfg.CORSOrigins)
	}
}

// Sin GATEWAY_SECRET el CRUD no exige la cabecera del gateway y acepta cualquier
// X-Usuario-Id: sirve para desarrollo local, pero arrancar así sin saberlo deja el servicio
// abierto, así que se avisa en el log de arranque.
func TestAdvertenciasAvisaCuandoFaltaElSecretoDelGateway(t *testing.T) {
	limpiarEntorno(t)
	cfg := Leer()
	avisos := cfg.Advertencias()
	if len(avisos) != 1 || !strings.Contains(avisos[0], "GATEWAY_SECRET") {
		t.Fatalf("advertencias = %q, se esperaba un aviso sobre GATEWAY_SECRET", avisos)
	}

	t.Setenv("GATEWAY_SECRET", "secreto")
	if avisos := Leer().Advertencias(); len(avisos) != 0 {
		t.Fatalf("con el secreto definido no debía haber avisos: %q", avisos)
	}
}
