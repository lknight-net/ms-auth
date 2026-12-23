.PHONY: all build up migrate-up

all: build up migrate-up

COMPOSE = docker compose

build:
	$(COMPOSE) build

up:
	$(COMPOSE) up -d

migrate-up:
	$(COMPOSE) run --rm migrate up

down:
	$(COMPOSE) down
	docker image rm ms-auth-app:latest

logs:
	$(COMPOSE) logs