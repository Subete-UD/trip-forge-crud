// Las pruebas de este archivo usan una instancia real de MongoDB. Se omiten si
// MONGODB_TEST_URI está vacía.
package mongo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ambiente struct {
	repo *Repositorio
	base string
}

func nuevoAmbiente(t *testing.T) *ambiente {
	t.Helper()
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI no está definido; se omite la prueba con MongoDB real")
	}

	base := fmt.Sprintf("trip_forge_crud_test_%d_%d", os.Getpid(), time.Now().UnixNano())
	arranque, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	repo, err := Abrir(arranque, uri, base)
	if err != nil {
		cancelar()
		t.Fatalf("abrir mongodb: %v", err)
	}
	if err := repo.AsegurarIndices(arranque); err != nil {
		cancelar()
		_ = repo.Desconectar(context.Background())
		t.Fatalf("crear índices: %v", err)
	}
	cancelar()

	t.Cleanup(func() {
		cierre, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelar()
		if err := repo.cliente.Database(base).Drop(cierre); err != nil {
			t.Errorf("borrar la base de prueba: %v", err)
		}
		if err := repo.Desconectar(cierre); err != nil {
			t.Errorf("cerrar el cliente de mongo: %v", err)
		}
	})

	return &ambiente{repo: repo, base: base}
}

func crearRuta(t *testing.T, ambiente *ambiente, cupos int) domain.Ruta {
	t.Helper()
	ruta, err := ambiente.repo.Publicar(context.Background(), rutaParaPublicar(t, cupos))
	if err != nil {
		t.Fatalf("guardar la ruta: %v", err)
	}
	return ruta
}

func rutaParaPublicar(t *testing.T, cupos int) domain.Ruta {
	t.Helper()
	ahora := time.Now()
	entrada := domain.CrearRuta{
		ConductorID: "usr-12",
		Origen: domain.Lugar{
			Nombre: "Chapinero",
			Punto:  domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0645, 4.6486}},
		},
		Destino: domain.Lugar{
			Nombre: "Universidad",
			Punto:  domain.Punto{Type: domain.TipoPunto, Coordinates: []float64{-74.0415, 4.7012}},
		},
		Trazado: domain.LineString{
			Type: domain.TipoLineString,
			Coordinates: [][]float64{
				{-74.0645, 4.6486},
				{-74.0600, 4.6650},
				{-74.0415, 4.7012},
			},
		},
		Salida:       ahora.Add(48 * time.Hour),
		CuposTotales: cupos,
		PrecioTotal:  12000,
	}
	ruta, err := domain.Nueva(entrada, ahora)
	if err != nil {
		t.Fatalf("construir la ruta: %v", err)
	}
	return ruta
}

type documentoRuta struct {
	CuposDisponibles int               `bson:"cuposDisponibles"`
	CuposTotales     int               `bson:"cuposTotales"`
	Estado           string            `bson:"estado"`
	Trazado          domain.LineString `bson:"trazado"`
	Origen           domain.Lugar      `bson:"origen"`
	Salida           time.Time         `bson:"salida"`
}

func leerDocumento(t *testing.T, ambiente *ambiente, id string) documentoRuta {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()

	var documento documentoRuta
	err := ambiente.repo.coleccion.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&documento)
	if err != nil {
		t.Fatalf("leer el documento %s: %v", id, err)
	}
	return documento
}

func TestPublicarYConsultarRuta(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 3)

	obtenida, err := ambiente.repo.Obtener(context.Background(), ruta.ID)
	if err != nil {
		t.Fatalf("Obtener() devolvió error: %v", err)
	}
	if obtenida.ID != ruta.ID || obtenida.ConductorID != "usr-12" || obtenida.PrecioTotal != 12000 {
		t.Fatalf("detalle inesperado: %+v", obtenida)
	}
	if obtenida.Salida.Location() != time.UTC {
		t.Fatalf("la salida no está en UTC: %v", obtenida.Salida)
	}

	_, err = ambiente.repo.Obtener(context.Background(), "ruta-0000000000000000")
	if !errors.Is(err, domain.ErrNoEncontrada) {
		t.Fatalf("se esperaba ErrNoEncontrada, se obtuvo %v", err)
	}

	_, err = ambiente.repo.AjustarCupos(context.Background(), "ruta-0000000000000000", -1)
	if !errors.Is(err, domain.ErrNoEncontrada) {
		t.Fatalf("se esperaba ErrNoEncontrada en el ajuste, se obtuvo %v", err)
	}

	listado, err := ambiente.repo.Listar(context.Background(), domain.FiltroListado{Limit: domain.LimitPorDefecto})
	if err != nil {
		t.Fatalf("Listar() devolvió error: %v", err)
	}
	if listado.Total != 1 || len(listado.Items) != 1 || listado.Items[0].ID != ruta.ID {
		t.Fatalf("listado inesperado: %+v", listado)
	}
}

func TestDescontarHastaLlenarYReabrir(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 2)

	primero, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, -1)
	if err != nil {
		t.Fatalf("primer descuento: %v", err)
	}
	if primero.CuposDisponibles != 1 || primero.Estado != domain.Abierta {
		t.Fatalf("tras el primer descuento: %+v", primero)
	}

	segundo, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, -1)
	if err != nil {
		t.Fatalf("segundo descuento: %v", err)
	}
	if segundo.CuposDisponibles != 0 || segundo.Estado != domain.Llena {
		t.Fatalf("la ruta no quedó llena: %+v", segundo)
	}
	if documento := leerDocumento(t, ambiente, ruta.ID); documento.CuposDisponibles != 0 || documento.Estado != "llena" {
		t.Fatalf("documento tras agotar: %+v", documento)
	}

	if _, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, -1); !errors.Is(err, domain.ErrSinCupos) {
		t.Fatalf("descuento sin cupos: %v", err)
	}

	devolucion, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, 1)
	if err != nil {
		t.Fatalf("devolución: %v", err)
	}
	if devolucion.CuposDisponibles != 1 || devolucion.Estado != domain.Abierta {
		t.Fatalf("la ruta no se reabrió: %+v", devolucion)
	}

	completa, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, 1)
	if err != nil {
		t.Fatalf("segunda devolución: %v", err)
	}
	if completa.CuposDisponibles != 2 || completa.Estado != domain.Abierta {
		t.Fatalf("la ruta no volvió al total: %+v", completa)
	}

	if _, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, 1); !errors.Is(err, domain.ErrCuposExcedidos) {
		t.Fatalf("devolución por encima del total: %v", err)
	}
	if documento := leerDocumento(t, ambiente, ruta.ID); documento.CuposDisponibles != 2 || documento.Estado != "abierta" {
		t.Fatalf("el documento cambió con un ajuste rechazado: %+v", documento)
	}
}

func TestDevolverPorEncimaDelTotal(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 1)

	if _, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, 1); !errors.Is(err, domain.ErrCuposExcedidos) {
		t.Fatalf("se esperaba ErrCuposExcedidos, se obtuvo %v", err)
	}
	if documento := leerDocumento(t, ambiente, ruta.ID); documento.CuposDisponibles != 1 || documento.Estado != "abierta" {
		t.Fatalf("documento inesperado: %+v", documento)
	}
}

func TestCerrarImpideDevolverCupos(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 2)

	if err := ambiente.repo.Cerrar(context.Background(), ruta.ID, "usr-12"); err != nil {
		t.Fatalf("cerrar la ruta: %v", err)
	}
	if err := ambiente.repo.Cerrar(context.Background(), ruta.ID, "usr-12"); err != nil {
		t.Fatalf("el cierre debe ser idempotente: %v", err)
	}

	if _, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, 1); !errors.Is(err, domain.ErrRutaCerrada) {
		t.Fatalf("devolución a ruta cerrada: %v", err)
	}
	if _, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, -1); !errors.Is(err, domain.ErrSinCupos) {
		t.Fatalf("descuento en ruta cerrada: %v", err)
	}

	if documento := leerDocumento(t, ambiente, ruta.ID); documento.Estado != "cerrada" || documento.CuposDisponibles != 2 {
		t.Fatalf("documento final inesperado: %+v", documento)
	}
}

func TestDosSolicitudesPorElUltimoCupo(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 1)

	resultados := make([]error, 2)
	inicio := make(chan struct{})
	var espera sync.WaitGroup
	for i := 0; i < 2; i++ {
		espera.Add(1)
		go func(indice int) {
			defer espera.Done()
			<-inicio
			_, resultados[indice] = ambiente.repo.AjustarCupos(context.Background(), ruta.ID, -1)
		}(i)
	}
	close(inicio)
	espera.Wait()

	exitos, sinCupos := 0, 0
	for i, err := range resultados {
		switch {
		case err == nil:
			exitos++
		case errors.Is(err, domain.ErrSinCupos):
			sinCupos++
		default:
			t.Fatalf("solicitud %d devolvió %v", i, err)
		}
	}
	if exitos != 1 || sinCupos != 1 {
		t.Fatalf("se esperaba un éxito y un ErrSinCupos; hubo %d éxitos y %d sin cupos", exitos, sinCupos)
	}

	if documento := leerDocumento(t, ambiente, ruta.ID); documento.CuposDisponibles != 0 || documento.Estado != "llena" {
		t.Fatalf("documento final inesperado: %+v", documento)
	}
	final, err := ambiente.repo.Obtener(context.Background(), ruta.ID)
	if err != nil {
		t.Fatalf("Obtener() final: %v", err)
	}
	if final.CuposDisponibles != 0 || final.Estado != domain.Llena {
		t.Fatalf("ruta final inesperada: %+v", final)
	}
}

func TestAjustesMaximosDelContrato(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 6)

	descuento, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, -6)
	if err != nil {
		t.Fatalf("descuento máximo: %v", err)
	}
	if descuento.CuposDisponibles != 0 || descuento.Estado != domain.Llena {
		t.Fatalf("tras descontar 6: %+v", descuento)
	}

	devolucion, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, 6)
	if err != nil {
		t.Fatalf("devolución máxima: %v", err)
	}
	if devolucion.CuposDisponibles != 6 || devolucion.Estado != domain.Abierta {
		t.Fatalf("tras devolver 6: %+v", devolucion)
	}
}

func TestVeinteDescuentosPorUnCupo(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 1)

	const solicitudes = 20
	resultados := make([]error, solicitudes)
	inicio := make(chan struct{})
	var espera sync.WaitGroup
	for i := 0; i < solicitudes; i++ {
		espera.Add(1)
		go func(indice int) {
			defer espera.Done()
			<-inicio
			_, resultados[indice] = ambiente.repo.AjustarCupos(context.Background(), ruta.ID, -1)
		}(i)
	}
	close(inicio)
	espera.Wait()

	exitos, sinCupos := 0, 0
	for i, err := range resultados {
		switch {
		case err == nil:
			exitos++
		case errors.Is(err, domain.ErrSinCupos):
			sinCupos++
		default:
			t.Fatalf("solicitud %d devolvió %v", i, err)
		}
	}
	if exitos != 1 || sinCupos != solicitudes-1 {
		t.Fatalf("se esperaba un éxito y %d ErrSinCupos; hubo %d éxitos y %d sin cupos", solicitudes-1, exitos, sinCupos)
	}
	if documento := leerDocumento(t, ambiente, ruta.ID); documento.CuposDisponibles != 0 || documento.Estado != "llena" {
		t.Fatalf("documento final inesperado: %+v", documento)
	}
}

func TestConcurrenciaDevolucionYDescuentos(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 1)

	for iteracion := 0; iteracion < 10; iteracion++ {
		actual, err := ambiente.repo.Obtener(context.Background(), ruta.ID)
		if err != nil {
			t.Fatalf("iteración %d: Obtener() = %v", iteracion, err)
		}
		switch actual.CuposDisponibles {
		case 0:
		case 1:
			if _, err := ambiente.repo.AjustarCupos(context.Background(), ruta.ID, -1); err != nil {
				t.Fatalf("iteración %d: preparar llena = %v", iteracion, err)
			}
		default:
			t.Fatalf("iteración %d: cupos inesperados = %d", iteracion, actual.CuposDisponibles)
		}

		cuerpos := []int{1, -1, -1}
		resultados := make([]error, len(cuerpos))
		inicio := make(chan struct{})
		var espera sync.WaitGroup
		for i, delta := range cuerpos {
			espera.Add(1)
			go func(indice, delta int) {
				defer espera.Done()
				<-inicio
				_, resultados[indice] = ambiente.repo.AjustarCupos(context.Background(), ruta.ID, delta)
			}(i, delta)
		}
		close(inicio)
		espera.Wait()

		for i, err := range resultados {
			if err == nil {
				continue
			}
			if !errors.Is(err, domain.ErrSinCupos) &&
				!errors.Is(err, domain.ErrCuposExcedidos) &&
				!errors.Is(err, domain.ErrRutaCerrada) {
				t.Fatalf("iteración %d, solicitud %d devolvió %v", iteracion, i, err)
			}
		}
	}
}

func TestIndicesYDocumentoGeoJSON(t *testing.T) {
	ambiente := nuevoAmbiente(t)
	ruta := crearRuta(t, ambiente, 2)

	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()

	cursor, err := ambiente.repo.coleccion.Indexes().List(ctx)
	if err != nil {
		t.Fatalf("listar índices: %v", err)
	}
	var indices []struct {
		Nombre string `bson:"name"`
		Clave  bson.D `bson:"key"`
	}
	if err := cursor.All(ctx, &indices); err != nil {
		t.Fatalf("decodificar índices: %v", err)
	}
	encontrado := false
	for _, indice := range indices {
		if indice.Nombre != "trazado_2dsphere" {
			continue
		}
		for _, campo := range indice.Clave {
			if campo.Key == "trazado" && campo.Value == "2dsphere" {
				encontrado = true
			}
		}
	}
	if !encontrado {
		t.Fatalf("no existe el índice trazado_2dsphere: %+v", indices)
	}

	documento := leerDocumento(t, ambiente, ruta.ID)
	if documento.Trazado.Type != domain.TipoLineString || len(documento.Trazado.Coordinates) < 2 {
		t.Fatalf("trazado inesperado: %+v", documento.Trazado)
	}
	primero := documento.Trazado.Coordinates[0]
	if len(primero) != 2 || primero[0] != -74.0645 || primero[1] != 4.6486 {
		t.Fatalf("orden de coordenadas inesperado: %v", primero)
	}
	if documento.Origen.Punto.Coordinates[0] != -74.0645 || documento.Salida.Location() != time.UTC {
		t.Fatalf("documento inesperado: %+v", documento)
	}
}
