.PHONY: infra backend frontend dev test clean

infra:
	docker compose up -d

backend:
	cd backend && go run ./cmd/server

frontend:
	cd frontend && npm install && npm run dev

dev: infra
	@echo "Waiting for Postgres..."
	@sleep 5
	@echo "Start backend:  make backend"
	@echo "Start frontend: make frontend"

test:
	cd backend && go test ./...

build-backend:
	cd backend && go build -o bin/server ./cmd/server

build-frontend:
	cd frontend && npm install && npm run build

clean:
	docker compose down -v
