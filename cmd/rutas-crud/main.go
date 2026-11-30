package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Subete-UD/trip-forge-crud/internal/adapters/http"
	"github.com/Subete-UD/trip-forge-crud/internal/config"
)

func main() {
	if err := ejecutar(); err != nil {
		log.Fatalf("rutas-crud: %v", err)
	}
}

func ejecutar() error {
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()

	cfg := config.Leer()
	return http.Servir(ctx, cfg.HTTPAddr, http.NuevoRouter())
}
