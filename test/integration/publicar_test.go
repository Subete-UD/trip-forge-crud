package integration

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// R-HU1: la publicación válida crea la ruta abierta con todos los cupos libres, y cada regla
// del enunciado responde 400 con el código solicitud_invalida y la ruta sin crear.
func TestPublicarUnaRutaValidaDevuelve201ConLocation(t *testing.T) {
	a := nuevoAmbiente(t)
	r := a.peticion(t, http.MethodPost, "/rutas", cuerpoRuta("usr-12", 3), "usr-12")
	if r.estado != http.StatusCreated {
		t.Fatalf("POST /rutas = %d: %s", r.estado, r.cuerpo)
	}
	creada := r.ruta(t)
	if creada.Estado != "abierta" || creada.CuposDisponibles != 3 || creada.CuposTotales != 3 || creada.ConductorID != "usr-12" {
		t.Errorf("ruta creada = %+v", creada)
	}
	if got := r.cabecera.Get("Location"); got != "/rutas/"+creada.ID {
		t.Errorf("Location = %q, se esperaba /rutas/%s", got, creada.ID)
	}
	if leida := a.obtener(t, creada.ID); leida != creada {
		t.Errorf("GET devolvió %+v, se esperaba %+v", leida, creada)
	}
}

func TestPublicarConDatosInvalidosDevuelve400(t *testing.T) {
	a := nuevoAmbiente(t)
	casos := []struct {
		nombre    string
		modificar func(map[string]any)
	}{
		{"cuposTotales cero", func(c map[string]any) { c["cuposTotales"] = 0 }},
		{"cuposTotales siete", func(c map[string]any) { c["cuposTotales"] = 7 }},
		{"precio negativo", func(c map[string]any) { c["precioTotal"] = -1 }},
		{"salida en el pasado", func(c map[string]any) { c["salida"] = time.Now().Add(-time.Hour).UTC().Format(time.RFC3339) }},
		{"trazado de un punto", func(c map[string]any) {
			c["trazado"] = map[string]any{"type": "LineString", "coordinates": [][]float64{{-74.06, 4.64}}}
		}},
		{"longitud fuera de rango", func(c map[string]any) {
			c["destino"] = map[string]any{"nombre": "Universidad", "punto": map[string]any{"type": "Point", "coordinates": []float64{181, 4.7}}}
		}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			cuerpo := cuerpoRuta("usr-12", 3)
			caso.modificar(cuerpo)
			r := a.peticion(t, http.MethodPost, "/rutas", cuerpo, "usr-12")
			if r.estado != http.StatusBadRequest || r.codigo(t) != "solicitud_invalida" {
				t.Fatalf("POST /rutas = %d %s, se esperaba 400 solicitud_invalida", r.estado, r.cuerpo)
			}
		})
	}
	listado := a.peticion(t, http.MethodGet, "/rutas", nil, "")
	if !strings.Contains(string(listado.cuerpo), `"total":0`) {
		t.Errorf("ninguna publicación inválida debía crear una ruta: %s", listado.cuerpo)
	}
}
