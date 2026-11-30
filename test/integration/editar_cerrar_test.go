package integration

import (
	"net/http"
	"testing"
)

// R-HU3: el conductor edita o cierra su ruta, pero sin dejar pasajeros colgados.
func TestEditarSoloLoPuedeHacerElDueno(t *testing.T) {
	a := nuevoAmbiente(t)
	r := a.crear(t, "usr-12", 3)

	propia := a.peticion(t, http.MethodPut, "/rutas/"+r.ID, cuerpoEdicion(3, 15000), "usr-12")
	if propia.estado != http.StatusOK || propia.ruta(t).PrecioTotal != 15000 {
		t.Fatalf("PUT del dueño = %d: %s", propia.estado, propia.cuerpo)
	}
	ajena := a.peticion(t, http.MethodPut, "/rutas/"+r.ID, cuerpoEdicion(3, 9000), "usr-99")
	if ajena.estado != http.StatusForbidden || ajena.codigo(t) != "no_autorizado" {
		t.Errorf("PUT de otro usuario = %d %s, se esperaba 403 no_autorizado", ajena.estado, ajena.cuerpo)
	}
	if a.obtener(t, r.ID).PrecioTotal != 15000 {
		t.Error("el PUT de otro usuario no debía cambiar el precio")
	}
	inexistente := a.peticion(t, http.MethodPut, "/rutas/ruta-no-existe", cuerpoEdicion(3, 9000), "usr-12")
	if inexistente.estado != http.StatusNotFound || inexistente.codigo(t) != "no_encontrada" {
		t.Errorf("PUT de una ruta inexistente = %d %s, se esperaba 404 no_encontrada", inexistente.estado, inexistente.cuerpo)
	}
}

func TestEditarNoPermiteBajarLosCuposPorDebajoDeLosComprometidos(t *testing.T) {
	a := nuevoAmbiente(t)
	r := a.crear(t, "usr-12", 3)
	if a.ajustar(t, r.ID, -2).estado != http.StatusOK { // dos cupos comprometidos, uno libre
		t.Fatal("no se pudieron descontar dos cupos")
	}

	bajo := a.peticion(t, http.MethodPut, "/rutas/"+r.ID, cuerpoEdicion(1, 12000), "usr-12")
	if bajo.estado != http.StatusConflict || bajo.codigo(t) != "reservas_activas" {
		t.Fatalf("PUT con menos cupos que los comprometidos = %d %s, se esperaba 409 reservas_activas", bajo.estado, bajo.cuerpo)
	}
	justo := a.peticion(t, http.MethodPut, "/rutas/"+r.ID, cuerpoEdicion(2, 12000), "usr-12")
	if justo.estado != http.StatusOK {
		t.Fatalf("PUT con exactamente los comprometidos = %d: %s", justo.estado, justo.cuerpo)
	}
	// Los cupos comprometidos se conservan y la ruta queda llena al no haber cupos libres.
	if editada := justo.ruta(t); editada.CuposTotales != 2 || editada.CuposDisponibles != 0 || editada.Estado != "llena" {
		t.Errorf("ruta editada = %+v, se esperaban 2 totales, 0 disponibles y estado llena", editada)
	}
}

func TestCerrarConReservasDa409YSinReservasCierraDeFormaIdempotente(t *testing.T) {
	a := nuevoAmbiente(t)
	r := a.crear(t, "usr-12", 3)
	a.ajustar(t, r.ID, -1)

	conReservas := a.peticion(t, http.MethodDelete, "/rutas/"+r.ID, nil, "usr-12")
	if conReservas.estado != http.StatusConflict || conReservas.codigo(t) != "reservas_activas" {
		t.Fatalf("DELETE con cupos comprometidos = %d %s, se esperaba 409 reservas_activas", conReservas.estado, conReservas.cuerpo)
	}
	if a.obtener(t, r.ID).Estado == "cerrada" {
		t.Fatal("una ruta con reservas no debe cerrarse")
	}

	if a.ajustar(t, r.ID, 1).estado != http.StatusOK { // la reserva se cancela y el cupo vuelve
		t.Fatal("no se pudo devolver el cupo")
	}
	ajena := a.peticion(t, http.MethodDelete, "/rutas/"+r.ID, nil, "usr-99")
	if ajena.estado != http.StatusForbidden {
		t.Errorf("DELETE de otro usuario = %d, se esperaba 403", ajena.estado)
	}
	for i := 1; i <= 2; i++ { // cerrar dos veces no falla
		if cierre := a.peticion(t, http.MethodDelete, "/rutas/"+r.ID, nil, "usr-12"); cierre.estado != http.StatusNoContent {
			t.Fatalf("DELETE número %d = %d: %s, se esperaba 204", i, cierre.estado, cierre.cuerpo)
		}
	}
	if a.obtener(t, r.ID).Estado != "cerrada" {
		t.Error("la ruta debía quedar cerrada y seguir consultable (cierre lógico)")
	}

	edicion := a.peticion(t, http.MethodPut, "/rutas/"+r.ID, cuerpoEdicion(3, 12000), "usr-12")
	if edicion.estado != http.StatusConflict || edicion.codigo(t) != "ruta_cerrada" {
		t.Errorf("PUT de una ruta cerrada = %d %s, se esperaba 409 ruta_cerrada", edicion.estado, edicion.cuerpo)
	}
	descuento := a.ajustar(t, r.ID, -1)
	if descuento.estado != http.StatusConflict || descuento.codigo(t) != "sin_cupos" {
		t.Errorf("descontar de una ruta cerrada = %d %s, se esperaba 409 sin_cupos", descuento.estado, descuento.cuerpo)
	}
}
