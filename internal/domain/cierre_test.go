package domain

import (
	"errors"
	"testing"
)

func TestValidarCierre(t *testing.T) {
	casos := []struct {
		nombre string
		ruta   Ruta
		err    error
	}{
		{"abierta sin comprometidos", rutaConComprometidos(t, 3, 3), nil},
		{"abierta con comprometidos", rutaConComprometidos(t, 3, 2), ErrReservasActivas},
		{"llena", rutaConComprometidos(t, 2, 0), ErrReservasActivas},
		{"cerrada", func() Ruta {
			ruta := rutaConComprometidos(t, 3, 3)
			ruta.Estado = Cerrada
			return ruta
		}(), nil},
		{"cerrada con comprometidos", func() Ruta {
			ruta := rutaConComprometidos(t, 3, 1)
			ruta.Estado = Cerrada
			return ruta
		}(), ErrReservasActivas},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if err := ValidarCierre(caso.ruta); !errors.Is(err, caso.err) {
				t.Fatalf("ValidarCierre() = %v, se esperaba %v", err, caso.err)
			}
		})
	}
}
