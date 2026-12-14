.PHONY: up down logs ps config test

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps

config:
	docker compose config

test:
	docker compose run --rm backend go test ./...
