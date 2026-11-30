// Las pruebas de este paquete recorren HTTP, casos de uso y MongoDB reales. Se omiten si
// MONGODB_TEST_URI está vacía.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	httpadapter "github.com/Subete-UD/trip-forge-crud/internal/adapters/http"
	"github.com/Subete-UD/trip-forge-crud/internal/adapters/mongo"
	"github.com/Subete-UD/trip-forge-crud/internal/app"
)

type ambiente struct {
	url string
}

// ruta es la parte de la respuesta del CRUD que revisan las pruebas.
type ruta struct {
	ID               string `json:"id"`
	ConductorID      string `json:"conductorId"`
	Estado           string `json:"estado"`
	CuposTotales     int    `json:"cuposTotales"`
	CuposDisponibles int    `json:"cuposDisponibles"`
	PrecioTotal      int64  `json:"precioTotal"`
}

type listado struct {
	Items  []ruta `json:"items"`
	Total  int64  `json:"total"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

type respuesta struct {
	estado   int
	cuerpo   []byte
	cabecera http.Header
}

// codigo devuelve el campo "codigo" del cuerpo de error del CRUD.
func (r respuesta) codigo(t *testing.T) string {
	t.Helper()
	var e struct {
		Codigo string `json:"codigo"`
	}
	if err := json.Unmarshal(r.cuerpo, &e); err != nil {
		t.Fatalf("el cuerpo no es un error del CRUD: %v (%s)", err, r.cuerpo)
	}
	return e.Codigo
}

func (r respuesta) ruta(t *testing.T) ruta {
	t.Helper()
	var v ruta
	if err := json.Unmarshal(r.cuerpo, &v); err != nil {
		t.Fatalf("el cuerpo no es una ruta: %v (%s)", err, r.cuerpo)
	}
	return v
}

// nuevoAmbiente levanta el CRUD completo (router, casos de uso, repositorio de Mongo) sobre
// una base temporal y sin secreto de gateway, como el servicio en desarrollo local.
func nuevoAmbiente(t *testing.T) *ambiente {
	t.Helper()
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI no está definido; se omite la prueba con MongoDB real")
	}
	base := fmt.Sprintf("trip_forge_crud_http_%d_%d", os.Getpid(), time.Now().UnixNano())
	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()
	repo, err := mongo.Abrir(ctx, uri, base)
	if err != nil {
		t.Fatalf("abrir mongodb: %v", err)
	}
	if err := repo.AsegurarIndices(ctx); err != nil {
		t.Fatalf("crear índices: %v", err)
	}
	servidor := httptest.NewServer(httpadapter.Router(app.Nuevo(repo, nil), httpadapter.Opciones{}))
	t.Cleanup(func() {
		servidor.Close()
		cierre, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelar()
		_ = repo.Desconectar(cierre)
	})
	return &ambiente{url: servidor.URL}
}

// peticion envía una solicitud con la identidad que inyectaría el gateway ("" = sin identidad).
func (a *ambiente) peticion(t *testing.T, metodo, camino string, cuerpo any, usuario string) respuesta {
	t.Helper()
	r, err := a.enviar(metodo, camino, cuerpo, usuario)
	if err != nil {
		t.Fatalf("%s %s: %v", metodo, camino, err)
	}
	return r
}

// enviar es peticion sin *testing.T, para lanzarla desde goroutines.
func (a *ambiente) enviar(metodo, camino string, cuerpo any, usuario string) (respuesta, error) {
	var lector io.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			return respuesta{}, err
		}
		lector = bytes.NewReader(datos)
	}
	req, err := http.NewRequest(metodo, a.url+camino, lector)
	if err != nil {
		return respuesta{}, err
	}
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if usuario != "" {
		req.Header.Set("X-Usuario-Id", usuario)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return respuesta{}, err
	}
	defer res.Body.Close()
	datos, err := io.ReadAll(res.Body)
	if err != nil {
		return respuesta{}, err
	}
	return respuesta{estado: res.StatusCode, cuerpo: datos, cabecera: res.Header}, nil
}

// cuerpoRuta es una publicación válida: Chapinero a la Universidad, salida dentro de dos días.
func cuerpoRuta(conductor string, cupos int) map[string]any {
	return map[string]any{
		"conductorId": conductor,
		"origen":      map[string]any{"nombre": "Chapinero", "punto": map[string]any{"type": "Point", "coordinates": []float64{-74.0645, 4.6486}}},
		"destino":     map[string]any{"nombre": "Universidad", "punto": map[string]any{"type": "Point", "coordinates": []float64{-74.0415, 4.7012}}},
		"trazado": map[string]any{"type": "LineString", "coordinates": [][]float64{
			{-74.0645, 4.6486}, {-74.06, 4.665}, {-74.0415, 4.7012},
		}},
		"salida":       time.Now().Add(48 * time.Hour).UTC().Format(time.RFC3339),
		"cuposTotales": cupos,
		"precioTotal":  12000,
	}
}

// cuerpoEdicion es el cuerpo de PUT: el mismo de la publicación sin el conductor.
func cuerpoEdicion(cupos int, precio int64) map[string]any {
	c := cuerpoRuta("", cupos)
	delete(c, "conductorId")
	c["precioTotal"] = precio
	return c
}

func (a *ambiente) crear(t *testing.T, conductor string, cupos int) ruta {
	t.Helper()
	r := a.peticion(t, http.MethodPost, "/rutas", cuerpoRuta(conductor, cupos), conductor)
	if r.estado != http.StatusCreated {
		t.Fatalf("POST /rutas = %d: %s", r.estado, r.cuerpo)
	}
	return r.ruta(t)
}

func (a *ambiente) obtener(t *testing.T, id string) ruta {
	t.Helper()
	r := a.peticion(t, http.MethodGet, "/rutas/"+id, nil, "")
	if r.estado != http.StatusOK {
		t.Fatalf("GET /rutas/%s = %d: %s", id, r.estado, r.cuerpo)
	}
	return r.ruta(t)
}

func (a *ambiente) ajustar(t *testing.T, id string, delta int) respuesta {
	t.Helper()
	return a.peticion(t, http.MethodPatch, "/rutas/"+id+"/cupos", map[string]int{"delta": delta}, "")
}
