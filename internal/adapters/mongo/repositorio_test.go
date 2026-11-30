package mongo

import (
	"errors"
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
)

func TestFiltroDeListado(t *testing.T) {
	desde := time.Date(2030, 1, 15, 0, 0, 0, 0, time.UTC)
	hasta := time.Date(2030, 1, 16, 0, 0, 0, 0, time.UTC)

	filtro := filtroDeListado(domain.FiltroListado{
		ConductorID: "usr-12",
		Estado:      domain.Llena,
		Desde:       desde,
		Hasta:       hasta,
	})
	if len(filtro) != 3 {
		t.Fatalf("campos del filtro = %d, se esperaban 3: %v", len(filtro), filtro)
	}
	if filtro[0].Key != "conductorId" || filtro[0].Value != "usr-12" {
		t.Fatalf("conductorId = %v", filtro[0])
	}
	if filtro[1].Key != "estado" || filtro[1].Value != "llena" {
		t.Fatalf("estado = %v", filtro[1])
	}
	ventana, ok := filtro[2].Value.(bson.D)
	if !ok || filtro[2].Key != "salida" || len(ventana) != 2 {
		t.Fatalf("ventana = %v", filtro[2])
	}
	if ventana[0].Key != "$gte" || !ventana[0].Value.(time.Time).Equal(desde) {
		t.Fatalf("desde = %v", ventana[0])
	}
	if ventana[1].Key != "$lte" || !ventana[1].Value.(time.Time).Equal(hasta) {
		t.Fatalf("hasta = %v", ventana[1])
	}

	if vacio := filtroDeListado(domain.FiltroListado{}); len(vacio) != 0 {
		t.Fatalf("un filtro vacío no debe agregar condiciones: %v", vacio)
	}

	soloDesde := filtroDeListado(domain.FiltroListado{Desde: desde})
	ventana = soloDesde[0].Value.(bson.D)
	if len(ventana) != 1 || ventana[0].Key != "$gte" {
		t.Fatalf("ventana con solo desde = %v", ventana)
	}
}

func TestAjusteConstruyeEscrituraCondicional(t *testing.T) {
	filtro, pipeline := ajuste("ruta-1a2b", -1)
	if len(filtro) != 3 {
		t.Fatalf("filtro = %v", filtro)
	}
	if filtro[0].Key != "_id" || filtro[1].Key != "estado" || filtro[1].Value != "abierta" {
		t.Fatalf("filtro de descuento inesperado: %v", filtro)
	}
	disponibilidad, ok := filtro[2].Value.(bson.D)
	if !ok || filtro[2].Key != "cuposDisponibles" || disponibilidad[0].Key != "$gte" || disponibilidad[0].Value != 1 {
		t.Fatalf("condición de cupos = %v", filtro[2])
	}
	verificarPipelineAjuste(t, pipeline)

	filtro, pipeline = ajuste("ruta-1a2b", 2)
	if len(filtro) != 3 {
		t.Fatalf("filtro = %v", filtro)
	}
	estado, ok := filtro[1].Value.(bson.D)
	if !ok || filtro[1].Key != "estado" || estado[0].Key != "$in" {
		t.Fatalf("estado de devolución = %v", filtro[1])
	}
	if filtro[2].Key != "$expr" {
		t.Fatalf("falta la condición de totales: %v", filtro[2])
	}
	verificarPipelineAjuste(t, pipeline)
}

func verificarPipelineAjuste(t *testing.T, pipeline mongodriver.Pipeline) {
	t.Helper()
	if len(pipeline) != 1 || pipeline[0][0].Key != "$set" {
		t.Fatalf("pipeline = %v", pipeline)
	}
	conjunto, ok := pipeline[0][0].Value.(bson.D)
	if !ok {
		t.Fatalf("$set no es un documento: %v", pipeline[0][0].Value)
	}
	campos := map[string]any{}
	for _, campo := range conjunto {
		campos[campo.Key] = campo.Value
	}
	if _, ok := campos["cuposDisponibles"]; !ok {
		t.Fatalf("falta cuposDisponibles: %v", campos)
	}
	estado, ok := campos["estado"].(bson.D)
	if !ok || estado[0].Key != "$cond" {
		t.Fatalf("estado no usa $cond: %v", campos["estado"])
	}
}

func TestConflictoDeAjuste(t *testing.T) {
	actual := domain.Ruta{
		ID:               "ruta-1a2b",
		Estado:           domain.Abierta,
		CuposTotales:     3,
		CuposDisponibles: 1,
	}

	if err := conflictoDeAjuste(actual, -1); err != nil {
		t.Fatalf("descuento posible: %v", err)
	}
	if err := conflictoDeAjuste(actual, -2); !errors.Is(err, domain.ErrSinCupos) {
		t.Fatalf("descuento sin cupos: %v", err)
	}
	if err := conflictoDeAjuste(actual, 2); err != nil {
		t.Fatalf("devolución posible: %v", err)
	}
	if err := conflictoDeAjuste(actual, 3); !errors.Is(err, domain.ErrCuposExcedidos) {
		t.Fatalf("devolución por encima del total: %v", err)
	}

	llena := actual
	llena.Estado = domain.Llena
	llena.CuposDisponibles = 0
	if err := conflictoDeAjuste(llena, -1); !errors.Is(err, domain.ErrSinCupos) {
		t.Fatalf("descuento en ruta llena: %v", err)
	}
	if err := conflictoDeAjuste(llena, 1); err != nil {
		t.Fatalf("devolución en ruta llena: %v", err)
	}

	cerrada := actual
	cerrada.Estado = domain.Cerrada
	if err := conflictoDeAjuste(cerrada, 1); !errors.Is(err, domain.ErrRutaCerrada) {
		t.Fatalf("devolución en ruta cerrada: %v", err)
	}
	if err := conflictoDeAjuste(cerrada, -1); !errors.Is(err, domain.ErrSinCupos) {
		t.Fatalf("descuento en ruta cerrada: %v", err)
	}
}
