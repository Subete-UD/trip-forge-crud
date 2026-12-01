package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "github.com/Subete-UD/trip-forge-crud/internal/adapters/http"
	"github.com/Subete-UD/trip-forge-crud/internal/adapters/mid"
	"github.com/Subete-UD/trip-forge-crud/internal/adapters/mongo"
	"github.com/Subete-UD/trip-forge-crud/internal/app"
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
	for _, aviso := range cfg.Advertencias() {
		log.Printf("rutas-crud: advertencia: %s", aviso)
	}

	var generador *mid.Generador
	var err error
	if cfg.GatewayURL != "" {
		generador, err = mid.NuevoConGateway(cfg.GatewayURL, cfg.MIDClientID, cfg.MIDSecret, cfg.MIDTimeout)
	} else {
		if cfg.MIDClientID != "" || cfg.MIDSecret != "" {
			return errors.New("MID_CLIENT_ID y MID_CLIENT_SECRET requieren GATEWAY_URL")
		}
		generador, err = mid.Nuevo(cfg.MIDURL, cfg.GatewaySecret, cfg.MIDTimeout)
	}
	if err != nil {
		return err
	}

	repositorio, err := mongo.Abrir(ctx, cfg.MongoDBURI, cfg.MongoDBDB)
	if err != nil {
		return err
	}
	defer func() {
		cierre, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := repositorio.Desconectar(cierre); err != nil {
			log.Printf("rutas-crud: cerrar mongodb: %v", err)
		}
	}()
	if err := repositorio.AsegurarIndices(ctx); err != nil {
		return err
	}

	servicio := app.Nuevo(repositorio, generador)
	manejador := httpadapter.Router(servicio, httpadapter.Opciones{
		GatewaySecret: cfg.GatewaySecret,
		CORSOrigins:   cfg.CORSOrigins,
	})
	return httpadapter.Servir(ctx, cfg.HTTPAddr, manejador)
}
