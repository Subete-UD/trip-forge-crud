package app

import (
	"context"
	"testing"
)

func TestContextoRequestID(t *testing.T) {
	ctx := ConRequestID(context.Background(), "  solicitud-123  ")
	if id := RequestIDDe(ctx); id != "solicitud-123" {
		t.Fatalf("RequestIDDe() = %q", id)
	}
}

func TestContextoRequestIDVacioNoCambiaElContexto(t *testing.T) {
	base := context.Background()
	ctx := ConRequestID(base, "   ")
	if ctx != base {
		t.Fatal("un identificador vacío no debe agregar un valor al contexto")
	}
	if id := RequestIDDe(ctx); id != "" {
		t.Fatalf("RequestIDDe() = %q", id)
	}
}
