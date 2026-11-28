# go-template

---
Plantilla base en Go para microservicios con arquitectura hexagonal (*Ports & Adapters*).

## ✨ Qué incluye

- **Arquitectura hexagonal plana**: `domain/{model,ports}`, `application/<usecase>` y `adapters/{handler,storage,client,messaging}`.
- **Ciclo de vida seguro**: servidor HTTP con timeouts, manejo de señales del SO y *graceful shutdown* coordinado.
- **Sondas de salud**: `/health/live`, `/health/ready` (con checks SQL) y `/health/startup`.
- **Configuración y logs**: integrado con [`github.com/edro08/go-utils`](https://github.com/edro08/go-utils) (`config.yaml` / `CONFIG_PATH`, `instanceID` + `ContextExtractor`).
- **Listo para contenedores**: `Dockerfile` multi-stage (`distroless:nonroot`) y `compose.yaml` con puerto dinámico (`8080-8090`).

## ⚡ Inicio rápido

1. **Renombra el módulo** al clonar el template (y actualiza los imports `go-template/...`):
   ```bash
   go mod edit -module <nombre-del-servicio>
   ```
2. **Ejecuta localmente** (por defecto usa `./config.yaml`, sobrescribible con `CONFIG_PATH`):
   ```bash
   go run ./cmd
   ```
3. **O levanta en Docker** (asigna un puerto libre en `8080-8090`):
   ```bash
   docker compose up --build
   ```

## 📁 Estructura

```text
cmd/                # main.go (arranque y shutdown) + app/ (composition root)
internal/
├── health/         # Sondas HTTP y checks de dependencias SQL
└── example/        # Módulo base (application/, domain/{model,ports}, adapters/{handler,storage,client,messaging})
kit/                # Constantes de trazabilidad (constants/) y utilidades técnicas (utils/)
docs/               # Documentación y especificaciones del servicio
config.yaml         # Configuración por defecto (servidor, health y logger)
Dockerfile          # Imagen estática non-root
compose.yaml        # Ejecución local y escalado con Docker Compose
.golangci.yaml      # Reglas de linting (revive, staticcheck, gosec)
```
