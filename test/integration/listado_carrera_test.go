package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"
)

// crearConSalida publica una ruta que sale dentro de d, para probar los filtros de fecha.
func (a *ambiente) crearConSalida(t *testing.T, conductor string, d time.Duration) ruta {
	t.Helper()
	cuerpo := cuerpoRuta(conductor, 3)
	cuerpo["salida"] = time.Now().Add(d).UTC().Format(time.RFC3339)
	r := a.peticion(t, http.MethodPost, "/rutas", cuerpo, conductor)
	if r.estado != http.StatusCreated {
		t.Fatalf("POST /rutas = %d: %s", r.estado, r.cuerpo)
	}
	return r.ruta(t)
}

func (a *ambiente) listar(t *testing.T, consulta url.Values) listado {
	t.Helper()
	r := a.peticion(t, http.MethodGet, "/rutas?"+consulta.Encode(), nil, "")
	if r.estado != http.StatusOK {
		t.Fatalf("GET /rutas?%s = %d: %s", consulta.Encode(), r.estado, r.cuerpo)
	}
	var l listado
	if err := json.Unmarshal(r.cuerpo, &l); err != nil {
		t.Fatalf("decodificar el listado: %v (%s)", err, r.cuerpo)
	}
	return l
}

func TestListarFiltraPorConductorEstadoYVentanaDeSalida(t *testing.T) {
	a := nuevoAmbiente(t)
	a1 := a.crearConSalida(t, "usr-1", 24*time.Hour)
	a2 := a.crearConSalida(t, "usr-1", 48*time.Hour)
	a3 := a.crearConSalida(t, "usr-1", 72*time.Hour)
	b1 := a.crearConSalida(t, "usr-2", 48*time.Hour)
	b2 := a.crearConSalida(t, "usr-2", 96*time.Hour)
	if a.peticion(t, http.MethodDelete, "/rutas/"+a3.ID, nil, "usr-1").estado != http.StatusNoContent {
		t.Fatal("no se pudo cerrar la ruta")
	}

	ids := func(l listado) map[string]bool {
		m := map[string]bool{}
		for _, r := range l.Items {
			m[r.ID] = true
		}
		return m
	}
	casos := []struct {
		nombre   string
		consulta url.Values
		esperado []string
	}{
		{"sin filtros", url.Values{}, []string{a1.ID, a2.ID, a3.ID, b1.ID, b2.ID}},
		{"por conductor", url.Values{"conductorId": {"usr-1"}}, []string{a1.ID, a2.ID, a3.ID}},
		{"por estado cerrada", url.Values{"estado": {"cerrada"}}, []string{a3.ID}},
		{"por conductor y estado", url.Values{"conductorId": {"usr-1"}, "estado": {"abierta"}}, []string{a1.ID, a2.ID}},
		{"por ventana de salida", url.Values{
			"desde": {time.Now().Add(36 * time.Hour).UTC().Format(time.RFC3339)},
			"hasta": {time.Now().Add(80 * time.Hour).UTC().Format(time.RFC3339)},
		}, []string{a2.ID, a3.ID, b1.ID}},
		{"conductor sin rutas", url.Values{"conductorId": {"usr-77"}}, nil},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			l := a.listar(t, caso.consulta)
			if int(l.Total) != len(caso.esperado) || len(l.Items) != len(caso.esperado) {
				t.Fatalf("total=%d items=%d, se esperaban %d", l.Total, len(l.Items), len(caso.esperado))
			}
			obtenidos := ids(l)
			for _, id := range caso.esperado {
				if !obtenidos[id] {
					t.Errorf("falta %s en el resultado", id)
				}
			}
		})
	}
}

func TestListarPaginaSinRepetirNiPerderRutas(t *testing.T) {
	a := nuevoAmbiente(t)
	creadas := map[string]bool{}
	for i := 0; i < 5; i++ {
		creadas[a.crearConSalida(t, "usr-1", time.Duration(24+i)*time.Hour).ID] = true
	}

	vistas := map[string]bool{}
	for offset := 0; offset < 6; offset += 2 {
		l := a.listar(t, url.Values{"limit": {"2"}, "offset": {fmt.Sprint(offset)}})
		if l.Total != 5 || l.Limit != 2 || l.Offset != offset {
			t.Fatalf("página offset=%d: total=%d limit=%d offset=%d", offset, l.Total, l.Limit, l.Offset)
		}
		for _, r := range l.Items {
			if vistas[r.ID] {
				t.Errorf("la ruta %s aparece en dos páginas", r.ID)
			}
			vistas[r.ID] = true
		}
	}
	if len(vistas) != len(creadas) {
		t.Errorf("las páginas devolvieron %d rutas distintas, se esperaban %d", len(vistas), len(creadas))
	}
	for _, malo := range []string{"0", "101", "-1", "x"} {
		if r := a.peticion(t, http.MethodGet, "/rutas?limit="+malo, nil, ""); r.estado != http.StatusBadRequest {
			t.Errorf("limit=%s = %d, se esperaba 400", malo, r.estado)
		}
	}
}

// Editar el total de cupos y descontarlos compiten por el mismo documento. Sea cual sea el
// orden, lo comprometido (totales - disponibles) debe ser exactamente lo que se descontó con
// éxito, y los cupos nunca salen de 0..totales.
func TestEditarYDescontarEnParaleloConservanLosCuposComprometidos(t *testing.T) {
	a := nuevoAmbiente(t)
	for ronda := 1; ronda <= 5; ronda++ {
		r := a.crear(t, "usr-12", 6)

		var (
			mu          sync.Mutex
			descontados int
			fallas      []string
			espera      sync.WaitGroup
		)
		lanzar := func(metodo, camino string, cuerpo any, usuario string, alTerminar func(respuesta)) {
			espera.Add(1)
			go func() {
				defer espera.Done()
				res, err := a.enviar(metodo, camino, cuerpo, usuario)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					fallas = append(fallas, err.Error())
					return
				}
				alTerminar(res)
			}()
		}
		for i := 0; i < 6; i++ {
			lanzar(http.MethodPatch, "/rutas/"+r.ID+"/cupos", map[string]int{"delta": -1}, "", func(res respuesta) {
				switch res.estado {
				case http.StatusOK:
					descontados++
				case http.StatusConflict: // sin cupos
				default:
					fallas = append(fallas, fmt.Sprintf("PATCH = %d %s", res.estado, res.cuerpo))
				}
			})
		}
		for _, totales := range []int{4, 3, 2} {
			lanzar(http.MethodPut, "/rutas/"+r.ID, cuerpoEdicion(totales, 12000), "usr-12", func(res respuesta) {
				if res.estado != http.StatusOK && res.estado != http.StatusConflict {
					fallas = append(fallas, fmt.Sprintf("PUT = %d %s", res.estado, res.cuerpo))
				}
			})
		}
		espera.Wait()

		for _, f := range fallas {
			t.Errorf("ronda %d: %s", ronda, f)
		}
		final := a.obtener(t, r.ID)
		if final.CuposDisponibles < 0 || final.CuposDisponibles > final.CuposTotales {
			t.Errorf("ronda %d: cupos fuera de rango: %+v", ronda, final)
		}
		if comprometidos := final.CuposTotales - final.CuposDisponibles; comprometidos != descontados {
			t.Errorf("ronda %d: comprometidos=%d pero se descontaron %d con éxito (%+v)", ronda, comprometidos, descontados, final)
		}
	}
}
