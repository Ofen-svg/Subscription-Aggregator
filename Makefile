.PHONY: build up down migrate-up migrate-down

build:
	docker build -t subscription-service:local .

up:
	docker compose up --build

down:
	docker compose down -v

migrate-up:
	docker run --rm -v $(PWD)/migrations:/migrations --network host migrate/migrate         	   -path=file:///migrations -database "${DATABASE_URL}" up

migrate-down:
	docker run --rm -v $(PWD)/migrations:/migrations --network host migrate/migrate         	   -path=file:///migrations -database "${DATABASE_URL}" down
