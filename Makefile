BINARY=bin/
DOCKER_ENV=.env.docker
UP_FLAGS?=
DOWN_FLAGS?=
.PHONY: init tidy vendor docker_build docker_up_background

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

#requested commands
run: init docker_build docker_up_background
