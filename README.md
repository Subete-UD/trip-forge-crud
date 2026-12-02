# trip-forge-crud

API CRUD de rutas del grupo A (Súbete, Rutas y conductores). Es la única dueña de MongoDB: publica, consulta, edita y cierra rutas, y descuenta cupos de forma atómica para que dos reservas no compren el último asiento.

Lenguaje y framework HTTP del grupo: **Go 1.27 y chi v5**.

## Arquitectura

![Arquitectura hexagonal del CRUD de rutas](docs/arquitectura.svg)

Las dependencias apuntan hacia adentro: `adapters` usa `app`, `app` usa `domain`. Los puertos (`AlmacenRutas`, `GeneradorTrazado`, `AlmacenSemilla`) los declara `app`; Mongo, el cliente del MID y el servidor HTTP los implementan.

`internal/arquitectura_test.go` falla si `domain` importa HTTP, chi, Mongo o los adaptadores, o si `app` importa los adaptadores.

## Endpoints

| Método y ruta | Qué hace | Historia |
| --- | --- | --- |
| `POST /rutas` | Publica una ruta | R-HU1 |
| `GET /rutas`, `GET /rutas/{id}` | Lista con filtros y consulta | R-HU1 |
| `PUT /rutas/{id}`, `DELETE /rutas/{id}` | Edita o cierra (cierre lógico) | R-HU3 |
| `PATCH /rutas/{id}/cupos` | Suma o resta cupos de forma atómica | R-HU2 |
| `GET /health` | Estado | |

Contrato completo en [`api/rutas-crud.openapi.yaml`](api/rutas-crud.openapi.yaml). Errores con formato `{codigo, mensaje, detalle}` y coordenadas como `[longitud, latitud]`. El contrato declara OAuth2 `clientCredentials` con `rutas:leer` y `rutas:escribir`; el token lo valida el gateway.

## Instalación y ejecución

Instala Go 1.27 y ten una instancia de MongoDB 8 disponible. `go mod download` descarga las dependencias fijadas en [`go.mod`](go.mod).

| Dependencia directa | Uso |
| --- | --- |
| `github.com/go-chi/chi/v5` | Enrutamiento HTTP y middleware. |
| `go.mongodb.org/mongo-driver/v2` | Conexión a MongoDB, índices geoespaciales y actualizaciones atómicas de cupos. |

El driver trae dependencias transitivas para compresión (`klauspost/compress`), autenticación SCRAM (`xdg-go/scram`), normalización de credenciales (`xdg-go/stringprep`), claves PKCS#8 (`youmark/pkcs8`), criptografía (`x/crypto`), sincronización (`x/sync`) y procesamiento de texto Unicode (`x/text`).

Copia [`.env.example`](.env.example) a `.env` y ajusta los valores. Los binarios Go leen el entorno del proceso. En Bash, exporta las asignaciones con `set -a; source ./.env; set +a` o define las variables en tu shell. Usa dos terminales para arrancar el servicio y comprobarlo.

```bash
go mod download
go run ./cmd/rutas-crud
curl --fail http://127.0.0.1:8081/health
```

### Datos semilla

`go run ./cmd/seed` carga 15 rutas, de `ruta-0001` a `ruta-0015`, con conductores `usr-01` a `usr-12`. [Datos de la semilla](cmd/seed/semilla.go)

Los identificadores de conductor existen en la semilla de Perfiles. Los responsables de `ruta-0001`, `ruta-0005` a `ruta-0008` y `ruta-0010` a `ruta-0012` figuran únicamente como pasajeros. Queda por acordar con Perfiles si se reasignan esas rutas o se ajustan los roles.

`SEED_FORCE=1 go run ./cmd/seed` permite reemplazar rutas semilla modificadas, incluso si tienen cupos comprometidos. Úsalo para restaurar datos de demostración después de confirmar que no hay reservas activas.

### Docker

```bash
docker build -t crud .
docker run --rm -p 127.0.0.1:8081:8080 \
  --env-file .env \
  -e HTTP_ADDR=:8080 \
  -e MONGODB_URI=mongodb://host.docker.internal:27017 \
  crud
```

La imagen es multi-stage, usa distroless y corre como `nonroot`.

## Pruebas

```bash
go vet ./...
go test ./...
MONGODB_TEST_URI=mongodb://127.0.0.1:27017 go test -race ./...
MONGODB_TEST_URI=mongodb://127.0.0.1:27017 go test -v ./internal/adapters/mongo -run '^TestDosSolicitudesPorElUltimoCupo$'
npx --yes @apidevtools/swagger-cli@4.0.4 validate api/rutas-crud.openapi.yaml
```

Las pruebas con Mongo se omiten si falta `MONGODB_TEST_URI`. La prueba del último cupo ejecuta dos descuentos concurrentes en MongoDB y verifica que uno tenga éxito y el otro devuelva `sin_cupos`. Las pruebas HTTP de integración también comprueban el `409` y el ajuste de cupos en concurrencia. En Windows, `-race` requiere cgo y un compilador C compatible. [Ejecución alternativa en Docker](AGENTS.md#verificación)

### CI

`.github/workflows/ci.yml` corre en cada pull request:

- `verify`: formato, contrato OpenAPI, `go vet`, `go test -race` con Mongo 8 y build.
- `image`: construye la imagen sin publicarla.
- `deploy`: al fusionar el PR a `main`, publica en ECR, actualiza ECS y verifica `/health`.

Eventos del pipeline: `pull_request` y el `workflow_dispatch` que inicia el despliegue desde `main` tras la fusión. [Workflow de CI y despliegue](.github/workflows/ci.yml)

## Integración con el clúster

Este CRUD es parte del **Grupo A (Rutas y conductores)** del clúster Súbete. Es la única fuente de verdad para rutas y cupos:

- **MID Rutas** (mismo grupo): consulta rutas para búsqueda compatible y panel del conductor.
- **MID Reservas** (Grupo C): consulta `GET /rutas/{id}` y descuenta cupos con `PATCH /rutas/{id}/cupos` al reservar.
- Cuando se solicita un trazado automático, el CRUD llama al MID a través de KrakenD con `rutas:trazados`. El MID consume openrouteservice. [Ficha del API de tercero del grupo](https://github.com/Subete-UD/trip-forge-mid#api-de-tercero-openrouteservice)

KrakenD valida el JWT y agrega `X-Gateway-Secret` a las peticiones de negocio. El CRUD toma la identidad del conductor de `X-Usuario-Id`. [Arquitectura y flujo del clúster](https://github.com/Subete-UD/Cluster-Subete-viajes-compartidos/blob/main/GATEWAY.md#arquitectura-y-flujo)

## Variables de entorno

| Variable | Para qué |
| --- | --- |
| `HTTP_ADDR` | Dirección de escucha (`127.0.0.1:8081` en local y `:8080` en Docker) |
| `MONGODB_URI`, `MONGODB_DB` | Conexión a Mongo (`mongodb://127.0.0.1:27017` y `trip_forge` en local) |
| `MID_TIMEOUT_MS` | Plazo de la generación de trazado, incluida la autenticación (5000 ms) |
| `GATEWAY_URL`, `MID_CLIENT_ID`, `MID_CLIENT_SECRET` | URL de KrakenD y credenciales para generar trazados en el clúster. El emisor debe conceder `rutas:trazados` |
| `GATEWAY_SECRET` | Valor esperado en `X-Gateway-Secret`. Puede quedar vacío en desarrollo aislado. |
| `CORS_ORIGINS` | Orígenes permitidos |
| `MONGODB_TEST_URI` | Mongo para las pruebas de integración; si falta, se omiten |
| `SEED_FORCE` | `1` permite reemplazar rutas que cambiaron al sembrar |

## Equipo y aportes

| Integrante | Aportes al CRUD | PRs propios y revisiones |
| --- | --- | --- |
| Jhojan Aragón (`@Jhojan98`) | Persistencia de rutas, cupos atómicos, 15 rutas semilla y despliegue a ECS. | [Persistencia y cupos #22](https://github.com/Subete-UD/trip-forge-crud/pull/22), [semilla #25](https://github.com/Subete-UD/trip-forge-crud/pull/25), [despliegue #41](https://github.com/Subete-UD/trip-forge-crud/pull/41), [revisión de #47](https://github.com/Subete-UD/trip-forge-crud/pull/47) |
| Yader Quiroga (`@YeyoDev99`) | Documentó la integración con el clúster, corrigió el ejemplo de Docker y revisó la cabecera del gateway y el despliegue. | [Integración y Docker #47](https://github.com/Subete-UD/trip-forge-crud/pull/47), [revisión de #46](https://github.com/Subete-UD/trip-forge-crud/pull/46), [revisión de #41](https://github.com/Subete-UD/trip-forge-crud/pull/41) |
| Kevin Emmanuel Tovar Lizarazo (`@kevintovar01`) | Pruebas de integración HTTP con MongoDB, validación de trazados y comprobación de límites de arquitectura. | [Validación #35](https://github.com/Subete-UD/trip-forge-crud/pull/35), [pruebas #36](https://github.com/Subete-UD/trip-forge-crud/pull/36), [arquitectura #39](https://github.com/Subete-UD/trip-forge-crud/pull/39), [revisión de #45](https://github.com/Subete-UD/trip-forge-crud/pull/45) |

El grupo usa Scrumban con un límite de dos tareas en curso por persona. La regla de trabajo es enlazar el issue en cada PR con `Closes #N`. La rama `main` exige una aprobación y los controles `tarea`, `verify`, `image` y `sin-coautor`. [Tablero](https://github.com/orgs/Subete-UD/projects/2) · [Ejemplo de PR revisado y enlazado](https://github.com/Subete-UD/trip-forge-crud/pull/41)

## Despliegue en AWS

Amazon ECS Express Mode ejecuta el contenedor en Fargate y proporciona una URL HTTPS pública para el servicio. Las imágenes de ECS se publican en Amazon ECR. También se publican en GHCR para el Compose del proyecto. Las credenciales temporales de GitHub Actions se obtienen por OIDC en el entorno `production-runtime`.

ECS Express Mode permite ejecutar una tarea Fargate dimensionada para la demostración con HTTPS y comprobaciones de salud administradas.

- [Gateway KrakenD en Azure](https://subete-gateway.agreeablepebble-3a7f22fc.mexicocentral.azurecontainerapps.io/__health)
- [Salud del CRUD a través del gateway](https://subete-gateway.agreeablepebble-3a7f22fc.mexicocentral.azurecontainerapps.io/rutas-crud/health)
- [Salud del CRUD en ECS](https://ru-e1dd8526238045418a0dae11ae5dfa46.ecs.us-east-1.on.aws/health)
- [Ejecución del despliegue con prueba de humo](https://github.com/Subete-UD/trip-forge-crud/actions/runs/46792919890)

- Al abrir o actualizar un PR hacia `main`, Actions valida Go y OpenAPI, ejecuta las pruebas y construye la imagen.
- Al fusionarlo, Actions inicia automáticamente el despliegue desde `main`. El job publica la imagen con el SHA fusionado, actualiza `rutas-crud` en ECS y comprueba que `/health` devuelva HTTP 200.

En GitHub, abre **Settings → Environments → production-runtime**. Guarda los valores normales en **Variables** y las credenciales en **Secrets**. Cada despliegue aplica los valores gestionados y actualiza los parámetros cifrados de AWS cuando cambian. La revisión de ECS guarda las referencias de SSM. Las claves opcionales se activan con la configuración correspondiente.

- Variables gestionadas: `HTTP_ADDR`, `MONGODB_DB`, `CORS_ORIGINS`, `GATEWAY_URL`, `MID_CLIENT_ID`.
- Secretos gestionados: `GATEWAY_SECRET`, `MONGODB_URI`, `MID_CLIENT_SECRET`.

El secreto compartido `GATEWAY_SECRET` se sincroniza desde este repositorio. El MID usa el mismo parámetro de AWS. Coordina el despliegue de ambos servicios al rotarlo. Para generar trazados en producción, define `GATEWAY_URL`, `MID_CLIENT_ID` y `MID_CLIENT_SECRET` con un cliente de alcance `rutas:trazados`.
