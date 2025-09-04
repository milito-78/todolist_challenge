BINARY=bin/
DOCKER_ENV=.env.docker
UP_FLAGS?=
DOWN_FLAGS?=
SED_INPLACE ?= -i
ifeq ($(shell uname),Darwin)
	SED_INPLACE = -i ''
endif
.PHONY: init tidy vendor docker_build docker_up_background postgres_up

init: tidy vendor
	@if [ -f .env ]; then \
		echo ".env file exists"; \
	else \
		cp .env.example .env && echo ".env file created from .env.example"; \
	fi
	@if [ -f ${DOCKER_ENV} ]; then \
		echo ".env.docker file exists"; \
	else \
		cp .env.docker.example ${DOCKER_ENV} && echo "${DOCKER_ENV} file created from .env.docker.example"; \
	fi

build:
	go build -o ${BINARY}todolist ./cmd

run_app:
	go run ./cmd http-server

migration_up:
	go run ./cmd migrate --up

migration_down:
	go run ./cmd migrate --down

tidy:
	go mod tidy

vendor:
	go mod vendor

clean:
	go clean
	rm -rf bin/

fmt:
	go fmt ./...

vet:
	go vet ./...

lint-prepare:
	go install honnef.co/go/tools/cmd/staticcheck@latest

lint:
	staticcheck ./...

docker_down:
	docker compose --env-file ${DOCKER_ENV} down ${DOWN_FLAGS}

docker_down_rm:
	$(MAKE) docker_down DOWN_FLAGS=-v

docker_build:
	docker compose --env-file ${DOCKER_ENV} build

docker_up:
	docker compose --env-file ${DOCKER_ENV} up ${UP_FLAGS}

docker_up_background:
	$(MAKE) docker_up UP_FLAGS=-d

docker_restart:
	$(MAKE) docker_down && $(MAKE) docker_up_background

postgres_up:
	docker compose -f docker-compose-postgres.yml up -d

postgres-down:
	docker compose -f docker-compose-postgres.yml down

# Test commands
test_unit:
	go test ./services/... ./repositories/mocks/...

test_integration:
	go test ./tests/integration/... -v

test_repository:
	go test ./repositories/... -v

# Database setup for testing
test_db_setup:
	docker run --name todotest-postgres -e POSTGRES_PASSWORD=password -e POSTGRES_DB=todotest -p 5433:5433 -d postgres:latest || true

test_db_teardown:
	docker stop todotest-postgres || true
	docker rm todotest-postgres || true

#requested commands
test: tidy vendor
	@if [ -f .env.test ]; then \
		echo ".env.test file exists"; \
	else \
		cp .env.example .env.test; \
		sed $(SED_INPLACE) 's/^DB_HOST=.*/DB_HOST=localhost/' .env.test; \
		sed $(SED_INPLACE) 's/^DB_PORT=.*/DB_PORT=5433/' .env.test; \
		sed $(SED_INPLACE) 's/^DB_DATABASE=.*/DB_DATABASE=todotest/' .env.test; \
		echo ".env.test file created from .env.example and customized"; \
	fi
	$(MAKE) test_db_setup
	go test ./...
	$(MAKE) test_db_teardown

run: init docker_build docker_up_background
