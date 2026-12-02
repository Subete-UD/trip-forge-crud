# Infraestructura de Rutas CRUD

Estado comprobado el **1 de diciembre de 2026**, hora de Bogotá.

Rutas CRUD publica, consulta y actualiza rutas y cupos. Ejecuta un contenedor Go en AWS y guarda los datos en MongoDB. KrakenD corre en Azure Container Apps y dirige las solicitudes de Rutas a AWS.

## Recursos

| Componente | Configuración |
| --- | --- |
| Cómputo de la API | Servicio `rutas-crud` en ECS Express Mode, clúster `ejemplo`, región `us-east-1`. AWS Fargate Linux x86_64 con 0,25 vCPU y 512 MiB por tarea. |
| Capacidad | Mínimo y máximo de una tarea en operación. ECS usa un despliegue gradual y una alarma de reversión para cambios de revisión. |
| Entrada | URL HTTPS de ECS sobre un Application Load Balancer público compartido con MID, en `us-east-1a` y `us-east-1b`. El contenedor escucha en `:8080` y el balanceador comprueba `/health`. |
| Imágenes | Repositorio privado `rutas-crud` de Amazon ECR con etiquetas inmutables y escaneo al publicar. |
| Logs | CloudWatch Logs en `/aws/ecs/ejemplo/rutas-crud-4029`, con siete días de retención. |
| Datos | MongoDB Community 8 en EC2 `subete-rutas-mongodb`, instancia `t4g.small` con Ubuntu 24.04 y volumen `gp3` cifrado de 10 GiB. La base de la aplicación se llama `trip_forge`. |
| Acceso a MongoDB | Conexión por IP privada y autenticación de MongoDB. El grupo `subete-rutas-mongodb` permite TCP 27017 desde el grupo `subete-rutas-ecs`. La EC2 exige IMDSv2 y se administra por Systems Manager. |

MongoDB conserva los datos al detener y arrancar la misma EC2. El volumen EBS tiene configurada retención al terminar la instancia. El despliegue utiliza una sola instancia de MongoDB.

## Peticiones a través del gateway

- Los clientes presentan un JWT a KrakenD. El gateway valida el alcance y envía `X-Cluster-Secret` y la identidad `X-Usuario-Id` que usa el CRUD. Los alcances de entrada son `rutas:leer` para consultas y `rutas:escribir` para operaciones de escritura.
- Cuando una creación solicita un trazado automático, el CRUD pide un token a `GATEWAY_URL/token` con `client_credentials` y alcance `rutas:trazados`. Usa ese token para llamar a `POST /rutas-mid/interno/trazados` a través de KrakenD. El MID genera el trazado antes de que el CRUD persista la ruta.

## Valores que usa el contenedor

| Nombre | Uso |
| --- | --- |
| `HTTP_ADDR` | Dirección de escucha `:8080`. |
| `MONGODB_DB` | Base `trip_forge`. |
| `GATEWAY_URL` | URL base HTTPS de KrakenD en Azure. |
| `MID_CLIENT_ID` | Identidad OAuth2 del CRUD registrada para `rutas:trazados`. |
| `SSM_PARAMETER_VERSIONS` | Metadato generado por el pipeline a partir de las versiones de SSM. |

El workflow también admite `MID_URL` y `CORS_ORIGINS`. La revisión observada usa el gateway y deja esas dos variables opcionales sin valor. Las opciones de desarrollo se describen en [`.env.example`](../.env.example).

| Secreto en GitHub | Parámetro de AWS inyectado en ECS |
| --- | --- |
| `GATEWAY_SECRET` | `/subete/rutas/gateway-secret` |
| `MONGODB_URI` | `/subete/rutas/mongodb-uri` |
| `MID_CLIENT_SECRET` | `/subete/rutas/crud-mid-client-secret` |

Este repositorio administra el secreto compartido `GATEWAY_SECRET`. Su valor debe coincidir con el de KrakenD. Si se rota, coordina la actualización del gateway y el despliegue de CRUD y MID. El parámetro `/subete/rutas/mongodb-password` es para el aprovisionamiento de MongoDB. La tarea se conecta con `MONGODB_URI`.

## Despliegue y configuración

1. Al abrir o actualizar un PR a `main`, GitHub Actions valida formato, contrato OpenAPI, pruebas y construcción del contenedor.
2. Un PR cerrado y fusionado a `main` inicia automáticamente una ejecución de despliegue desde esa rama. El job de `workflow_dispatch` comprueba que el PR indicado esté fusionado y que su commit coincida con `main`.
3. La ejecución usa el entorno protegido `production-runtime` y asume mediante OIDC el rol de despliegue del servicio. Publica la imagen etiquetada por commit en ECR y conserva las etiquetas en GHCR para Docker Compose.
4. El job sincroniza los secretos gestionados con AWS Systems Manager Parameter Store. La revisión de ECS recibe referencias a parámetros `SecureString`. Usa el digest de la imagen y las versiones de los parámetros para detectar cambios, espera la revisión y comprueba que `/health` devuelva `200`.

En GitHub, los valores normales se editan en **Settings → Environments → production-runtime → Variables**. Las credenciales se editan en **Environment secrets**. Las variables `AWS_REGION`, `AWS_ROLE_ARN`, `ECS_SERVICE_ARN` y `ECS_HEALTH_URL` sirven al workflow. Para aplicar un cambio de configuración, usa el siguiente merge o ejecuta el mismo workflow desde `main` con el número del último PR fusionado.

El rol `subete-rutas-ecs-infrastructure` permite que ECS administre el ingreso y el escalado. El rol de ejecución `subete-rutas-ecs-execution` permite a las tareas descargar imágenes de ECR, enviar logs y leer los parámetros autorizados. Cada rol de despliegue limita la publicación de imágenes y las actualizaciones a su servicio. [Workflow de despliegue](https://github.com/Subete-UD/trip-forge-crud/blob/main/.github/workflows/ci.yml) · [ECS Express Mode](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/express-service-overview.html) · [Referencias a Parameter Store en ECS](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/secrets-envvar-ssm-paramstore.html)

## Operación

En **ECS → Clusters → ejemplo → Services**, abre el servicio para consultar su URL pública, las revisiones y los eventos. Usa las URLs del gateway para la integración y las URLs de ECS para diagnosticar el backend. El `/health` directo es público. Las operaciones de negocio directas requieren `X-Cluster-Secret`.

Los scripts `Detener-Rutas-AWS.ps1` e `Iniciar-Rutas-AWS.ps1` de la raíz del proyecto compartido pausan o restauran ambos servicios y la EC2 de MongoDB. La pausa mantiene el volumen EBS y el balanceador. Antes de ejecutarla, espera a que termine cualquier despliegue en curso.

Estos comandos consultan el servicio y los logs mediante AWS CLI.

```powershell
aws ecs describe-services --region us-east-1 --cluster ejemplo --services rutas-crud
aws logs tail /aws/ecs/ejemplo/rutas-crud-4029 --region us-east-1 --since 30m
```

## Verificación del estado

- `GET /health` directo en ECS y `GET /rutas-crud/health` por el gateway devolvieron `200`.
- `GET /rutas-crud/rutas` devolvió `200` con un JWT que tiene `rutas:leer`.
- El emisor devolvió `200` para el cliente del CRUD con `rutas:trazados`. La operación interna devolvió `400` con un cuerpo vacío, tal como se espera de una solicitud incompleta. Esta comprobación valida el acceso y el enrutamiento. La generación de un trazado requiere coordenadas válidas.
- El despliegue observado terminó con estado `SUCCESSFUL` y la prueba de humo devolvió `200`. [Ejecución de GitHub Actions](https://github.com/Subete-UD/trip-forge-crud/actions/runs/46792919890)
