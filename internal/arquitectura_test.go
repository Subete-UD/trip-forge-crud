package internal

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// Las dependencias apuntan hacia adentro: adapters usa app y app usa domain.
// El dominio no puede conocer HTTP, chi, Mongo ni los adaptadores. La capa de
// aplicación no puede conocer los adaptadores.
func TestDomainNoDependeDeAdaptadoresNiInfraestructura(t *testing.T) {
	verificarPaquete(t, "domain", []string{
		"github.com/Subete-UD/trip-forge-crud/internal/adapters",
		"github.com/Subete-UD/trip-forge-crud/internal/app",
		"net/http",
		"github.com/go-chi/chi",
		"go.mongodb.org/mongo-driver",
	})
}

func TestAppNoDependeDeAdaptadores(t *testing.T) {
	verificarPaquete(t, "app", []string{
		"github.com/Subete-UD/trip-forge-crud/internal/adapters",
		"net/http",
		"github.com/go-chi/chi",
		"go.mongodb.org/mongo-driver",
	})
}

func verificarPaquete(t *testing.T, paquete string, prohibidos []string) {
	t.Helper()
	archivos, err := filepath.Glob(filepath.Join(paquete, "*.go"))
	if err != nil {
		t.Fatalf("buscar archivos de %s: %v", paquete, err)
	}
	if len(archivos) == 0 {
		t.Fatalf("no se encontraron archivos en %s", paquete)
	}

	for _, archivo := range archivos {
		if strings.HasSuffix(archivo, "_test.go") {
			continue
		}
		fuente, err := parser.ParseFile(token.NewFileSet(), archivo, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parsear %s: %v", archivo, err)
		}
		for _, importado := range fuente.Imports {
			ruta := strings.Trim(importado.Path.Value, `"`)
			for _, prohibido := range prohibidos {
				if ruta == prohibido || strings.HasPrefix(ruta, prohibido+"/") {
					t.Errorf("%s importa %q, prohibido por la regla hexagonal", archivo, ruta)
				}
			}
		}
	}
}
