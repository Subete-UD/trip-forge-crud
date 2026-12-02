// Package mid implementa el cliente del generador de trazados del MID.
package mid

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
	"github.com/Subete-UD/trip-forge-crud/internal/domain"
)

const (
	cabeceraRequestID = "X-Request-Id"

	// maxRespuesta acota cuánto se lee del MID para no consumir memoria con una
	// respuesta defectuosa.
	maxRespuesta = 4 << 20
)

// Generador llama al MID para obtener el trazado de una ruta.
type Generador struct {
	url     string
	cliente *http.Client
	tokens  *tokensGateway
}

// NuevoConGateway configura la generación con credenciales de servicio.
// El cliente HTTP rechaza redirecciones para conservar el destino configurado.
func NuevoConGateway(baseURL, clientID, clientSecret string, plazo time.Duration) (*Generador, error) {
	base, err := url.Parse(strings.TrimRight(strings.TrimSpace(baseURL), "/"))
	if err != nil ||
		base == nil ||
		(base.Scheme != "http" && base.Scheme != "https") ||
		base.Host == "" ||
		base.User != nil ||
		base.ForceQuery ||
		base.RawQuery != "" ||
		base.Fragment != "" ||
		plazo <= 0 {
		return nil, errors.New("mid vial: URL o plazo inválido")
	}
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" {
		return nil, errors.New("mid vial: MID_CLIENT_ID y MID_CLIENT_SECRET son obligatorios con GATEWAY_URL")
	}
	gateway := strings.TrimRight(base.String(), "/")
	return &Generador{
		url:    gateway + "/rutas-mid/interno/trazados",
		tokens: &tokensGateway{url: gateway + "/token", id: clientID, secreto: clientSecret},
		cliente: &http.Client{
			Timeout: plazo,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

var _ app.GeneradorTrazado = (*Generador)(nil)

// Generar pide el trazado al MID. Un 422 significa que no hay trayecto vial;
// cualquier otro estado distinto de 200 es una dependencia no disponible. La
// geometría recibida se valida con el dominio antes de devolverla.
func (g *Generador) Generar(ctx context.Context, origen, destino domain.Punto) (domain.LineString, error) {
	cuerpo, err := json.Marshal(map[string]any{"origen": origen, "destino": destino})
	if err != nil {
		return domain.LineString{}, fmt.Errorf("%w: petición interna inválida", app.ErrDependenciaNoDisponible)
	}
	ctx, cancelar := context.WithTimeout(ctx, g.cliente.Timeout)
	defer cancelar()
	respuesta, err := g.pedirTrazado(ctx, cuerpo)
	if err != nil {
		return domain.LineString{}, err
	}
	defer respuesta.Body.Close()

	if respuesta.StatusCode == http.StatusUnprocessableEntity {
		return domain.LineString{}, app.ErrSinRutaVial
	}
	if respuesta.StatusCode != http.StatusOK {
		return domain.LineString{}, fmt.Errorf("%w: MID vial respondió %d", app.ErrDependenciaNoDisponible, respuesta.StatusCode)
	}

	datos, err := io.ReadAll(io.LimitReader(respuesta.Body, maxRespuesta+1))
	if err != nil || len(datos) > maxRespuesta {
		return domain.LineString{}, fmt.Errorf("%w: respuesta del MID demasiado grande o ilegible", app.ErrDependenciaNoDisponible)
	}
	var trazado domain.LineString
	if err := json.Unmarshal(datos, &trazado); err != nil {
		return domain.LineString{}, fmt.Errorf("%w: MID devolvió un trazado inválido", app.ErrDependenciaNoDisponible)
	}
	if err := domain.ValidarTrazado(trazado); err != nil {
		return domain.LineString{}, fmt.Errorf("%w: MID devolvió un trazado inválido", app.ErrDependenciaNoDisponible)
	}
	return trazado, nil
}

func (g *Generador) pedirTrazado(ctx context.Context, cuerpo []byte) (*http.Response, error) {
	token, err := g.tokens.obtener(ctx, g.cliente, "")
	if err != nil {
		return nil, err
	}
	respuesta, err := g.enviarTrazado(ctx, cuerpo, token)
	if err != nil || respuesta.StatusCode != http.StatusUnauthorized {
		return respuesta, err
	}
	respuesta.Body.Close()

	token, err = g.tokens.obtener(ctx, g.cliente, token)
	if err != nil {
		return nil, err
	}
	return g.enviarTrazado(ctx, cuerpo, token)
}

func (g *Generador) enviarTrazado(ctx context.Context, cuerpo []byte, token string) (*http.Response, error) {
	peticion, err := http.NewRequestWithContext(ctx, http.MethodPost, g.url, bytes.NewReader(cuerpo))
	if err != nil {
		return nil, fmt.Errorf("%w: petición interna inválida", app.ErrDependenciaNoDisponible)
	}
	peticion.Header.Set("Content-Type", "application/json")
	peticion.Header.Set("Accept", "application/json")
	peticion.Header.Set("Authorization", "Bearer "+token)
	if id := app.RequestIDDe(ctx); id != "" {
		peticion.Header.Set(cabeceraRequestID, id)
	}
	respuesta, err := g.cliente.Do(peticion)
	if err != nil {
		return nil, fmt.Errorf("%w: MID vial sin respuesta", app.ErrDependenciaNoDisponible)
	}
	return respuesta, nil
}
