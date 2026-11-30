package app

import "errors"

var (
	// ErrSinRutaVial indica que el generador no encontró un trayecto entre los
	// puntos.
	ErrSinRutaVial = errors.New("no existe un trayecto vial entre los puntos")
	// ErrDependenciaNoDisponible indica que el generador no pudo responder.
	ErrDependenciaNoDisponible = errors.New("la dependencia no está disponible")
	// ErrAlmacenNoDisponible indica que la base de datos no respondió: sin conexión, sin
	// servidor elegible o plazo agotado. El transporte lo traduce en un 503.
	ErrAlmacenNoDisponible = errors.New("el almacén no está disponible")
)
