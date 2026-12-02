package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

// sembrar compara todas las rutas de la semilla con las almacenadas antes de escribir
// ninguna. No aplica las reglas de publicación: la semilla es código del repositorio, no
// entrada de un cliente. Una ruta existente que
// coincide con la semilla se refresca sin exigir SEED_FORCE: solo cambia su
// salida, que se recalcula relativa a ahora. Si difiere en algún dato de
// dominio, por una reserva, una edición o un cierre, aborta sin reemplazar
// ninguna, salvo forzar=true, para no resetear inventario ajeno.
func sembrar(ctx context.Context, almacen app.AlmacenSemilla, semilla []domain.Ruta, forzar bool) error {
	var distintas []domain.Ruta
	nuevas := make(map[string]bool, len(semilla))
	for _, ruta := range semilla {
		actual, err := almacen.Obtener(ctx, ruta.ID)
		if errors.Is(err, domain.ErrNoEncontrada) {
			nuevas[ruta.ID] = true
			continue
		}
		if err != nil {
			return fmt.Errorf("comprobar la ruta %s antes de sembrar: %w", ruta.ID, err)
		}
		if mismaSemilla(ruta, actual) {
			continue
		}
		if !forzar {
			return fmt.Errorf(
				"la ruta %s ya existe con un estado distinto del esperado (reserva o edición); "+
					"no ejecutes la semilla sobre datos de demostración modificados. "+
					"Conserva el inventario o usa SEED_FORCE=1 solo en una base de demostración",
				ruta.ID)
		}
		distintas = append(distintas, actual)
	}

	for _, actual := range distintas {
		log.Printf("seed: se reemplaza %s con un estado distinto del esperado (reserva o edición) porque SEED_FORCE=1",
			actual.ID)
	}
	for _, ruta := range semilla {
		guardar := almacen.Reemplazar
		if nuevas[ruta.ID] {
			guardar = almacen.Crear
		}
		if err := guardar(ctx, ruta); err != nil {
			return fmt.Errorf("guardar la ruta %s: %w", ruta.ID, err)
		}
	}
	return nil
}

// mismaSemilla compara los datos de dominio de la ruta existente con la
// esperada. Ignora Salida porque la semilla la recalcula en cada ejecución
// relativa a time.Now; el resto de campos identifica si alguien reservó, editó
// o cerró la ruta.
func mismaSemilla(esperada, actual domain.Ruta) bool {
	return esperada.ConductorID == actual.ConductorID &&
		reflect.DeepEqual(esperada.Origen, actual.Origen) &&
		reflect.DeepEqual(esperada.Destino, actual.Destino) &&
		reflect.DeepEqual(esperada.Trazado, actual.Trazado) &&
		esperada.CuposTotales == actual.CuposTotales &&
		esperada.CuposDisponibles == actual.CuposDisponibles &&
		esperada.PrecioTotal == actual.PrecioTotal &&
		esperada.Estado == actual.Estado
}
