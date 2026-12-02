# 🗂 Architecture

## 📂 Folder's structure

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
│   ├── tests - tests
│   │   ├── unit - 
│   │   ├── integration - 
│   │   └── contract - 
│   └── pkg - your public pkgs
├── docker - Docker build context
│   └── Dockerfile
├── docker-compose*.yaml - compose stacks used by make dev and production deploys
└── makefile - single entry point for local + Docker workflows
```
