package integration

import (
	"io"
	"log"
	"os"
	"testing"
)

// El router registra cada petición; en las pruebas solo estorba.
func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}
