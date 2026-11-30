package mongo

import (
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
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
