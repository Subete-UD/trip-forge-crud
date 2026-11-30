// Las pruebas de este archivo usan una instancia real de MongoDB. Se omiten si
// MONGODB_TEST_URI está vacía.
package mongo

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

// El dominio rechaza el trazado cuyos vértices son todos iguales porque el índice
// 2dsphere de MongoDB no lo admite. Esta prueba fija esa premisa contra el servidor
// real: si una versión futura de MongoDB cambia, la regla del dominio deja de hacer
// falta, y si dejara de admitir un vértice repetido habría que endurecerla.
func TestMongoRechazaElTrazadoDegeneradoPeroAceptaVerticesRepetidosEntrePuntosDistintos(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	base := crearRuta(t, ambiente, 3)

	casos := []struct {
		nombre   string
		trazado  [][]float64
		seAcepta bool
	}{
		{"dos vértices iguales", [][]float64{{-74.06, 4.64}, {-74.06, 4.64}}, false},
		{"tres vértices iguales", [][]float64{{-74.06, 4.64}, {-74.06, 4.64}, {-74.06, 4.64}}, false},
		{"vértice repetido entre puntos distintos", [][]float64{{-74.0645, 4.6486}, {-74.06, 4.665}, {-74.06, 4.665}, {-74.0415, 4.7012}}, true},
		{"vuelve a un punto anterior", [][]float64{{-74.0645, 4.6486}, {-74.06, 4.665}, {-74.0645, 4.6486}}, true},
	}
	for i, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancelar()

			ruta := base
			ruta.ID = fmt.Sprintf("ruta-trazado-%d", i)
			ruta.Trazado = domain.LineString{Type: domain.TipoLineString, Coordinates: caso.trazado}
			err := ambiente.repo.Crear(ctx, ruta)
			if caso.seAcepta && err != nil {
				t.Fatalf("MongoDB debería aceptar el trazado %q, error: %v", caso.nombre, err)
			}
			if !caso.seAcepta && err == nil {
				t.Fatalf("MongoDB aceptó el trazado %q: la regla del dominio ya no haría falta", caso.nombre)
			}
		})
	}
}
