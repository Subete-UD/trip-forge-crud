package integration

import (
	"fmt"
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
	if creada.ID != "ruta-0001" {
		t.Errorf("id = %q, se esperaba ruta-0001", creada.ID)
	}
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

func TestPublicacionesSimultaneasRecibenIDsSecuencialesDistintos(t *testing.T) {
	a := nuevoAmbiente(t)
	const cantidad = 8
	ids := make(chan string, cantidad)
	t.Run("publicar", func(t *testing.T) {
		for i := range cantidad {
			t.Run(fmt.Sprint(i), func(t *testing.T) {
				t.Parallel()
				r := a.peticion(t, http.MethodPost, "/rutas", cuerpoRuta("usr-12", 3), "usr-12")
				if r.estado != http.StatusCreated {
					t.Fatalf("POST /rutas = %d: %s", r.estado, r.cuerpo)
				}
				ids <- r.ruta(t).ID
			})
		}
	})
	close(ids)

	recibidos := make(map[string]bool, cantidad)
	for id := range ids {
		recibidos[id] = true
	}
	for i := 1; i <= cantidad; i++ {
		id := fmt.Sprintf("ruta-%04d", i)
		if !recibidos[id] {
			t.Errorf("falta %s en las publicaciones", id)
		}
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
