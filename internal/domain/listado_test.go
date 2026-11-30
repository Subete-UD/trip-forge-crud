package domain

import (
	"errors"
	"testing"
	"time"
)

func TestValidarFiltroListado(t *testing.T) {
	desde := time.Date(2030, 1, 15, 0, 0, 0, 0, time.UTC)
	hasta := time.Date(2030, 1, 16, 0, 0, 0, 0, time.UTC)
	valido := func() FiltroListado {
		return FiltroListado{Limit: LimitPorDefecto, Desde: desde, Hasta: hasta}
	}

	casos := []struct {
		nombre    string
		modificar func(*FiltroListado)
		campo     string
	}{
		{"válido", func(*FiltroListado) {}, ""},
		{"sin ventana", func(f *FiltroListado) { f.Desde = time.Time{}; f.Hasta = time.Time{} }, ""},
		{"ventana de un instante", func(f *FiltroListado) { f.Hasta = f.Desde }, ""},
		{"estado abierta", func(f *FiltroListado) { f.Estado = Abierta }, ""},
		{"estado llena", func(f *FiltroListado) { f.Estado = Llena }, ""},
		{"estado cerrada", func(f *FiltroListado) { f.Estado = Cerrada }, ""},
		{"estado desconocido", func(f *FiltroListado) { f.Estado = "pausada" }, "estado"},
		{"limit mínimo", func(f *FiltroListado) { f.Limit = 1 }, ""},
		{"limit máximo", func(f *FiltroListado) { f.Limit = LimitMaximo }, ""},
		{"limit cero", func(f *FiltroListado) { f.Limit = 0 }, "limit"},
		{"limit negativo", func(f *FiltroListado) { f.Limit = -1 }, "limit"},
		{"limit excedido", func(f *FiltroListado) { f.Limit = LimitMaximo + 1 }, "limit"},
		{"offset negativo", func(f *FiltroListado) { f.Offset = -1 }, "offset"},
		{"ventana invertida", func(f *FiltroListado) { f.Hasta = f.Desde.Add(-time.Second) }, "desde"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			filtro := valido()
			caso.modificar(&filtro)
			err := filtro.Validar()
			if caso.campo == "" {
				if err != nil {
					t.Fatalf("se esperaba válido, se obtuvo %v", err)
				}
				return
			}
			var validacion *ErrorValidacion
			if !errors.As(err, &validacion) {
				t.Fatalf("se esperaba *ErrorValidacion, se obtuvo %v", err)
			}
			if validacion.Campo != caso.campo {
				t.Fatalf("campo = %q, se esperaba %q", validacion.Campo, caso.campo)
			}
		})
	}
}

func TestNormalizarFiltroListado(t *testing.T) {
	zona := time.FixedZone("COT", -5*60*60)
	desdeLocal := time.Date(2030, 1, 15, 0, 0, 0, 0, zona)
	hastaLocal := time.Date(2030, 1, 16, 0, 0, 0, 0, zona)

	filtro := FiltroListado{ConductorID: "  usr-12  ", Desde: desdeLocal, Hasta: hastaLocal, Limit: 10}
	normalizado := filtro.Normalizar()
	if normalizado.ConductorID != "usr-12" {
		t.Fatalf("conductorId = %q", normalizado.ConductorID)
	}
	if normalizado.Desde.Location() != time.UTC || normalizado.Hasta.Location() != time.UTC {
		t.Fatalf("la ventana no quedó en UTC: %v - %v", normalizado.Desde, normalizado.Hasta)
	}
	if !normalizado.Desde.Equal(desdeLocal) || !normalizado.Hasta.Equal(hastaLocal) {
		t.Fatal("la normalización cambió el instante")
	}
	if normalizado.Limit != 10 {
		t.Fatalf("limit = %d, no debe aplicar valores por defecto", normalizado.Limit)
	}
}
