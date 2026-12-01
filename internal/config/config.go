// Package config reads the CRUD service configuration from the environment.
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defectoHTTPAddr = "127.0.0.1:8081"
	defectoMongoURI = "mongodb://127.0.0.1:27017"
	defectoMongoDB  = "trip_forge"
	defectoMIDURL   = "http://127.0.0.1:8082"
	defectoMIDPlazo = 5 * time.Second
)

var defectoCORS = []string{
	"http://127.0.0.1:8090",
	"http://localhost:8090",
}

// Config es la configuración de ejecución del CRUD. Las variables ausentes o
// vacías toman el valor por defecto documentado en .env.example.
type Config struct {
	HTTPAddr      string
	MongoDBURI    string
	MongoDBDB     string
	MIDURL        string
	MIDTimeout    time.Duration
	GatewayURL    string
	MIDClientID   string
	MIDSecret     string
	GatewaySecret string
	CORSOrigins   []string
}

// Leer construye la configuración desde el entorno del proceso.
func Leer() Config {
	return Config{
		HTTPAddr:      variable("HTTP_ADDR", defectoHTTPAddr),
		MongoDBURI:    variable("MONGODB_URI", defectoMongoURI),
		MongoDBDB:     variable("MONGODB_DB", defectoMongoDB),
		MIDURL:        variable("MID_URL", defectoMIDURL),
		MIDTimeout:    plazoMID(),
		GatewayURL:    variable("GATEWAY_URL", ""),
		MIDClientID:   variable("MID_CLIENT_ID", ""),
		MIDSecret:     variable("MID_CLIENT_SECRET", ""),
		GatewaySecret: strings.TrimSpace(os.Getenv("GATEWAY_SECRET")),
		CORSOrigins:   origenesCORS(),
	}
}

// Advertencias lista las condiciones de la configuración que no impiden arrancar pero que
// conviene ver en el log. Sin GATEWAY_SECRET el servicio queda abierto: no exige la cabecera
// del gateway y cualquiera puede enviar un X-Usuario-Id.
func (c Config) Advertencias() []string {
	var avisos []string
	if c.GatewaySecret == "" {
		avisos = append(avisos, "GATEWAY_SECRET está vacío: no se exige X-Gateway-Secret y cualquier X-Usuario-Id se acepta; solo para desarrollo local")
	}
	return avisos
}

func variable(nombre, defecto string) string {
	if valor := strings.TrimSpace(os.Getenv(nombre)); valor != "" {
		return valor
	}
	return defecto
}

// plazoMID acepta milisegundos positivos. Un valor inválido no impide el
// arranque: el servicio vuelve al plazo por defecto.
func plazoMID() time.Duration {
	crudo := strings.TrimSpace(os.Getenv("MID_TIMEOUT_MS"))
	if crudo == "" {
		return defectoMIDPlazo
	}
	valor, err := strconv.Atoi(crudo)
	if err != nil || valor <= 0 {
		return defectoMIDPlazo
	}
	return time.Duration(valor) * time.Millisecond
}

// origenesCORS normaliza una lista separada por comas. El comodín no se
// acepta: los orígenes permitidos deben ser exactos. Una lista sin orígenes
// válidos vuelve al visor local por defecto.
func origenesCORS() []string {
	crudo := strings.TrimSpace(os.Getenv("CORS_ORIGINS"))
	if crudo == "" {
		return append([]string(nil), defectoCORS...)
	}

	var permitidos []string
	for _, parte := range strings.Split(crudo, ",") {
		origen := strings.TrimRight(strings.TrimSpace(parte), "/")
		if origen == "" || origen == "*" {
			continue
		}
		permitidos = append(permitidos, origen)
	}
	if len(permitidos) == 0 {
		return append([]string(nil), defectoCORS...)
	}
	return permitidos
}
