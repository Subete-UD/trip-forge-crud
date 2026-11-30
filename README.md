# trip-forge-crud

API CRUD de rutas del grupo A (Súbete, Rutas y conductores). Es la única dueña de MongoDB: publica, consulta, edita y cierra rutas, y descuenta cupos de forma atómica para que dos reservas no compren el último asiento.

> **Estado:** se está separando del monorepo `trip-forge`. El diagrama es la arquitectura objetivo; el avance está en el [tablero](https://github.com/orgs/Subete-UD/projects/2).

## Arquitectura

![Arquitectura hexagonal del CRUD de rutas](docs/arquitectura.svg)

Las dependencias apuntan hacia adentro: `adapters` usa `app`, `app` usa `domain`. Los puertos (`AlmacenRutas`, `GeneradorTrazado`) los declara `app`; Mongo y el cliente del MID los implementan. Un test de arquitectura falla si `domain` importa HTTP o Mongo.

## Endpoints

| Método y ruta | Qué hace | Historia |
| --- | --- | --- |
| `POST /rutas` | Publica una ruta | R-HU1 |
| `GET /rutas`, `GET /rutas/{id}` | Lista con filtros y consulta | R-HU1 |
| `PUT /rutas/{id}`, `DELETE /rutas/{id}` | Edita o cierra (cierre lógico) | R-HU3 |
| `PATCH /rutas/{id}/cupos` | Suma o resta cupos de forma atómica | R-HU2 |
| `GET /health` | Estado | |

Contrato completo en [`api/rutas-crud.openapi.yaml`](api/rutas-crud.openapi.yaml). Errores con formato `{codigo, mensaje, detalle}` y coordenadas como `[longitud, latitud]`.

## Ejecutar y probar

```bash
go test -race ./...        # las pruebas con Mongo exigen MONGODB_TEST_URI
go run ./cmd/rutas-crud    # escucha en :8081
```

Para levantarlo junto con el MID y Mongo, usa [trip-forge-infra](https://github.com/Subete-UD/trip-forge-infra).

## Variables de entorno

| Variable | Para qué |
| --- | --- |
| `HTTP_ADDR` | Dirección de escucha (`:8081`) |
| `MONGODB_URI`, `MONGODB_DB` | Conexión a Mongo |
| `MID_URL`, `MID_TIMEOUT_MS` | MID que genera el trazado |
| `GATEWAY_SECRET` | Valor esperado en `X-Cluster-Secret` |
| `CORS_ORIGINS` | Orígenes permitidos |

## Equipo

Mantiene Jhojan Aragón (`@Jhojan98`). Revisa Yader Quiroga (`@YeyoDev99`). Todo cambio entra por PR que enlaza una tarea (`Closes #N`).
