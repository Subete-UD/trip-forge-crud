package app

import (
	"context"
	"strings"
)

type claveContexto string

const claveRequestID claveContexto = "request-id"

// ConRequestID guarda el identificador de la solicitud para que los
// adaptadores salientes lo propaguen como X-Request-Id.
func ConRequestID(ctx context.Context, id string) context.Context {
	id = strings.TrimSpace(id)
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, claveRequestID, id)
}

// RequestIDDe lee el identificador de la solicitud del contexto.
func RequestIDDe(ctx context.Context) string {
	id, _ := ctx.Value(claveRequestID).(string)
	return id
}
