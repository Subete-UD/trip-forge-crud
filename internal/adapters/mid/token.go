package mid

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Subete-UD/trip-forge-crud/internal/app"
)

type tokensGateway struct {
	url, id, secreto string
	mu               sync.Mutex
	token            string
	vence            time.Time
}

// obtener reutiliza el token vigente, excepto cuando el gateway acaba de rechazarlo.
func (t *tokensGateway) obtener(ctx context.Context, cliente *http.Client, rechazado string) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.token != "" && t.token != rechazado && time.Now().Before(t.vence) {
		return t.token, nil
	}
	t.token = ""

	formulario := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {t.id},
		"client_secret": {t.secreto},
		"scope":         {"rutas:trazados"},
	}
	peticion, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, strings.NewReader(formulario.Encode()))
	if err != nil {
		return "", fmt.Errorf("%w: petición de token inválida", app.ErrDependenciaNoDisponible)
	}
	peticion.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	peticion.Header.Set("Accept", "application/json")
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		return "", fmt.Errorf("%w: gateway sin respuesta al pedir token", app.ErrDependenciaNoDisponible)
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: gateway respondió %d al pedir token", app.ErrDependenciaNoDisponible, respuesta.StatusCode)
	}

	const limite = 4096
	datos, err := io.ReadAll(io.LimitReader(respuesta.Body, limite+1))
	var emitido struct {
		Token    string `json:"access_token"`
		Vigencia int    `json:"expires_in"`
	}
	if err != nil || len(datos) > limite || json.Unmarshal(datos, &emitido) != nil || emitido.Token == "" {
		return "", fmt.Errorf("%w: gateway devolvió un token inválido", app.ErrDependenciaNoDisponible)
	}
	t.token = emitido.Token
	t.vence = time.Now().Add(time.Duration(emitido.Vigencia)*time.Second - 5*time.Second)
	return t.token, nil
}
