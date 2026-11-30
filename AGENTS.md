# Reglas de trabajo

## Alcance

- Este repositorio se construye desde cero. No menciones ni atribuyas código a otros repositorios en commits, PRs, issues o documentación.
- Un PR por tarea, con `Closes #N` en la descripción y revisión de otra persona.
- Ramas `feat/<n>-<slug>` y fusión con squash.
- Antes de empezar una tarea, mueve su tarjeta del tablero a **En curso**; al abrir el PR, muévela a **Revisión**.
- Todo PR debe pasar los checks `tarea` (issue abierta, con etiqueta `tarea` y responsable) y `sin-coautor` (ningún commit con `Co-Authored-By`).

## Arquitectura

- Las dependencias apuntan hacia adentro: `adapters` usa `app`, `app` usa `domain`.
- Los puertos se declaran en `app`; los adaptadores los implementan.
- `domain` no importa `net/http`, `chi`, `mongo-driver` ni lee variables de entorno.
- Las coordenadas siguen el orden GeoJSON `[longitud, latitud]` y las salidas se manejan en UTC.

## Commits

- Mensajes en inglés con prefijo convencional: `feat`, `fix`, `refactor`, `docs`, `ci`, `test`.
- Un commit por paso verificable, con tiempo real entre commits. No reescribas ni falsees fechas.
- Sin `Co-Authored-By` ni líneas `Generated with ...`.
- La identidad de Git debe ser la de tu cuenta.

## Verificación

Antes de cada commit: `go fmt ./...`, `go vet ./...`, `go test ./...` y `go test -race ./...`.

En Windows, `-race` requiere cgo. Si no está disponible, ejecuta las pruebas en el contenedor:

```bash
docker run --rm --add-host=host.docker.internal:host-gateway \
  -v "$PWD:/src" -w /src \
  -v trip-forge-go-mod:/go/pkg/mod \
  -v trip-forge-go-build:/root/.cache/go-build \
  -e MONGODB_TEST_URI=mongodb://host.docker.internal:27017 \
  golang:1.27 go test -race ./...
```

Las pruebas con MongoDB se omiten si `MONGODB_TEST_URI` está vacía.

## Secretos

Solo por entorno. Nunca en logs, contratos, commits ni PRs.
