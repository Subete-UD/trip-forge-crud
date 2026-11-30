package domain

import "testing"

func TestOcupados(t *testing.T) {
	casos := []struct {
		totales     int
		disponibles int
		esperados   int
	}{
		{3, 3, 0},
		{3, 1, 2},
		{6, 0, 6},
	}

	for _, caso := range casos {
		ruta := Ruta{CuposTotales: caso.totales, CuposDisponibles: caso.disponibles}
		if obtenidos := ruta.Ocupados(); obtenidos != caso.esperados {
			t.Fatalf("Ocupados() = %d, se esperaba %d", obtenidos, caso.esperados)
		}
	}
}

func TestErrorValidacionIncluyeCampo(t *testing.T) {
	conCampo := &ErrorValidacion{Campo: "cuposTotales", Motivo: "debe estar entre 1 y 6"}
	if obtenido := conCampo.Error(); obtenido != "cuposTotales: debe estar entre 1 y 6" {
		t.Fatalf("Error() = %q", obtenido)
	}

	sinCampo := &ErrorValidacion{Motivo: "no es un JSON válido"}
	if obtenido := sinCampo.Error(); obtenido != "no es un JSON válido" {
		t.Fatalf("Error() = %q", obtenido)
	}
}
