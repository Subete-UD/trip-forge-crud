// Package mongo implementa la persistencia MongoDB del CRUD de rutas.
//
// Es el único paquete que habla con la base de datos del servicio. Cada
// operación recibe el contexto de la solicitud y le impone un plazo propio,
// de modo que una petición no queda esperando al driver indefinidamente.
package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	// ColeccionRutas es la colección donde vive el documento de cada ruta.
	ColeccionRutas = "rutas"

	// plazoOperacion acota cada lectura o escritura del driver.
	plazoOperacion = 5 * time.Second
	// plazoArranque acota la conexión, el ping y la creación de índices.
	plazoArranque = 10 * time.Second
)

// Repositorio implementa el almacenamiento que necesita el CRUD de rutas.
type Repositorio struct {
	cliente   *mongodriver.Client
	coleccion *mongodriver.Collection
}

// Nuevo envuelve la colección de rutas de la base indicada.
func Nuevo(cliente *mongodriver.Client, base string) *Repositorio {
	return &Repositorio{
		cliente:   cliente,
		coleccion: cliente.Database(base).Collection(ColeccionRutas),
	}
}

// Abrir conecta al servidor indicado y comprueba que responde antes de
// devolver el repositorio. El llamador es responsable de cerrar el cliente con
// Cerrar.
func Abrir(ctx context.Context, uri, base string) (*Repositorio, error) {
	cliente, err := mongodriver.Connect(options.Client().
		ApplyURI(uri).
		SetConnectTimeout(plazoOperacion).
		SetServerSelectionTimeout(plazoOperacion))
	if err != nil {
		return nil, fmt.Errorf("conectar a mongodb: %w", err)
	}

	pingCtx, cancelar := context.WithTimeout(ctx, plazoArranque)
	defer cancelar()
	if err := cliente.Ping(pingCtx, nil); err != nil {
		_ = cliente.Disconnect(context.Background())
		return nil, fmt.Errorf("verificar mongodb: %w", err)
	}
	return Nuevo(cliente, base), nil
}

// Cerrar libera la conexión del driver.
func (r *Repositorio) Cerrar(ctx context.Context) error {
	if r.cliente == nil {
		return nil
	}
	return r.cliente.Disconnect(ctx)
}

// AsegurarIndices deja listo el índice geoespacial del trazado y los índices de
// las consultas por fecha de salida y por conductor.
func (r *Repositorio) AsegurarIndices(ctx context.Context) error {
	ctx, cancelar := context.WithTimeout(ctx, plazoArranque)
	defer cancelar()

	_, err := r.coleccion.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys:    bson.D{{Key: "trazado", Value: "2dsphere"}},
			Options: options.Index().SetName("trazado_2dsphere"),
		},
		{
			Keys:    bson.D{{Key: "salida", Value: 1}},
			Options: options.Index().SetName("salida_1"),
		},
		{
			Keys:    bson.D{{Key: "conductorId", Value: 1}},
			Options: options.Index().SetName("conductorId_1"),
		},
	})
	if err != nil {
		return fmt.Errorf("crear los índices de rutas: %w", err)
	}
	return nil
}
