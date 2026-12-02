package mongo

import (
	"context"
	"testing"
)

func TestPublicarContinuaLaSecuenciaConRutasExistentes(t *testing.T) {
	a := nuevoAmbiente(t)
	ctx := context.Background()
	base := rutaParaPublicar(t, 3)
	for _, id := range []string{"ruta-0015", "ruta-1234567890123456"} {
		existente := base
		existente.ID = id
		if err := a.repo.Crear(ctx, existente); err != nil {
			t.Fatalf("guardar %s: %v", id, err)
		}
	}

	if actual := crearRuta(t, a, 3).ID; actual != "ruta-0016" {
		t.Fatalf("primera publicación = %q, se esperaba ruta-0016", actual)
	}

	// Simula una ruta de semilla insertada después de inicializar el contador.
	base.ID = "ruta-0017"
	if err := a.repo.Crear(ctx, base); err != nil {
		t.Fatalf("guardar %s: %v", base.ID, err)
	}
	reabierto := Nuevo(a.repo.cliente, a.base)
	publicada, err := reabierto.Publicar(ctx, base)
	if err != nil || publicada.ID != "ruta-0018" {
		t.Fatalf("publicación con repositorio reabierto = %q, error = %v", publicada.ID, err)
	}
	for _, id := range []string{"ruta-0015", "ruta-0017", "ruta-1234567890123456"} {
		if _, err := reabierto.Obtener(ctx, id); err != nil {
			t.Errorf("consultar la ruta existente %s: %v", id, err)
		}
	}
}
