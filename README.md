# Todo List Project

This project is an API for managing Todo Lists implemented using Go language and the Echo framework.

## Project Architecture

This project uses a Layered Architecture that includes the following layers:

- **API Layer**: Includes handlers, middlewares, requests, and resources for managing HTTP requests and responses
- **Service Layer**: Business logic is implemented in this layer
- **Repository Layer**: Responsible for interacting with the database
- **Domain Layer**: Includes domain models and business rules

### Project Structure

```
├── api/                  # API layer including handlers, middlewares, requests and resources
├── cmd/                  # Entry point of the application and initial configurations
├── configs/              # Project configurations
├── docs/                 # Swagger documentation
├── domains/              # Domain models
├── errors/               # Error definitions
├── infrastructure/       # Project infrastructure such as database connections
├── migrations/           # Database migration files
├── pkg/                  # Common packages
├── repositories/         # Repository layer for database interactions
├── services/             # Service layer for implementing business logic
└── tests/                # Tests
```

## API Documentation (Swagger)

This project uses Swagger for API documentation. After launching the project, you can visit the following address to view the API documentation:

```
http://localhost:8080/swagger/index.html
```

## Project Setup

### Prerequisites

- Go 1.16 or higher
- Docker and Docker Compose
- Make

### Setup Steps

1. First, prepare the project:

```bash
make init
```

This command creates `.env` and `.env.docker` files from existing templates and installs project dependencies.

2. Launch PostgreSQL database:

```bash
make postgres_up
```

3. Run database migrations:

```bash
make migration_up
```

4. Run the project:

```bash
make run_app
```

### Setup with Docker

To fully set up the project with Docker:

```bash
make docker_up_background
```

This command launches all required services including PostgreSQL database, main service, and Nginx.

## Makefile Commands

This project includes a Makefile that provides various commands to facilitate development and execution of the project:

- `make init`: Initial project setup
- `make build`: Build project binary
- `make run_app`: Run the project
- `make migration_up`: Run database migrations
- `make migration_down`: Rollback database migrations
- `make tidy`: Organize Go dependencies
- `make vendor`: Create vendor folder for dependencies
- `make clean`: Clean built files
- `make fmt`: Format code
- `make vet`: Check code for potential errors
- `make lint`: Run linter
- `make docker_build`: Build Docker images
- `make docker_up`: Launch Docker services
- `make docker_up_background`: Launch Docker services in the background
- `make docker_down`: Stop Docker services
- `make postgres_up`: Launch PostgreSQL database
- `make postgres_down`: Stop PostgreSQL database
- `make test_unit`: Run unit tests
- `make test_integration`: Run integration tests
- `make test_repository`: Run Repository tests

## Tests

To run different tests:

```bash
# Unit tests
make test_unit

# Integration tests
make test_integration

# Repository tests
make test_repository
```