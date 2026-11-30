package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/adapters/mongo"
	"github.com/Subete-UD/trip-forge-crud/internal/app"
	"github.com/Subete-UD/trip-forge-crud/internal/config"
	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

var _ app.AlmacenSemilla = (*mongo.Repositorio)(nil)

func main() {
	if err := ejecutar(); err != nil {
		log.Fatalf("seed: %v", err)
	}
}

func ejecutar() error {
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()

	cfg := config.Leer()
	repositorio, err := mongo.Abrir(ctx, cfg.MongoDBURI, cfg.MongoDBDB)
	if err != nil {
		return err
	}
	defer func() {
		cierre, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := repositorio.Desconectar(cierre); err != nil {
			log.Printf("seed: cerrar mongodb: %v", err)
		}
	}()

	if err := repositorio.AsegurarIndices(ctx); err != nil {
		return err
	}

	semilla := construirSemilla(time.Now())
	forzar := strings.TrimSpace(os.Getenv("SEED_FORCE")) == "1"
	if err := sembrar(ctx, repositorio, semilla, forzar); err != nil {
		return err
	}
	imprimirResumen(cfg.MongoDBDB, semilla)
	fmt.Printf("seed: consulta de demostración:\n  curl '%s%s'\n",
		cfg.MIDURL, consultaDemo(semilla))
	return nil
}

func imprimirResumen(base string, semilla []domain.Ruta) {
	porEstado := map[domain.Estado]int{}
	for _, ruta := range semilla {
		porEstado[ruta.Estado]++
	}
	fmt.Printf("seed: %d rutas cargadas en la base %q\n", len(semilla), base)
	fmt.Printf("seed: abiertas=%d llenas=%d cerradas=%d\n",
		porEstado[domain.Abierta], porEstado[domain.Llena], porEstado[domain.Cerrada])
	for _, ruta := range semilla {
		fmt.Printf("  %s %s salida=%s estado=%s cupos=%d/%d\n",
			ruta.ID, ruta.ConductorID, ruta.Salida.Format(time.RFC3339), ruta.Estado,
			ruta.CuposDisponibles, ruta.CuposTotales)
	}
}
