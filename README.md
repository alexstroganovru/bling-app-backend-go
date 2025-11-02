# Bling - Content Platform [Backend]

## 🎯 [Project description](../../README.md)

## 🗂 Repository layout

The backend is split between a Go application that lives under `app/` and the devops/product assets that stay in the repo root.

```md
├── app - Go module with service code and tests (see below)
│   ├── api - your api specs (swagger, protobuf etc.)
│   │   └── v1 - version and particular specs inside
│   │       └── swagger.yaml
│   ├── bin - build artifacts created by go build / make
│   ├── cmd  - folder with commands provided by your service
│   │   ├── command_name.go - service command implementation
│   │   └── ...
│   ├── internal - folder for your internal package. Usually you write code here.
│   │   ├── app - App structure with bootstrapping, definitions and DI
│   │   ├── entity - service entity (they should be used globally through all layers as a data transmitters)
│   │   ├── service - list of our services with business logic. This layer interacts with adapter layer.
│   │   │   └── ...
│   │   ├── usecase - usecase layer represent our service behaviour. It's describes all app features - interface for whole service.
│   │   │   │             Use case orchestrate with services and aggregate service methods calls. It can be used only in handler layer.
│   │   │   └── ...
│   │   ├── adapter - your infrastructure is here. Adapter folder contains packages for database connection, other http/grpc service clients, AMQP connections etc. ...
│   │   │   ├── webapi
│   │   │   ├── pgsqlxrepo
│   │   │   └── ...
│   │   └── handler - our handlers - a layer to communicate with client. It describes our transport and request/response models.
│   │       ├── http - http protocol handler
│   │       │   ├── http.go - http server implementation
│   │       │   ├── router.go - base router implementation
│   │       │   └── api - package for service http API methods
│   │       │       └── v1
│   │       │           ├── handler.go - api methods implementation
│   │       │           ├── router.go  - api methods routing
│   │       │           ├── models - request/response methods (usually generated from swagger file)
│   │       │           │   └── generated.go - generated models
│   │       |           └── ...
│   │       ├── grpc - grpc protocol handlers
│   │       ├── amqp - amqp protocol handlers
│   │       └── ...
│   ├── migrations - SQL migrations
│   ├── tests - contract / integration / unit suites
│   └── pkg - your public pkgs
├── docker - Docker build context
│   └── Dockerfile
├── docker-compose*.yaml - compose stacks used by make dev and production deploys
└── makefile - single entry point for local + Docker workflows
```

Additional supporting folders:
- `app/main.go` wires the HTTP server and adapters together.
- `app/tests/unit`, `app/tests/integration`, and `app/tests/contract` provide targeted coverage for each layer.

## 🚀 Quick start

### Local development (without Docker)

```bash
make local-setup # Install and configure dependencies

make local-start # Run dev-server
```

### Docker development

```bash
make dev-setup # Build images, start stack, and prep DB hooks

make dev       # Restart dev stack quickly

make dev-logs  # Tail the app container logs
```

### Production compose

Use the production compose file when you need a long-running stack (e.g., staging box):

```bash
make prod # Quick start production
```

## 🧪 Testing & tooling

```bash
make test        # go test ./tests/... (unit + integration harness)
make test-cover  # generate coverage.out + coverage.html via scripts/test-coverage.sh
make lint        # golangci-lint run (ensure binary is installed)
make fmt         # go fmt ./...
make generate    # run goro scaffolding + oapi-codegen types from api/v1/openapi.yaml
```
Database helpers (`make local-db-*` / `make dev-db-*`) currently log placeholders so future migrations can slot in safely.

## 🔧 Configuration

Copy `.env.example` to `.env` and configure the environment variables:

```bash
cp app/.env.example app/.env
```

### 🏗 Docker configurations

The project uses two Docker compose files:
- `docker-compose.yaml` - primary dev stack (used by `make dev*`)
- `docker-compose.production.yaml` - production/staging stack (used by `make prod*`)

Dockerfile:
- `docker/Dockerfile` - multi-stage image used by both dev and prod builds

## 🤝 Contributing

1. Fork repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push in branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

---

> 🏗 **Architecture**: The project follows a **Clean architecture** for scalability and support
