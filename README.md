# trip-forge-crud

API CRUD de rutas del grupo A (Súbete, Rutas y conductores). Es la única dueña de MongoDB: publica, consulta, edita y cierra rutas, y descuenta cupos de forma atómica para que dos reservas no compren el último asiento.

> **Estado:** implementación hexagonal completa con dominio, casos de uso, adaptadores Mongo/HTTP/MID y semilla de demostración. El avance está en el [tablero](https://github.com/orgs/Subete-UD/projects/2).

## Arquitectura

![Arquitectura hexagonal del CRUD de rutas](docs/arquitectura.svg)

Las dependencias apuntan hacia adentro: `adapters` usa `app`, `app` usa `domain`. Los puertos (`AlmacenRutas`, `GeneradorTrazado`, `AlmacenSemilla`) los declara `app`; Mongo, el cliente del MID y el servidor HTTP los implementan.

`internal/arquitectura_test.go` falla si `domain` importa HTTP, chi, Mongo o los adaptadores, o si `app` importa los adaptadores.

Infraestructura, despliegue y variables: [docs/infraestructura.md](docs/infraestructura.md).

## Endpoints

| Método y ruta | Qué hace | Historia |
| --- | --- | --- |
| `POST /rutas` | Publica una ruta | R-HU1 |
| `GET /rutas`, `GET /rutas/{id}` | Lista con filtros y consulta | R-HU1 |
| `PUT /rutas/{id}`, `DELETE /rutas/{id}` | Edita o cierra (cierre lógico) | R-HU3 |
| `PATCH /rutas/{id}/cupos` | Suma o resta cupos de forma atómica | R-HU2 |
| `GET /health` | Estado | |

Contrato completo en [`api/rutas-crud.openapi.yaml`](api/rutas-crud.openapi.yaml). Errores con formato `{codigo, mensaje, detalle}` y coordenadas como `[longitud, latitud]`. El contrato declara OAuth2 `clientCredentials` con `rutas:leer` y `rutas:escribir`; el token lo valida el gateway.

## Ejecutar y probar

```bash
go test -race ./...        # las pruebas con Mongo exigen MONGODB_TEST_URI
go run ./cmd/rutas-crud    # escucha en :8081
go run ./cmd/seed          # carga las 15 rutas de demostración
SEED_FORCE=1 go run ./cmd/seed  # reemplaza rutas que ya cambiaron
```

En Windows, `-race` requiere cgo. Si no está disponible, ejecuta las pruebas en el contenedor que describe [`AGENTS.md`](AGENTS.md).

### Docker

```bash
docker build -t crud .
docker run --rm -p 8081:8081 \
  -e HTTP_ADDR=:8081 \
  -e MONGODB_URI=mongodb://host.docker.internal:27017 \
  crud
```

La imagen es multi-stage, usa distroless y corre como `nonroot`.

### CI

`.github/workflows/ci.yml` corre en cada pull request:

- `verify`: formato, contrato OpenAPI, `go vet`, `go test -race` con Mongo 8 y build.
- `image`: construye la imagen sin publicarla.
- `deploy`: al fusionar el PR a `main`, publica en ECR, actualiza ECS y verifica `/health`.

No hay jobs disparados por `push`.

Para levantarlo junto con el MID y Mongo, usa [trip-forge-infra](https://github.com/Subete-UD/trip-forge-infra).

## Integración con el clúster

Este CRUD es parte del **Grupo A (Rutas y conductores)** del clúster Súbete. Es la única fuente de verdad para rutas y cupos:

- **MID Rutas** (mismo grupo): consulta rutas para búsqueda compatible y panel del conductor.
- **MID Reservas** (Grupo C): consulta `GET /rutas/{id}` y descuenta cupos con `PATCH /rutas/{id}/cupos` al reservar.

Ver [arquitectura del clúster completo](https://github.com/Subete-UD/trip-forge-infra/blob/main/docs/arquitectura-cluster.svg) y [matriz de integraciones](https://github.com/Subete-UD/trip-forge-infra#matriz-de-integraciones) para detalles.

## Variables de entorno

| Variable | Para qué |
| --- | --- |
| `HTTP_ADDR` | Dirección de escucha (`:8081`) |
| `MONGODB_URI`, `MONGODB_DB` | Conexión a Mongo |
| `MID_TIMEOUT_MS` | Plazo de la generación de trazado, incluida la autenticación |
| `GATEWAY_URL`, `MID_CLIENT_ID`, `MID_CLIENT_SECRET` | URL de KrakenD y credenciales para generar trazados en el clúster. El emisor debe conceder `rutas:trazados` |
| `GATEWAY_SECRET` | Valor esperado en `X-Gateway-Secret` |
| `CORS_ORIGINS` | Orígenes permitidos |
| `MONGODB_TEST_URI` | Mongo para las pruebas de integración; si falta, se omiten |
| `SEED_FORCE` | `1` permite reemplazar rutas que cambiaron al sembrar |

## Equipo

Mantiene Jhojan Aragón (`@Jhojan98`). Revisa Yader Quiroga (`@YeyoDev99`). Todo cambio entra por PR que enlaza una tarea (`Closes #N`).

## Despliegue en AWS

Amazon ECS Express Mode ejecuta el contenedor en Fargate y proporciona una URL HTTPS pública para el servicio. Las imágenes de ECS se publican en Amazon ECR. También se publican en GHCR para el Compose del proyecto. Las credenciales temporales de GitHub Actions se obtienen por OIDC en el entorno `production-runtime`.

- Al abrir o actualizar un PR hacia `main`, Actions valida Go y OpenAPI, ejecuta las pruebas y construye la imagen.
- Al fusionarlo, Actions inicia automáticamente el despliegue desde `main`. El job publica la imagen con el SHA fusionado, actualiza `rutas-crud` en ECS y comprueba que `/health` devuelva HTTP 200.

En GitHub, abre **Settings → Environments → production-runtime**. Guarda los valores normales en **Variables** y las credenciales en **Secrets**. Cada despliegue aplica los valores gestionados y actualiza los parámetros cifrados de AWS cuando cambian. La revisión de ECS guarda las referencias de SSM. Las claves opcionales se activan con la configuración correspondiente.

- Variables gestionadas: `HTTP_ADDR`, `MONGODB_DB`, `CORS_ORIGINS`, `GATEWAY_URL`, `MID_CLIENT_ID`.
- Secretos gestionados: `GATEWAY_SECRET`, `MONGODB_URI`, `MID_CLIENT_SECRET`.

El secreto compartido `GATEWAY_SECRET` se sincroniza desde este repositorio. El MID usa el mismo parámetro de AWS. Coordina el despliegue de ambos servicios al rotarlo. Para generar trazados en producción, define `GATEWAY_URL`, `MID_CLIENT_ID` y `MID_CLIENT_SECRET` con un cliente de alcance `rutas:trazados`.
