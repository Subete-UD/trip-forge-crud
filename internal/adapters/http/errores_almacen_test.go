package http

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
)

func TestUnAlmacenCaidoSeTraduceAUn503ConDetalle(t *testing.T) {
	err := fmt.Errorf("consultar la ruta ruta-1: %w", app.ErrAlmacenNoDisponible)
	estado, cuerpo := mapearError(err, "ruta-1")
	if estado != http.StatusServiceUnavailable {
		t.Fatalf("estado = %d, se esperaba 503", estado)
	}
	if cuerpo.Codigo != "dependencia_no_disponible" {
		t.Errorf("codigo = %q, se esperaba dependencia_no_disponible", cuerpo.Codigo)
	}
	if cuerpo.Detalle["servicio"] != "mongodb" {
		t.Errorf("detalle = %v, se esperaba el servicio mongodb", cuerpo.Detalle)
	}
}
