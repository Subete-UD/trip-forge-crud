package mongo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const prefijoIDRuta = "ruta-"

// Publicar asigna un ID secuencial y guarda la ruta validada. Si la semilla
// ya ocupó un ID asignado, se intenta con el siguiente número.
func (r *Repositorio) Publicar(ctx context.Context, ruta domain.Ruta) (domain.Ruta, error) {
	ctx, cancelar := context.WithTimeout(ctx, plazoOperacion)
	defer cancelar()

	for {
		numero, err := r.siguienteNumero(ctx)
		if err != nil {
			return domain.Ruta{}, falla("asignar el identificador de la ruta", err)
		}
		ruta.ID = fmt.Sprintf("%s%04d", prefijoIDRuta, numero)
		err = r.Crear(ctx, ruta)
		if mongodriver.IsDuplicateKeyError(err) {
			continue
		}
		if err != nil {
			return domain.Ruta{}, err
		}
		return ruta, nil
	}
}

func (r *Repositorio) siguienteNumero(ctx context.Context) (int64, error) {
	filtro := bson.D{{Key: "_id", Value: ColeccionRutas}}
	incremento := bson.D{{Key: "$inc", Value: bson.D{{Key: "numero", Value: int64(1)}}}}
	opciones := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var contador struct {
		Numero int64 `bson:"numero"`
	}
	for {
		err := r.contadores.FindOneAndUpdate(ctx, filtro, incremento, opciones).Decode(&contador)
		if !errors.Is(err, mongodriver.ErrNoDocuments) {
			return contador.Numero, err
		}

		ultimo, err := r.ultimoNumeroSembrado(ctx)
		if err != nil {
			return 0, err
		}
		inicial := bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "numero", Value: ultimo}}}}
		_, err = r.contadores.UpdateOne(ctx, filtro, inicial, options.UpdateOne().SetUpsert(true))
		if err != nil && !mongodriver.IsDuplicateKeyError(err) {
			return 0, err
		}
	}
}

// Antes de existir el contador, solo los IDs de semilla tenían cuatro cifras.
// Los IDs aleatorios tenían 16 caracteres, incluso si todos eran dígitos.
func (r *Repositorio) ultimoNumeroSembrado(ctx context.Context) (int64, error) {
	filtro := bson.D{{Key: "_id", Value: bson.Regex{Pattern: "^" + prefijoIDRuta + "[0-9]{4}$"}}}
	opciones := options.FindOne().SetSort(bson.D{{Key: "_id", Value: -1}}).SetProjection(bson.D{{Key: "_id", Value: 1}})
	var ultima struct {
		ID string `bson:"_id"`
	}
	err := r.coleccion.FindOne(ctx, filtro, opciones).Decode(&ultima)
	if errors.Is(err, mongodriver.ErrNoDocuments) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(strings.TrimPrefix(ultima.ID, prefijoIDRuta), 10, 64)
}
