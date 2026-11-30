package domain

import (
	"errors"
	"testing"
)

func TestValidarDelta(t *testing.T) {
	for _, delta := range []int{-6, -1, 1, 6} {
		if err := ValidarDelta(delta); err != nil {
			t.Errorf("delta %d debería ser válido: %v", delta, err)
		}
	}
	for _, delta := range []int{0, -7, 7, 100} {
		err := ValidarDelta(delta)
		var validacion *ErrorValidacion
		if !errors.As(err, &validacion) {
			t.Errorf("delta %d debería ser inválido, se obtuvo %v", delta, err)
			continue
		}
		if validacion.Campo != "delta" {
			t.Errorf("delta %d reportó el campo %q", delta, validacion.Campo)
		}
	}
}
