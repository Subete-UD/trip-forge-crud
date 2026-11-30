// Las pruebas de este archivo usan una instancia real de MongoDB. Se omiten si
// MONGODB_TEST_URI está vacía.
package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

// La edición se escribe como un pipeline de agregación, donde un texto que
// empieza con $ se evalúa como expresión. El nombre de un lugar es texto del
// usuario: debe guardarse tal cual y nunca romper la lectura de la ruta ni del
// listado completo.
func TestActualizarGuardaTextoLiteralAunqueEmpieceConDolar(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 3)

	for _, nombre := range []string{"$conductorId", "$origen", "$$NOW", "$"} {
		t.Run(nombre, func(t *testing.T) {
			ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancelar()

			cambios := domain.ActualizarRuta{
				Origen:       domain.Lugar{Nombre: nombre, Punto: ruta.Origen.Punto},
				Destino:      domain.Lugar{Nombre: nombre + "-destino", Punto: ruta.Destino.Punto},
				Trazado:      ruta.Trazado,
				Salida:       time.Now().Add(72 * time.Hour),
				CuposTotales: 3,
				PrecioTotal:  15000,
			}
			actualizada, err := ambiente.repo.Actualizar(ctx, ruta.ID, cambios, ruta.ConductorID)
			if err != nil {
				t.Fatalf("actualizar con nombre %q: %v", nombre, err)
			}
			if actualizada.Origen.Nombre != nombre {
				t.Errorf("origen.nombre = %q, se esperaba el texto literal %q", actualizada.Origen.Nombre, nombre)
			}
			if actualizada.Destino.Nombre != nombre+"-destino" {
				t.Errorf("destino.nombre = %q, se esperaba el texto literal %q", actualizada.Destino.Nombre, nombre+"-destino")
			}

			leida, err := ambiente.repo.Obtener(ctx, ruta.ID)
			if err != nil {
				t.Fatalf("obtener la ruta después de editarla: %v", err)
			}
			if leida.Origen.Nombre != nombre {
				t.Errorf("origen.nombre leído = %q, se esperaba %q", leida.Origen.Nombre, nombre)
			}
			if _, err := ambiente.repo.Listar(ctx, domain.FiltroListado{Limit: 20}); err != nil {
				t.Fatalf("listar después de editar con nombre %q: %v", nombre, err)
			}
		})
	}
}
