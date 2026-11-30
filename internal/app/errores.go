package app

import "errors"

var (
	// ErrSinRutaVial indica que el generador no encontró un trayecto entre los
	// puntos.
	ErrSinRutaVial = errors.New("no existe un trayecto vial entre los puntos")
	// ErrDependenciaNoDisponible indica que el generador no pudo responder.
	ErrDependenciaNoDisponible = errors.New("la dependencia no está disponible")
)
