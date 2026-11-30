package mongo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
	"github.com/Subete-UD/trip-forge-crud/internal/domain"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Si la base no responde, el repositorio lo dice con app.ErrAlmacenNoDisponible para que el
// transporte conteste 503 y no un 500 sin explicación. No necesita un MongoDB: el cliente
// apunta a un puerto donde no escucha nadie.
func TestUnaBaseSinServidorSeTraduceAAlmacenNoDisponible(t *testing.T) {
	cliente, err := mongodriver.Connect(options.Client().
		ApplyURI("mongodb://127.0.0.1:1").
		SetServerSelectionTimeout(300 * time.Millisecond))
	if err != nil {
		t.Fatalf("crear el cliente: %v", err)
	}
	defer cliente.Disconnect(context.Background())
	repo := Nuevo(cliente, "sin_servidor")
	ctx := context.Background()

	llamadas := map[string]func() error{
		"Obtener": func() error { _, err := repo.Obtener(ctx, "ruta-1"); return err },
		"Listar":  func() error { _, err := repo.Listar(ctx, domain.FiltroListado{Limit: 20}); return err },
		"Crear":   func() error { return repo.Crear(ctx, domain.Ruta{ID: "ruta-1", ConductorID: "usr-1"}) },
		"AjustarCupos": func() error {
			_, err := repo.AjustarCupos(ctx, "ruta-1", -1)
			return err
		},
		"Cerrar": func() error { return repo.Cerrar(ctx, "ruta-1", "usr-1") },
		"Actualizar": func() error {
			_, err := repo.Actualizar(ctx, "ruta-1", domain.ActualizarRuta{CuposTotales: 3}, "usr-1")
			return err
		},
	}
	for nombre, llamar := range llamadas {
		t.Run(nombre, func(t *testing.T) {
			if err := llamar(); !errors.Is(err, app.ErrAlmacenNoDisponible) {
				t.Fatalf("err = %v, se esperaba app.ErrAlmacenNoDisponible", err)
			}
		})
	}
}
