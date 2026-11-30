// Package http exposes the CRUD HTTP adapter.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

const nombreServicio = "rutas-crud"

// NuevoRouter arma el router mínimo del servicio. Por ahora solo publica la
// comprobación de salud.
func NuevoRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/health", salud)
	return r
}

func salud(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"service": nombreServicio,
		"status":  "ok",
	})
}

// NuevoServidor fija los plazos acordados para el servicio HTTP.
func NuevoServidor(direccion string, manejador http.Handler) *http.Server {
	return &http.Server{
		Addr:              direccion,
		Handler:           manejador,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// Servir arranca el servidor y lo apaga de forma ordenada cuando el contexto
// se cancela. El cierre tiene un plazo propio para no bloquear la salida.
func Servir(ctx context.Context, direccion string, manejador http.Handler) error {
	servidor := NuevoServidor(direccion, manejador)
	errores := make(chan error, 1)
	go func() {
		errores <- servidor.ListenAndServe()
	}()
	log.Printf("rutas-crud listening on %s", direccion)

	select {
	case err := <-errores:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		cierre, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()
		return servidor.Shutdown(cierre)
	}
}
