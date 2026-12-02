# Bling - Content Platform [Backend]

## 🎯 [Project description](../../README.md)

## 🗂 [File/Folder structure](ARCHITECTURE.md)

## 🎯 [Database structure](DBML.md)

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
make test        # run unit + integration tests
make test-cover  # generate coverage.out + coverage.html via scripts/test-coverage.sh
make test-bench  # run benchmarks test 
make test-load   # run load test

make lint        # linting
make fmt         # Formatter

make generate    # run oapi-codegen types from api/v1/openapi.yaml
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
