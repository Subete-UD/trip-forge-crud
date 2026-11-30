package http

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSalud(t *testing.T) {
	rec := httptest.NewRecorder()
	peticion := httptest.NewRequest(http.MethodGet, "/health", nil)

	NuevoRouter().ServeHTTP(rec, peticion)

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d", rec.Code)
	}
	if tipo := rec.Header().Get("Content-Type"); tipo != "application/json" {
		t.Fatalf("Content-Type = %q", tipo)
	}
	var cuerpo map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("decodificar la respuesta: %v", err)
	}
	if cuerpo["status"] != "ok" {
		t.Fatalf("status = %q", cuerpo["status"])
	}
	if cuerpo["service"] != "rutas-crud" {
		t.Fatalf("service = %q", cuerpo["service"])
	}
}

func TestNuevoServidorConfiguraTiempos(t *testing.T) {
	servidor := NuevoServidor("127.0.0.1:0", NuevoRouter())

	if servidor.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("ReadHeaderTimeout = %v", servidor.ReadHeaderTimeout)
	}
	if servidor.ReadTimeout != 15*time.Second {
		t.Fatalf("ReadTimeout = %v", servidor.ReadTimeout)
	}
	if servidor.WriteTimeout != 15*time.Second {
		t.Fatalf("WriteTimeout = %v", servidor.WriteTimeout)
	}
	if servidor.IdleTimeout != 60*time.Second {
		t.Fatalf("IdleTimeout = %v", servidor.IdleTimeout)
	}
}

func TestServirSeApagaConElContexto(t *testing.T) {
	direccion := direccionLibre(t)
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	terminado := make(chan error, 1)
	go func() {
		terminado <- Servir(ctx, direccion, NuevoRouter())
	}()

	esperarSalud(t, "http://"+direccion+"/health")
	cancelar()

	select {
	case err := <-terminado:
		if err != nil {
			t.Fatalf("Servir() devolvió error: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("el servidor no terminó tras cancelar el contexto")
	}
}

func direccionLibre(t *testing.T) string {
	t.Helper()
	escucha, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("buscar un puerto libre: %v", err)
	}
	direccion := escucha.Addr().String()
	if err := escucha.Close(); err != nil {
		t.Fatalf("liberar el puerto: %v", err)
	}
	return direccion
}

func esperarSalud(t *testing.T, url string) {
	t.Helper()
	cliente := &http.Client{Timeout: 500 * time.Millisecond}
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) {
		respuesta, err := cliente.Get(url)
		if err == nil {
			respuesta.Body.Close()
			if respuesta.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("el servidor no respondió en %s", url)
}
