.PHONY: up down add-domain list-domains logs build update

up:
	docker compose up -d

down:
	docker compose down

build:
	docker compose build

logs:
	docker compose logs -f

go-update:
	cd ask-service && go get -u && go mod tidy

go-check-updates:
	cd ask-service && go list -u -m all

# Usage: make add-domain d=example.com
add-domain:
	@if [ -z "$(d)" ]; then echo "Usage: make add-domain d=example.com"; exit 1; fi
	docker compose exec ask-service /app/ask-service add $(d)

list-domains:
	docker compose exec ask-service /app/ask-service list
